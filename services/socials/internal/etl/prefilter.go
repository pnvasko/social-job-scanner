package etl

import (
	"regexp"
	"strings"
	"unicode"

	"socialScanner/internal/common"
)

// Merged prefilter: a cheap keyword classifier that decides whether a Telegram
// post is worth handing to the LLM. It combines the weighted n-gram signal
// engine (anchors / support / veto / noise, salary regexes, per-rule dedup,
// tunable thresholds, drift signals) with an explicit job-seeker class and a
// role-term gate so casual stack mentions don't read as vacancies.
//
// Routing intent: ClassTarget, ClassVacancy and ClassUncertain go to the LLM;
// ClassCandidate and ClassNoise are dropped. ClassTarget is a forwarded post
// (vacancy or uncertain) that also names one of our target technologies — the
// priority bucket. Because Uncertain is still forwarded, the engine is
// deliberately conservative about the Vacancy label — the only costly mistake is
// letting Noise/Candidate swallow a real vacancy, which the decision rules guard
// against (any anchor or role term shields a post from Noise).

const LexVersion = "kw-2026-07-merged-1"

// Class is the prefilter verdict for a single post.
type Class uint8

const (
	ClassNoise     Class = iota // ads, courses, promos, empty — drop
	ClassCandidate              // job-seeker / resume post — drop (route separately)
	ClassUncertain              // weak evidence — forward to LLM
	ClassVacancy                // strong hiring intent — forward to LLM
	ClassTarget                 // forwarded post (vacancy or uncertain) that names a target technology — priority
	ClassDuplicate
)

func (c Class) String() string {
	switch c {
	case ClassNoise:
		return "noise"
	case ClassCandidate:
		return "candidate"
	case ClassUncertain:
		return "uncertain"
	case ClassVacancy:
		return "vacancy"
	case ClassTarget:
		return "target"
	case ClassDuplicate:
		return "duplicate"
	default:
		return "unknown"
	}
}

// SendToLLM reports whether a verdict should reach the expensive classifier.
func (c Class) SendToLLM() bool {
	return c == ClassVacancy || c == ClassUncertain || c == ClassTarget
}

type kind uint8

const (
	kAnchor  kind = iota // vacancy intent, CTA, compensation
	kSupport             // stack, seniority, remoteness, employment
	kRole                // job-title terms — gate strong vacancy verdicts
	kVeto                // seeker posts, resumes — never a vacancy
	kNoise               // ads, courses, promos
)

type sig struct {
	id string
	w  int
	k  kind
}

type Result struct {
	Class      Class
	Score      int
	NoiseScore int
	Anchors    int
	Roles      int
	Tokens     int
	Targeted   bool     // a target technology token was present
	Signals    []string // fired rule ids, for per-stage drift metrics
	Reason     string
	LexVersion string
}

type Config struct {
	JobThreshold    int // score needed alongside an anchor to reach Vacancy (default 7)
	NoiseThreshold  int // noise score that marks a post as Noise (default 4)
	MinTokens       int // below this, a scoreless post is Noise (default 6)
	VetoAnchorGuard int // anchors that override a seeker veto (default 2)
}

func DefaultMatchConfig() Config {
	return Config{JobThreshold: 7, NoiseThreshold: 4, MinTokens: 6, VetoAnchorGuard: 2}
}

// technologys: the stack we actually recruit for. A forwarded post that names
// one of these is upgraded to ClassTarget (see Match). Tokens are matched
// against normalized single tokens, so keep entries single-word.
var technologys = []string{"go", "golang", "python", "rust", "vue", "devops", "cicd"}

var targetSet = stringSet(technologys...)

