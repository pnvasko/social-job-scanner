package analyzer

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// candidateProfileFile is the JSON candidate profile, read from the data
// directory at startup (not embedded, so it can be edited without a rebuild and
// kept out of the repo). It is substituted into the final-stage prompt.
const candidateProfileFile = "candidate_profile.json"

//go:embed prompts/estimateJob.md
var EstimateJob string

// EstimateJobGrammar is the GBNF grammar that constrains the estimate output
// to complete, enum-valid JSON with a length-bounded reason. This build's
// json_schema response_format is broken ("failed to initialize samplers"),
// but the raw grammar field works, so the schema is enforced this way.
//
//go:embed prompts/estimateJob.gbnf
var EstimateJobGrammar string

// ChannelQualityEvaluator rates a whole channel from a sample of its messages.
// (Named after the prompt file so the EstimateChannel action const is free.)
// It carries {{...}} placeholders; use ChannelPrompt to fill them.
//
//go:embed prompts/channelQualityEvaluator.md
var ChannelQualityEvaluator string

//
//go:embed prompts/finalStage.md
var FinalStageEvaluator string

// Candidate profile the channel evaluator matches vacancies against. Values
// must stay lowercase canonical identifiers, they are quoted into the prompt.
var (
	TargetTechnologies = []string{"go", "python", "vue", "rust"}
	AcceptedWorkTypes  = []string{"fully_remote", "remote_optional"}
	AcceptedLevels     = []string{"middle", "senior", "lead"}
)

// ChannelPrompt returns the channel evaluator prompt with the candidate
// profile substituted. Without this the model receives the literal
// {{TARGET_TECHNOLOGIES}} placeholders and cannot apply the profile rules.
func ChannelPrompt() string {
	return strings.NewReplacer(
		"{{TARGET_TECHNOLOGIES}}", jsonList(TargetTechnologies),
		"{{ACCEPTED_WORK_TYPES}}", jsonList(AcceptedWorkTypes),
		"{{ACCEPTED_LEVELS}}", jsonList(AcceptedLevels),
	).Replace(ChannelQualityEvaluator)
}

// JobPrompt returns the final-stage prompt with the loaded candidate profile
// substituted for the {{CANDIDATE_PROFILE_JSON}} placeholder.
func (a *Analyzer) JobPrompt() string {
	return strings.NewReplacer(
		"{{CANDIDATE_PROFILE_JSON}}", a.candidateProfile,
	).Replace(FinalStageEvaluator)
}

// loadCandidateProfile reads and validates the candidate profile JSON from the
// data directory. The content is injected verbatim into the final-stage prompt,
// so it must be valid JSON; a missing or malformed file fails at startup.
func loadCandidateProfile(dataPath string) (string, error) {
	path := filepath.Join(dataPath, candidateProfileFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read candidate profile %s: %w", path, err)
	}
	if !json.Valid(data) {
		return "", fmt.Errorf("candidate profile %s is not valid JSON", path)
	}
	return string(data), nil
}

func jsonList(values []string) string {
	b, err := json.Marshal(values)
	if err != nil {
		return "[]"
	}
	return string(b)
}
