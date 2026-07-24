package models

// JobMatch is the top level of the EstimateJob response (see
// analyzer.jobExtractionSchema). The nested arrays are kept only in the raw
// JSON stored in message_estimates.result; these scalars drive the DB verdict.
type JobMatch struct {
	Score                  int    `json:"score"`
	Classification         string `json:"classification"`
	ApplicationRecommended bool   `json:"application_recommended"`
	Summary                string `json:"summary"`
	Decision               string `json:"decision"`
}