// phrases: 1..3 token n-grams, exact match on folded tokens.
var phrases = map[string]sig{
	// --- anchors: intent to hire ---
	"вакансия":                  {"anchor.vacancy.ru", 5, kAnchor},
	"открыта вакансия":          {"anchor.vacancy.ru", 5, kAnchor},
	"открыта позиция":           {"anchor.position.ru", 4, kAnchor},
	"ищем":                      {"anchor.seeking.ru", 4, kAnchor},
	"мы ищем":                   {"anchor.seeking.ru", 4, kAnchor},
	"ищем в команду":            {"anchor.team.ru", 4, kAnchor},
	"требуется":                 {"anchor.needed.ru", 4, kAnchor},
	"требуется специалист":      {"anchor.needed.ru", 4, kAnchor},
	"приглашаем в команду":      {"anchor.invite.ru", 4, kAnchor},
	"в команду":                 {"anchor.team.ru", 2, kAnchor},
	"we are hiring":             {"anchor.hiring.en", 5, kAnchor},
	"we're hiring":              {"anchor.hiring.en", 5, kAnchor},
	"hiring":                    {"anchor.hiring.en", 4, kAnchor},
	"job opening":               {"anchor.opening.en", 5, kAnchor},
	"open position":             {"anchor.opening.en", 4, kAnchor},
	"we are looking for":        {"anchor.looking.en", 4, kAnchor},
	"we're looking for":         {"anchor.looking.en", 4, kAnchor},
	"our client is looking for": {"anchor.looking.en", 4, kAnchor},
	"our client is hiring":      {"anchor.hiring.en", 4, kAnchor},
	"join our team":             {"anchor.jointeam.en", 3, kAnchor},
	"otvoreno radno":            {"anchor.vacancy.sr", 5, kAnchor},
	"otvorena pozicija":         {"anchor.vacancy.sr", 5, kAnchor},
	"radno mesto":               {"anchor.vacancy.sr", 4, kAnchor},
	"zaposljavamo":              {"anchor.hiring.sr", 5, kAnchor},
	"trazimo":                   {"anchor.seeking.sr", 4, kAnchor},
	"tražimo kandidata":         {"anchor.seeking.sr", 4, kAnchor},
	"pridruži se timu":          {"anchor.jointeam.sr", 3, kAnchor},

	// --- anchors: application CTA ---
	"send your cv":        {"anchor.cta.en", 4, kAnchor},
	"apply here":          {"anchor.cta.en", 4, kAnchor},
	"apply for this role": {"anchor.cta.en", 4, kAnchor},
	"how to apply":        {"anchor.cta.en", 4, kAnchor},
	"пишите в лс":         {"anchor.cta.ru", 3, kAnchor},
	"отправляйте":         {"anchor.cta.ru", 3, kAnchor},
	"откликнуться":        {"anchor.cta.ru", 4, kAnchor},
	"по всем вопросам":    {"anchor.cta.ru", 2, kAnchor},

	// --- support: seniority ---
	"senior":  {"sup.seniority", 2, kSupport},
	"lead":    {"sup.seniority", 2, kSupport},
	"старший": {"sup.seniority", 2, kSupport},
	"ведущий": {"sup.seniority", 2, kSupport},

	// --- support: remoteness ---
	"remote":       {"sup.remote", 2, kSupport},
	"remote first": {"sup.remote", 2, kSupport},
	"удаленно":     {"sup.remote", 2, kSupport},
	"удалёнка":     {"sup.remote", 2, kSupport},
	"daljinski":    {"sup.remote", 2, kSupport},

	// --- support: stack ---
	"golang":     {"sup.stack.go", 2, kSupport},
	"go":         {"sup.stack.go", 1, kSupport}, // ambiguous token, low weight
	"rust":       {"sup.stack.rust", 2, kSupport},
	"python":     {"sup.stack.python", 2, kSupport},
	"vue":        {"sup.stack.vue", 2, kSupport},
	"postgresql": {"sup.stack.db", 1, kSupport},
	"kafka":      {"sup.stack.infra", 1, kSupport},

	// --- support: employment terms ---
	"full time": {"sup.employment", 1, kSupport},
	"b2b":       {"sup.employment", 1, kSupport},
	"контракт":  {"sup.employment", 1, kSupport},
	"фулл тайм": {"sup.employment", 1, kSupport},

	// --- vetoes: seeker / resume posts ---
	"ищу работу":               {"veto.seeker.ru", 0, kVeto},
	"ищу проект":               {"veto.seeker.ru", 0, kVeto},
	"рассмотрю предложения":    {"veto.seeker.ru", 0, kVeto},
	"рассматриваю предложения": {"veto.seeker.ru", 0, kVeto},
	"открыт к предложениям":    {"veto.seeker.ru", 0, kVeto},
	"открыта к предложениям":   {"veto.seeker.ru", 0, kVeto},
	"в поиске работы":          {"veto.seeker.ru", 0, kVeto},
	"open to work":             {"veto.seeker.en", 0, kVeto},
	"looking for a job":        {"veto.seeker.en", 0, kVeto},
	"looking for work":         {"veto.seeker.en", 0, kVeto},
	"seeking a job":            {"veto.seeker.en", 0, kVeto},
	"available for work":       {"veto.seeker.en", 0, kVeto},
	"available for hire":       {"veto.seeker.en", 0, kVeto},
	"tražim posao":             {"veto.seeker.sr", 0, kVeto},
	"otvoren za posao":         {"veto.seeker.sr", 0, kVeto},
	"мое резюме":               {"veto.resume.ru", 0, kVeto},
	"моё резюме":               {"veto.resume.ru", 0, kVeto},
	"my resume":                {"veto.resume.en", 0, kVeto},
	"my cv":                    {"veto.resume.en", 0, kVeto},

	// --- noise: ads, courses, channel promos ---
	"erid":               {"noise.ad.marker", 4, kNoise}, // RU legal ad token
	"реклама":            {"noise.ad.ru", 3, kNoise},
	"промокод":           {"noise.promo.ru", 3, kNoise},
	"курс":               {"noise.course.ru", 3, kNoise},
	"онлайн курс":        {"noise.course.ru", 3, kNoise},
	"вебинар":            {"noise.course.ru", 3, kNoise},
	"бесплатный вебинар": {"noise.course.ru", 3, kNoise},
	"обучение":           {"noise.course.ru", 2, kNoise},
	"подписывайтесь":     {"noise.channelpromo.ru", 3, kNoise},
	"наш канал":          {"noise.channelpromo.ru", 2, kNoise},
	"free course":        {"noise.course.en", 3, kNoise},
	"free webinar":       {"noise.course.en", 3, kNoise},
	"online course":      {"noise.course.en", 3, kNoise},
	"register now":       {"noise.promo.en", 2, kNoise},
	"limited offer":      {"noise.promo.en", 2, kNoise},
	"discount":           {"noise.promo.en", 2, kNoise},
	"online kurs":        {"noise.course.sr", 3, kNoise},
	"besplatan webinar":  {"noise.course.sr", 3, kNoise},
}

