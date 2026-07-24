package models

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/segmentio/encoding/json"
)

type Recommendation string
type ChannelEstimate struct {
	Recommendation       Recommendation      `json:"recommendation"`
	WindowDays           int                 `json:"window_days"`
	TotalMessages        int                 `json:"total_messages"`
	UniqueVacancies      int                 `json:"unique_vacancies"`
	FullMatches          int                 `json:"full_matches"`
	PartialMatches       int                 `json:"partial_matches"`
	InsufficientEvidence int                 `json:"insufficient_evidence"`
	NonMatches           int                 `json:"non_matches"`
	CandidatePosts       int                 `json:"candidate_posts"`
	SignalRate           float64             `json:"signal_rate"`
	FullPerWeek          float64             `json:"full_per_week"`
	RelevantPerWeek      float64             `json:"relevant_per_week"`
	FullFitRate          float64             `json:"full_fit_rate"`
	FullIDs              []string            `json:"full_ids,omitempty"`
	PartialIDs           []string            `json:"partial_ids,omitempty"`
	Vacancies            []VacancyAssessment `json:"vacancies"`

	// Normalized counts vacancies repaired by normalizeVacancy; Invalid holds
	// the ones dropped by validation. Both are extraction-quality signals, not
	// verdict inputs: a rising count means the model is drifting from the
	// prompt contract.
	Normalized int      `json:"normalized"`
	Invalid    []string `json:"invalid,omitempty"`
}

type VacancyAssessment struct {
	Vacancy Vacancy      `json:"vacancy"`
	Match   VacancyMatch `json:"match"`
	Reason  string       `json:"reason"`
}

type Vacancy struct {
	CanonicalMessageID string      `json:"canonical_message_id"`
	SourceMessageIDs   []string    `json:"source_message_ids"`
	Company            *string     `json:"company"`
	RoleTitle          string      `json:"role_title"`
	RoleCategory       string      `json:"role_category"`
	DetectedLevels     *LevelState `json:"detected_levels"`
	WorkType           string      `json:"work_type"`
	MatchedStack       *StackState `json:"matched_stack"`
	Evidence           string      `json:"evidence"`
}

type VacancyMatch string

const (
	FullMatch            VacancyMatch = "full_match"
	PartialMatch         VacancyMatch = "partial_match"
	InsufficientEvidence VacancyMatch = "insufficient_evidence"
	NonMatch             VacancyMatch = "non_match"
)

type LevelState struct {
	Known  bool     // false => JSON null (seniority not stated) => partial-eligible
	Levels []string // when Known, the stated levels (may include "other")
}

func (l *LevelState) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if string(b) == "null" {
		l.Known = false
		return nil
	}
	var arr []string
	if err := json.Unmarshal(b, &arr); err != nil {
		return err
	}
	// defensive: prompt forbids empty array, but treat [] as "unknown" not "known-empty"
	if len(arr) == 0 {
		l.Known = false
		return nil
	}
	l.Known = true
	l.Levels = arr
	return nil
}

// MarshalJSON mirrors UnmarshalJSON's tri-state so an estimate round-trips
// through the stored blob and the API: unknown (or empty) => JSON null, known
// => a plain ["junior", ...] array. Without this the struct would serialize as
// {"Known":...,"Levels":...}, which UnmarshalJSON cannot read back.
func (l LevelState) MarshalJSON() ([]byte, error) {
	if !l.Known || len(l.Levels) == 0 {
		return []byte("null"), nil
	}
	return json.Marshal(l.Levels)
}

type StackState struct {
	Known bool                // false => JSON null (unknown)
	Techs []MatchedTechnology // empty && Known => {} (described, no target tech)
}

func (s *StackState) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)

	if string(b) == "null" {
		s.Known = false
		return nil
	}

	s.Known = true
	if len(b) == 0 {
		return nil
	}

	switch b[0] {
	case '{':
		// object form: {"go":"primary","python":"mentioned"}
		var m map[string]string
		if err := json.Unmarshal(b, &m); err != nil {
			return fmt.Errorf("matched_stack object: %w", err)
		}
		for tech, usage := range m {
			s.Techs = append(s.Techs, MatchedTechnology{
				Technology: strings.ToLower(strings.TrimSpace(tech)),
				Usage:      strings.ToLower(strings.TrimSpace(usage)),
			})
		}
	case '[':
		// array form: [{"technology":"python","usage":"required"}]
		var arr []MatchedTechnology
		if err := json.Unmarshal(b, &arr); err != nil {
			return fmt.Errorf("matched_stack array: %w", err)
		}
		for _, t := range arr {
			s.Techs = append(s.Techs, MatchedTechnology{
				Technology: strings.ToLower(strings.TrimSpace(t.Technology)),
				Usage:      strings.ToLower(strings.TrimSpace(t.Usage)),
			})
		}
	default:
		return fmt.Errorf("matched_stack: unexpected JSON %q", b[0])
	}

	// Note: `[]` and `{}` both -> Known=true, empty Techs (described, no target tech).
	// Only `null` -> Known=false. This preserves your tri-state.
	return nil
}

// MarshalJSON mirrors UnmarshalJSON's tri-state: unknown => JSON null, described
// with no target tech => [], otherwise the [{"technology","usage"}, ...] array
// form (which UnmarshalJSON accepts). Without this the struct would serialize as
// {"Known":...,"Techs":...}, which cannot be read back.
func (s StackState) MarshalJSON() ([]byte, error) {
	if !s.Known {
		return []byte("null"), nil
	}
	if len(s.Techs) == 0 {
		return []byte("[]"), nil
	}
	return json.Marshal(s.Techs)
}

type MatchedTechnology struct {
	Technology string `json:"technology"`
	Usage      string `json:"usage"`
}
