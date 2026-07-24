// Package estimator holds the channel upload-and-estimate pipeline: it resolves
// source links to telegram peers, backfills their messages, and rates each
// channel with the analyzer. It is shared by the estimate-chats CLI tool and the
// UploadChannels queue handler so both run the exact same logic.
package estimator

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"

	"socialScanner/internal/common"
	"socialScanner/internal/models"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/etl"
	"socialScanner/socials/internal/telegram"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/trace"
)

const (
	linkedInPrefix = "https://lnkd.in"

	// savePeerDelay spaces out per-peer resolves to avoid telegram FLOOD_WAIT.
	savePeerDelay = 2 * time.Second

	// clientReadyTimeout bounds how long we wait for the telegram client to
	// finish logging in before doing command work.
	clientReadyTimeout = 90 * time.Second

	// maxChannelMessages / maxMessageChars bound the sample sent to the llm
	// so one channel cannot blow the model context.
	maxChannelMessages = 30
	maxMessageChars    = 800

	// estimateChannelTimeout bounds one channel verdict round trip.
	estimateChannelTimeout = 120

	// channelCharBudget caps one channel payload (~4 chars/token, so roughly
	// 35k tokens of message text). Raising it costs tokens linearly per channel.
	channelCharBudget = 140000

	// channelMessageOverhead approximates the markdown framing per message.
	channelMessageOverhead = 60
)

// mdTelegramLinkRe matches the markdown link target of a telegram url, e.g.
// [https://t.me/foo\_bar](https://t.me/foo_bar) -> the (unescaped) href.
var mdTelegramLinkRe = regexp.MustCompile(`\]\((https?://t\.me/[^)\s]+)\)`)

// bareTelegramLinkRe is the fallback when there is no markdown link.
var bareTelegramLinkRe = regexp.MustCompile(`https?://t\.me/[^\s)\]]+`)