// prefix stems for inflected Cyrillic — checked per token, min length guards
// against short-token collisions.
var stems = []struct {
	p string
	s sig
}{
	{"вакансі", sig{"anchor.vacancy.ua", 5, kAnchor}},
	{"ваканс", sig{"anchor.vacancy.ru", 5, kAnchor}},
	{"нанима", sig{"anchor.hiring.ru", 4, kAnchor}},
	{"требует", sig{"anchor.needed.ru", 4, kAnchor}},
	{"зарплат", sig{"anchor.comp.ru", 3, kAnchor}},
	{"оплат", sig{"anchor.comp.ru", 2, kAnchor}},
	{"собеседован", sig{"sup.process.ru", 2, kSupport}},
	{"удален", sig{"sup.remote", 2, kSupport}},
	{"удалён", sig{"sup.remote", 2, kSupport}},
	{"резюме", sig{"sup.cv.ru", 2, kSupport}},
	{"стажиров", sig{"noise.intern.ru", 2, kNoise}},
}

// roleSet: exact job-title tokens. A role term is what separates a real vacancy
// from a post that merely name-drops a technology.
var roleSet = stringSet(
	// English
	"developer", "engineer", "programmer", "architect", "devops", "sre",
	"qa", "tester", "manager", "analyst", "designer", "administrator",
	"consultant", "specialist", "lead", "director", "intern",
	// Russian
	"разработчик", "инженер", "программист", "архитектор", "тестировщик",
	"менеджер", "аналитик", "дизайнер", "администратор", "специалист", "стажер",
	// Serbian
	"programer", "inženjer", "arhitekta", "menadžer", "analitičar",
	"dizajner", "stručnjak",
)

// rolePrefixes: inflected job-title stems (min-length guarded, like stems).
var rolePrefixes = []string{
	"develop", "engineer", "program", "architect",
	"разработ", "инженер", "программист", "аналитик",
	"inženjer", "programer",
}

