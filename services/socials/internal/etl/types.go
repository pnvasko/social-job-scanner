package etl

type messageRow struct {
	id     string
	text   string
	peerId int

	normalizedText string
	textHash       uint64
	simHash        uint64
	embedding      []byte
	duplicate      int
	duplicateOf    string
	duplicateType  string
	updated        bool
	result         *Result
}

// verdict is the analyzer answer, see prompts/estimateJob.md.
type verdict struct {
	Priority      string   `json:"priority"`
	Reason        string   `json:"reason"`
	MatchedStack  []string `json:"matched_stack"`
	DetectedRole  string   `json:"detected_role"`
	DetectedLevel string   `json:"detected_level"`
	IsSpam        bool     `json:"is_spam"`
}