// UploadAndEstimate resolves the given source links (lnkd.in shortlinks are
// followed to their t.me target), saves each as a telegram peer, backfills the
// peer messages, and runs the channel estimator, persisting a verdict per peer.
// It is safe to run as a long-lived background job: the telegram client and the
// analyzer are addressed over their command channels, so the caller must ensure
// both are running in the same process.
func UploadAndEstimate(
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	telegramCmd chan *telegram.ActionCommand,
	analyzerCmd chan *analyzer.Command,
	db *sql.DB,
	tracer trace.Tracer,
	log *common.Logger,
	sources []string,
) error {
	links, err := resolveSources(ctx, cfg, sources, log)
	if err != nil {
		return err
	}
	usernames, err := notExistingUsernames(ctx, db, []string{})
	saved := 0
	var rawUsernames []string
	for _, link := range links {
		username := extractUsername(link)
		if username == "" {
			log.Ctx(ctx).Sugar().Warnf("no username in %s", link)
			continue
		}
		rawUsernames = append(rawUsernames, username)
	}

	usernames, err = notExistingUsernames(ctx, db, rawUsernames)
	if err != nil {
		return err
	}
	log.Ctx(ctx).Sugar().Infof("processing %d peers, %d present in db", len(usernames), len(rawUsernames)-len(usernames))
	if len(usernames) == 0 {
		log.Ctx(ctx).Sugar().Infof("no valid peers saved from %d sources", len(links))
		return nil
	}

	for i, username := range usernames {
		// space out resolves to avoid telegram FLOOD_WAIT
		if i > 0 {
			select {
			case <-time.After(savePeerDelay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if _, err := savePeerByUsername(ctx, telegramCmd, username); err != nil {
			log.Ctx(ctx).Sugar().Warnf("save peer %s: %v", username, err)
			continue
		}
		saved++
	}
	log.Ctx(ctx).Sugar().Infof("saved %d of %d [%d] peers", saved, len(links), len(usernames))

	if err := models.UpdateStatus(ctx, models.Review, &models.UpdateStatusRequest{Usernames: usernames}, db); err != nil {
		return err
	}

	if err := waitClientReady(ctx, telegramCmd, clientReadyTimeout); err != nil {
		return err
	}

	if err := etl.LoadMessagesFromFolder(ctx, models.Review, cfg, db, telegramCmd, tracer, log); err != nil {
		return err
	}

	if err := estimateChannels(ctx, analyzerCmd, db, models.Review, log); err != nil {
		return err
	}
	log.Ctx(ctx).Info("channels estimate complete")
	return nil
}

// resolveLinkedIn fetches a lnkd.in shortlink through the get_web_page tool and
// extracts the direct telegram url from LinkedIn's external-link interstitial.
func resolveLinkedIn(ctx context.Context, cs *mcp.ClientSession, url string) (string, error) {
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_web_page",
		Arguments: map[string]any{"Url": url, "Timeout": nil, "Format": nil},
	})
	if err != nil {
		return "", err
	}

	text := firstText(res.Content)
	if m := mdTelegramLinkRe.FindStringSubmatch(text); len(m) == 2 {
		return m[1], nil
	}
	if m := bareTelegramLinkRe.FindString(text); m != "" {
		// display text may escape underscores (foo\_bar); drop the backslashes
		return strings.ReplaceAll(m, `\`, ""), nil
	}

	return "", fmt.Errorf("no telegram link in response")
}

func firstText(content []mcp.Content) string {
	for _, c := range content {
		if tc, ok := c.(*mcp.TextContent); ok {
			return tc.Text
		}
	}
	return ""
}

func markdownFence(text string) string {
	longest := 0
	current := 0

	for _, r := range text {
		if r == '`' {
			current++
			longest = max(longest, current)
		} else {
			current = 0
		}
	}

	return strings.Repeat("`", max(3, longest+1))
}

// estimateChannel sends one EstimateChannel command to the analyzer and waits
// for the verdict.
func estimateChannel(ctx context.Context, cmd chan *analyzer.Command, text string) (string, error) {
	c := analyzer.NewCommand(ctx, analyzer.EstimateChannel, &analyzer.Request{Data: text}, estimateChannelTimeout)
	defer c.Close()

	select {
	case cmd <- c:
	case <-ctx.Done():
		return "", ctx.Err()
	}

	select {
	case resp := <-c.Response:
		if resp == nil {
			return "", fmt.Errorf("empty response")
		}
		if resp.Error != nil {
			return "", resp.Error
		}
		s, _ := resp.Data.(string)
		return s, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// waitClientReady polls the telegram client with Ping until it reports ready
// (finished logging in) or the timeout elapses.
func waitClientReady(ctx context.Context, cmd chan *telegram.ActionCommand, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		err := ping(ctx, cmd)
		if err == nil {
			return nil
		}
		if !strings.Contains(err.Error(), "not ready") {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("telegram client not ready after %s", timeout)
		}
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func ping(ctx context.Context, cmd chan *telegram.ActionCommand) error {
	c := telegram.NewActionCommand(ctx, telegram.Ping, &telegram.CommandRequest{}, 10)
	defer c.Close()

	select {
	case cmd <- c:
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case resp := <-c.Response:
		if resp == nil {
			return fmt.Errorf("empty response")
		}
		return resp.Error
	case <-ctx.Done():
		return ctx.Err()
	}
}

// savePeerByUsername sends a SavePeer command to the telegram client and waits
// for the reply. The client logs in asynchronously, so a "not ready" reply is
// retried for a while before giving up.
func savePeerByUsername(ctx context.Context, cmd chan *telegram.ActionCommand, username string) (string, error) {
	const attempts = 15
	var lastErr error
	for i := 0; i < attempts; i++ {
		info, err := sendSavePeer(ctx, cmd, username)
		if err == nil {
			return info, nil
		}
		lastErr = err
		if !strings.Contains(err.Error(), "not ready") {
			return "", err
		}
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return "", lastErr
}

func sendSavePeer(ctx context.Context, cmd chan *telegram.ActionCommand, username string) (string, error) {
	c := telegram.NewActionCommand(ctx, telegram.SavePeer, &telegram.CommandRequest{
		Values: &telegram.SavePeerRequest{
			Chat: username,
		},
	}, 60)
	defer c.Close()

	select {
	case cmd <- c:
	case <-ctx.Done():
		return "", ctx.Err()
	}

	select {
	case resp := <-c.Response:
		if resp == nil {
			return "", fmt.Errorf("empty response")
		}
		if resp.Error != nil {
			return "", resp.Error
		}
		s, _ := resp.Data.(string)
		return s, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Classifier holds the candidate profile and tunable thresholds.
// Reused across channels; Classify is called per extraction.
type Classifier struct {
	TargetTech     map[string]bool // {"go":true,...} lowercase canonical
	AcceptedWork   map[string]bool // {"fully_remote":true,...}
	AcceptedLevels map[string]bool // {"senior":true,"lead":true,...}

	// Primary gate
	PrimaryFullPerWeek float64 // e.g. 2.0
	PrimaryMinFulls    int     // e.g. 3
	PrimaryMinSignal   float64 // e.g. 0.05

	// Secondary gate
	SecondaryFullPerWeek     float64 // e.g. 0.5
	SecondaryMinFulls        int     // e.g. 2
	SecondaryRelevantPerWeek float64 // e.g. 1.0
}

func (c *Classifier) decide(r ClassifyResult) models.Recommendation {
	// primary -> secondary -> drop, first match wins
	if r.FullPerWeek >= c.PrimaryFullPerWeek &&
		r.FullMatches >= c.PrimaryMinFulls &&
		r.SignalRate >= c.PrimaryMinSignal {
		return RecPrimary
	}
	if r.FullPerWeek >= c.SecondaryFullPerWeek ||
		r.FullMatches >= c.SecondaryMinFulls ||
		(r.RelevantPerWeek >= c.SecondaryRelevantPerWeek && r.PartialMatches > 0) {
		return RecSecondary
	}
	return RecDrop
}

type ClassifyResult struct {
	Recommendation  models.Recommendation
	WindowDays      int
	TotalMessages   int
	UniqueVacancies int
	FullMatches     int
	PartialMatches  int
	NonMatches      int
	CandidatePosts  int
	FullPerWeek     float64
	RelevantPerWeek float64
	SignalRate      float64
	FullFitRate     float64
	FullIDs         []string // up to 3, for evidence
	PartialIDs      []string // up to 2
}

type extraction struct {
	Vacancies               []models.Vacancy `json:"vacancies"`
	CandidatePostMessageIDs []string         `json:"candidate_post_message_ids"`
}

func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return round2(a / b)
}

func round2(f float64) float64 { return math.Round(f*100) / 100 }

// ---------------------------------------------------------------------------------------------------------------------
// OpenAI. post-processing pipeline: validate → reconcile duplicates → classify each vacancy → calculate rates → choose channel priority
// ---------------------------------------------------------------------------------------------------------------------

// The verdict vocabulary lives in Recommendation (RecPrimary/RecSecondary/
// RecDrop); channelPriority and its ratio-based thresholds were retired when
// postClassifyAndEstimate became the single decision point.

type candidateProfile struct {
	AcceptedLevels    map[string]bool
	AcceptedWorkTypes map[string]bool
	// TargetTech guards against non-target technologies being counted. The
	// json schema already constrains the enum, so this is defence in depth;
	// empty means "accept whatever the extraction returned".
	TargetTech map[string]bool
}

type VacancyAssessment struct {
	Vacancy models.Vacancy      `json:"vacancy"`
	Match   models.VacancyMatch `json:"match"`
	Reason  string              `json:"reason"`
}

// postClassifyAndEstimate is the single source of truth for a channel verdict.
// It merges digest duplicates, repairs and validates each vacancy, assesses
// them, derives the per-week rates, and applies the classifier's gates.
//
// The gates are rate-based on purpose. Filtering here is automated, so the
// question is "how many relevant vacancies per week does this channel yield",
// not "what share of it is relevant" - a ratio rewards sparse channels (one
// partial out of three vacancies scores 0.33 while yielding ~0.3 hits/week).
// SignalRate is still reported, but only the primary gate consults it.
func postClassifyAndEstimate(
	c *Classifier,
	result extraction,
	windowDays int,
	totalMessages int,
) (models.ChannelEstimate, error) {
	if c == nil {
		return models.ChannelEstimate{}, fmt.Errorf("classifier is nil")
	}
	if windowDays <= 0 {
		return models.ChannelEstimate{}, fmt.Errorf(
			"window_days must be positive, got %d",
			windowDays,
		)
	}

	// Do this before counting. Model output may still contain standalone/digest
	// representations of the same vacancy.
	vacancies := reconcileDigestDuplicates(result.Vacancies)

	profile := candidateProfile{
		AcceptedLevels:    c.AcceptedLevels,
		AcceptedWorkTypes: c.AcceptedWork,
		TargetTech:        c.TargetTech,
	}

	out := models.ChannelEstimate{
		WindowDays:     windowDays,
		TotalMessages:  totalMessages,
		CandidatePosts: len(result.CandidatePostMessageIDs),
		Vacancies:      make([]models.VacancyAssessment, 0, len(vacancies)),
	}

	for _, v := range vacancies {
		// repair mechanical rule violations before validating
		if normalizeVacancy(&v) {
			out.Normalized++
		}

		// A single malformed record must not discard the whole channel: skip
		// it and keep the rest, so one bad field costs one vacancy.
		if err := validateVacancy(v); err != nil {
			out.Invalid = append(out.Invalid, fmt.Sprintf("%s: %v", v.CanonicalMessageID, err))
			continue
		}

		match, reason := classifyVacancy(v, profile)

		out.Vacancies = append(out.Vacancies, models.VacancyAssessment{
			Vacancy: v,
			Match:   match,
			Reason:  reason,
		})

		switch match {
		case models.FullMatch:
			out.FullMatches++
			if len(out.FullIDs) < 3 {
				out.FullIDs = append(out.FullIDs, v.CanonicalMessageID)
			}
		case models.PartialMatch:
			out.PartialMatches++
			if len(out.PartialIDs) < 2 {
				out.PartialIDs = append(out.PartialIDs, v.CanonicalMessageID)
			}
		case models.InsufficientEvidence:
			out.InsufficientEvidence++
		case models.NonMatch:
			out.NonMatches++
		}
	}

	// count only assessed vacancies: skipped ones must not dilute the rates
	out.UniqueVacancies = len(out.Vacancies)

	weeks := float64(windowDays) / 7.0
	relevant := out.FullMatches + out.PartialMatches

	out.FullPerWeek = round2(float64(out.FullMatches) / weeks)
	out.RelevantPerWeek = round2(float64(relevant) / weeks)
	out.FullFitRate = safeDiv(float64(out.FullMatches), float64(out.UniqueVacancies))

	// SignalRate is relevant vacancies per message, which is how
	// Classifier.PrimaryMinSignal is calibrated. Fall back to the vacancy count
	// when the caller could not supply a message total.
	signalDenom := totalMessages
	if signalDenom <= 0 {
		signalDenom = out.UniqueVacancies
	}
	out.SignalRate = safeDiv(float64(relevant), float64(signalDenom))

	out.Recommendation = c.decide(ClassifyResult{
		WindowDays:      out.WindowDays,
		TotalMessages:   out.TotalMessages,
		UniqueVacancies: out.UniqueVacancies,
		FullMatches:     out.FullMatches,
		PartialMatches:  out.PartialMatches,
		NonMatches:      out.NonMatches,
		CandidatePosts:  out.CandidatePosts,
		FullPerWeek:     out.FullPerWeek,
		RelevantPerWeek: out.RelevantPerWeek,
		SignalRate:      out.SignalRate,
		FullFitRate:     out.FullFitRate,
	})

	return out, nil
}

func reconcileDigestDuplicates(vacancies []models.Vacancy) []models.Vacancy {
	if len(vacancies) < 2 {
		return vacancies
	}

	// Work on a copy so the caller's slice is not reordered or overwritten.
	result := append([]models.Vacancy(nil), vacancies...)

	canonicalCounts := make(map[string]int, len(result))
	for _, v := range result {
		canonicalCounts[v.CanonicalMessageID]++
	}

	// A message that produced multiple vacancy records is probably a digest or
	// multi-vacancy roundup.
	digestMessageIDs := make(map[string]bool)
	for id, count := range canonicalCounts {
		if count > 1 {
			digestMessageIDs[id] = true
		}
	}

	removed := make([]bool, len(result))

	for digestIndex, digest := range result {
		if !digestMessageIDs[digest.CanonicalMessageID] {
			continue
		}

		var candidates []int

		for standaloneIndex, standalone := range result {
			if digestIndex == standaloneIndex || removed[standaloneIndex] {
				continue
			}

			// Only merge digest entries into standalone records.
			if digestMessageIDs[standalone.CanonicalMessageID] {
				continue
			}

			if vacanciesCompatible(digest, standalone) {
				candidates = append(candidates, standaloneIndex)
			}
		}

		// Ambiguous or no match: keep the digest entry as its own vacancy.
		if len(candidates) != 1 {
			continue
		}

		target := candidates[0]
		mergeVacancy(&result[target], digest)
		removed[digestIndex] = true
	}

	out := make([]models.Vacancy, 0, len(result))
	for i, v := range result {
		if !removed[i] {
			out = append(out, v)
		}
	}

	return out
}

func vacanciesCompatible(a, b models.Vacancy) bool {
	if normalizeText(a.RoleTitle) != normalizeText(b.RoleTitle) {
		return false
	}

	if !companiesCompatible(a.Company, b.Company) {
		return false
	}

	if !roleCategoriesCompatible(a.RoleCategory, b.RoleCategory) {
		return false
	}

	if !workTypesCompatible(a.WorkType, b.WorkType) {
		return false
	}

	if !levelsCompatible(a.DetectedLevels.Levels, b.DetectedLevels.Levels) {
		return false
	}

	return true
}

func companiesCompatible(a, b *string) bool {
	// A missing company is unknown, not a conflict.
	if a == nil || b == nil {
		return true
	}

	return normalizeText(*a) == normalizeText(*b)
}

func roleCategoriesCompatible(a, b string) bool {
	return a == b || a == "unknown" || b == "unknown"
}

func workTypesCompatible(a, b string) bool {
	return a == b || a == "unknown" || b == "unknown"
}

func levelsCompatible(a, b []string) bool {
	// nil means the level was not stated.
	if len(a) == 0 || len(b) == 0 {
		return true
	}

	for _, left := range a {
		for _, right := range b {
			if left == right {
				return true
			}
		}
	}

	return false
}

func normalizeText(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	value = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			return r
		default:
			return ' '
		}
	}, value)

	return strings.Join(strings.Fields(value), " ")
}

func mergeVacancy(dst *models.Vacancy, src models.Vacancy) {
	dst.SourceMessageIDs = unionStrings(
		dst.SourceMessageIDs,
		src.SourceMessageIDs,
	)

	if dst.Company == nil && src.Company != nil {
		dst.Company = new(*src.Company)
	}

	if dst.RoleCategory == "unknown" &&
		src.RoleCategory != "unknown" {
		dst.RoleCategory = src.RoleCategory
	}

	// DetectedLevels and MatchedStack are nullable (nil == JSON null ==
	// unknown), and null is the common case, so both sides need nil checks.
	// Keep nil when both sides are nil: classifyVacancy distinguishes
	// "not described" (nil) from "described, no target tech" (non-nil empty).
	if src.DetectedLevels != nil && len(src.DetectedLevels.Levels) > 0 {
		if dst.DetectedLevels == nil {
			dst.DetectedLevels = &models.LevelState{Known: true}
		}
		if len(dst.DetectedLevels.Levels) == 0 {
			dst.DetectedLevels.Levels = append(
				[]string(nil),
				src.DetectedLevels.Levels...,
			)
		}
	}

	if dst.WorkType == "unknown" &&
		src.WorkType != "unknown" {
		dst.WorkType = src.WorkType
	}

	if dst.MatchedStack != nil || src.MatchedStack != nil {
		var dstTechs, srcTechs []models.MatchedTechnology
		if dst.MatchedStack != nil {
			dstTechs = dst.MatchedStack.Techs
		}
		if src.MatchedStack != nil {
			srcTechs = src.MatchedStack.Techs
		}
		if dst.MatchedStack == nil {
			dst.MatchedStack = &models.StackState{Known: true}
		}
		dst.MatchedStack.Techs = mergeMatchedStack(dstTechs, srcTechs)
	}

	// Keep dst.CanonicalMessageID, RoleTitle, and Evidence because dst is the
	// standalone/full version.
}

func unionStrings(left, right []string) []string {
	seen := make(map[string]bool, len(left)+len(right))
	result := make([]string, 0, len(left)+len(right))

	for _, values := range [][]string{left, right} {
		for _, value := range values {
			if value == "" || seen[value] {
				continue
			}

			seen[value] = true
			result = append(result, value)
		}
	}

	return result
}

func mergeMatchedStack(
	left, right []models.MatchedTechnology,
) []models.MatchedTechnology {
	// Preserve null when both sides are null.
	if left == nil && right == nil {
		return nil
	}

	rank := map[string]int{
		"mentioned": 1,
		"preferred": 2,
		"primary":   3,
		"required":  4,
	}

	merged := make(map[string]models.MatchedTechnology)
	order := make([]string, 0, len(left)+len(right))

	add := func(item models.MatchedTechnology) {
		current, exists := merged[item.Technology]

		if !exists {
			merged[item.Technology] = item
			order = append(order, item.Technology)
			return
		}

		if rank[item.Usage] > rank[current.Usage] {
			merged[item.Technology] = item
		}
	}

	for _, item := range left {
		add(item)
	}

	for _, item := range right {
		add(item)
	}

	result := make([]models.MatchedTechnology, 0, len(order))
	for _, technology := range order {
		result = append(result, merged[technology])
	}

	// Non-nil empty input remains a non-nil empty output.
	if len(result) == 0 {
		return []models.MatchedTechnology{}
	}

	return result
}

func classifyVacancy(
	v models.Vacancy,
	profile candidateProfile,
) (models.VacancyMatch, string) {
	unresolvedDimension := false

	// Explicit role mismatch wins.
	switch v.RoleCategory {
	case "software_engineering", "engineering_leadership":
		// Accepted role family.
	case "unknown":
		unresolvedDimension = true
	default:
		return models.NonMatch, "role is outside the accepted engineering families"
	}

	// nil means unknown. An empty non-nil array violates the extraction contract.
	if v.DetectedLevels == nil {
		unresolvedDimension = true
	} else {
		levelAccepted := false
		for _, level := range v.DetectedLevels.Levels {
			if profile.AcceptedLevels[level] {
				levelAccepted = true
				break
			}
		}

		if !levelAccepted {
			return models.NonMatch, "no detected level is accepted"
		}
	}

	switch v.WorkType {
	case "unknown":
		unresolvedDimension = true
	default:
		if !profile.AcceptedWorkTypes[v.WorkType] {
			return models.NonMatch, "work type is not accepted"
		}
	}

	// Preserve null versus [] after json.Unmarshal:
	// nil => stack could not be evaluated
	// non-nil empty => stack evaluated, no target technology
	if v.MatchedStack == nil {
		return models.InsufficientEvidence, "technology stack is not described"
	}

	techs := filterTargetTech(v.MatchedStack.Techs, profile.TargetTech)
	if len(techs) == 0 {
		return models.NonMatch, "described stack contains no target technology"
	}

	usage := strongestUsage(techs)

	switch usage {
	case "required", "primary":
		if unresolvedDimension {
			return models.PartialMatch, "target technology matches but another dimension is unknown"
		}
		return models.FullMatch, "target technology, level, role, and work type match"

	case "preferred":
		return models.PartialMatch, "target technology is preferred rather than required or primary"

	case "mentioned":
		return models.NonMatch, "target technology is only mentioned"

	default:
		return models.NonMatch, "no qualifying target technology usage"
	}
}

// filterTargetTech keeps only technologies in the candidate profile. An empty
// target set disables filtering.
func filterTargetTech(stack []models.MatchedTechnology, target map[string]bool) []models.MatchedTechnology {
	if len(target) == 0 {
		return stack
	}
	out := make([]models.MatchedTechnology, 0, len(stack))
	for _, t := range stack {
		if target[t.Technology] {
			out = append(out, t)
		}
	}
	return out
}

func strongestUsage(stack []models.MatchedTechnology) string {
	rank := map[string]int{
		"mentioned": 1,
		"preferred": 2,
		"primary":   3,
		"required":  4,
	}

	bestUsage := ""
	bestRank := 0

	for _, item := range stack {
		if rank[item.Usage] > bestRank {
			bestUsage = item.Usage
			bestRank = rank[item.Usage]
		}
	}

	return bestUsage
}

func validateVacancy(v models.Vacancy) error {
	if strings.TrimSpace(v.CanonicalMessageID) == "" {
		return fmt.Errorf("canonical_message_id is empty")
	}

	if len(v.SourceMessageIDs) == 0 {
		return fmt.Errorf("source_message_ids is empty")
	}

	if !contains(v.SourceMessageIDs, v.CanonicalMessageID) {
		return fmt.Errorf(
			"source_message_ids does not contain canonical_message_id",
		)
	}

	if strings.TrimSpace(v.RoleTitle) == "" {
		return fmt.Errorf("role_title is empty")
	}

	if v.DetectedLevels != nil && len(v.DetectedLevels.Levels) == 0 {
		return fmt.Errorf(
			"detected_levels must be null or a non-empty array",
		)
	}

	if err := validateRoleLevel(v); err != nil {
		return err
	}

	return nil
}

// engineeringOnlyLevels may only appear on engineering role categories.
var engineeringOnlyLevels = map[string]bool{
	"lead":                true,
	"staff":               true,
	"principal":           true,
	"engineering_manager": true,
	"head_of_engineering": true,
}

// normalizeVacancy repairs mechanical rule violations the model makes despite
// the prompt. Structured outputs cannot express cross-field constraints, so an
// engineering level on a non-engineering role is schema-valid but wrong; the
// prompt's own rule says such a role is `other`, so apply it deterministically.
// Returns true when something was changed.
func normalizeVacancy(v *models.Vacancy) bool {
	if v.RoleCategory == "software_engineering" ||
		v.RoleCategory == "engineering_leadership" {
		return false
	}
	if v.DetectedLevels == nil || len(v.DetectedLevels.Levels) == 0 {
		return false
	}

	changed := false
	levels := make([]string, 0, len(v.DetectedLevels.Levels))
	seen := make(map[string]bool, len(v.DetectedLevels.Levels))
	for _, level := range v.DetectedLevels.Levels {
		if engineeringOnlyLevels[level] {
			level = "other"
			changed = true
		}
		if seen[level] {
			continue
		}
		seen[level] = true
		levels = append(levels, level)
	}
	if changed {
		v.DetectedLevels.Levels = levels
	}

	return changed
}

func validateRoleLevel(v models.Vacancy) error {
	if v.RoleCategory == "software_engineering" ||
		v.RoleCategory == "engineering_leadership" {
		return nil
	}

	engineeringOnly := map[string]bool{
		"lead":                true,
		"staff":               true,
		"principal":           true,
		"engineering_manager": true,
		"head_of_engineering": true,
	}

	if v.DetectedLevels != nil && v.DetectedLevels.Known {
		for _, level := range v.DetectedLevels.Levels {
			if engineeringOnly[level] {
				return fmt.Errorf(
					"engineering level %q is invalid for category %q",
					level,
					v.RoleCategory,
				)
			}
		}
	}

	return nil
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