var (
	reMoney = regexp.MustCompile(`(?i)(\$|€|₽|\beur\b|\busd\b|\brub\b|\brsd\b)\s?\d{2,7}|\b\d{1,3}\s?k\b|\b\d{4,7}\s?(руб|дин|rsd)`)
	reRange = regexp.MustCompile(`(?i)\b(от|до|from|up to)\s?\d{2,7}`)
)

const maxGram = 3

// Prefilter is the ergonomic entry point: it normalizes the raw post text and
// classifies it with DefaultMatchConfig. Use Match when you batch-normalize upstream.
func Prefilter(text string) Result {
	return Match(common.HybridNormalize(text), DefaultMatchConfig())
}

// Match runs on hash-normalized text (folded case, homoglyphs collapsed to a
// single alphabet, URLs/handles stripped). It must NOT run on the raw prompt
// text — homoglyph substitution defeats every lookup below.
func Match(norm string, cfg Config) Result {
	toks := tokenize(norm)
	r := Result{Tokens: len(toks), LexVersion: LexVersion}

	if len(toks) == 0 {
		r.Class, r.Reason = ClassNoise, "empty message"
		return r
	}

	fired := make(map[string]bool, 16)
	markFired := func(id string) {
		if id == "" || fired[id] {
			return
		}
		fired[id] = true
		r.Signals = append(r.Signals, id)
	}
	add := func(s sig) {
		if s.id == "" || fired[s.id] {
			return
		}
		markFired(s.id)
		switch s.k {
		case kAnchor:
			r.Anchors++
			r.Score += s.w
		case kSupport:
			r.Score += s.w
		case kRole:
			r.Roles++
			r.Score += s.w
		case kNoise:
			r.NoiseScore += s.w
		}
	}

	var vetoed bool
	for i := range toks {
		for n := 1; n <= maxGram && i+n <= len(toks); n++ {
			g := strings.Join(toks[i:i+n], " ")
			if s, ok := phrases[g]; ok {
				if s.k == kVeto {
					vetoed = true
					markFired(s.id)
					continue
				}
				add(s)
			}
		}

		t := toks[i]
		if _, ok := roleSet[t]; ok {
			add(sig{"role.term", 2, kRole})
		}
		if _, ok := targetSet[t]; ok {
			r.Targeted = true
			markFired("target." + t)
		}
		if len([]rune(t)) >= 5 {
			for _, st := range stems {
				if strings.HasPrefix(t, st.p) {
					add(st.s)
					break
				}
			}
			for _, rp := range rolePrefixes {
				if strings.HasPrefix(t, rp) {
					add(sig{"role.stem", 2, kRole})
					break
				}
			}
		}
	}

	if reMoney.MatchString(norm) {
		add(sig{"anchor.comp.numeric", 3, kAnchor})
	} else if reRange.MatchString(norm) {
		add(sig{"anchor.comp.range", 1, kAnchor})
	}

	switch {
	case vetoed && r.Anchors < cfg.VetoAnchorGuard:
		r.Class, r.Reason = ClassCandidate, "job-seeker language"
	case r.NoiseScore >= cfg.NoiseThreshold && r.Anchors == 0 && r.Roles == 0:
		r.Class, r.Reason = ClassNoise, "promotion, course, or event language"
	case r.Tokens < cfg.MinTokens && r.Score == 0:
		r.Class, r.Reason = ClassNoise, "too short, no signal"
	case r.Anchors >= 1 && r.Roles >= 1 && r.Score >= cfg.JobThreshold:
		r.Class, r.Reason = ClassVacancy, "hiring intent, role term, and strong score"
	case r.Anchors >= 2:
		r.Class, r.Reason = ClassVacancy, "multiple hiring anchors"
	case r.Anchors >= 1 && r.Score >= cfg.JobThreshold:
		r.Class, r.Reason = ClassVacancy, "hiring anchor and strong score"
	default:
		r.Class, r.Reason = ClassUncertain, "insufficient keyword evidence"
	}

	// A post that clears the forwarding bar (vacancy or uncertain) and names one
	// of our target technologies is the priority bucket. Candidate/Noise are left
	// untouched — a job-seeker or a course that mentions Go is not a target.
	if r.Targeted && (r.Class == ClassVacancy || r.Class == ClassUncertain) {
		r.Class = ClassTarget
		r.Reason = "target technology present; " + r.Reason
	}
	return r
}

func tokenize(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func stringSet(values ...string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		result[value] = struct{}{}
	}
	return result
}
