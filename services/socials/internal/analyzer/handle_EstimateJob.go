package analyzer

import (
	"errors"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared"
)

func (a *Analyzer) EstimateJob(cmd *Command) {
	if cmd.Request.Data == "" {
		cmd.Reply(&Response{Id: cmd.Id, Error: fmt.Errorf("empty message text")})
		return
	}
	params := responses.ResponseNewParams{
		// gpt-5.6-luna: lowest cost/latency
		// gpt-5.6-terra: better accuracy for ambiguous vacancies
		Model:        shared.ResponsesModel(a.config.OpenAiModel),
		Instructions: openai.String(a.JobPrompt()),
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String(fmt.Sprintf("## Vacancy\n%s\n", cmd.Request.Data)),
		},
		// Enforce valid JSON matching the schema.
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigParamOfJSONSchema(
				"job_match",
				jobExtractionSchema(),
			),
		},
		// Explicitly override the model's potentially higher default.
		Reasoning: shared.ReasoningParam{
			Effort: openai.ReasoningEffortLow,
		},

		// Includes reasoning and visible JSON tokens.
		// It is a limit, not a token reservation.
		MaxOutputTokens: openai.Int(1400),

		// Stateless request.
		Store: openai.Bool(false),

		// Reuse for every request with the same prompt and schema version.
		PromptCacheKey: openai.String("job-match-v1"),
	}

	resp, err := a.openAiCli.Responses.New(a.ctx, params)
	if err != nil {
		cmd.Reply(&Response{Id: cmd.Id, Error: err})
		return
	}

	if resp.Status == "incomplete" {
		cmd.Reply(&Response{Id: cmd.Id, Error: fmt.Errorf(
			"incomplete OpenAI response: %+v",
			resp.IncompleteDetails,
		)})
		return
	}

	output := resp.OutputText()
	if output == "" {
		cmd.Reply(&Response{Id: cmd.Id, Error: errors.New("empty model output")})
		return
	}
	cmd.Reply(&Response{Id: cmd.Id, Data: resp.OutputText()})
}

func jobExtractionSchema() map[string]any {
	stringArray := func() map[string]any {
		return map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "string",
			},
		}
	}
	matchedQualification := func() map[string]any {
		return map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required": []string{
				"qualification",
				"evidence",
			},
			"properties": map[string]any{
				"qualification": map[string]any{
					"type": "string",
				},
				"evidence": stringArray(),
			},
		}
	}

	qualificationGap := func() map[string]any {
		return map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required": []string{
				"qualification",
				"reason",
			},
			"properties": map[string]any{
				"qualification": map[string]any{
					"type": "string",
				},
				"reason": map[string]any{
					"type": "string",
				},
			},
		}
	}

	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required": []string{
			"score",
			"classification",
			"application_recommended",
			"summary",
			"matched_required_qualifications",
			"unverified_required_qualifications",
			"work_arrangement",
			"preferred_qualification_gaps",
			"hard_gaps",
			"core_required_skill_gaps",
			"decision",
		},
		"properties": map[string]any{
			"score": map[string]any{
				"type":    "integer",
				"minimum": 0,
				"maximum": 100,
			},
			"classification": map[string]any{
				"type": "string",
				"enum": []string{
					"strong_match",
					"good_match",
					"partial_match",
					"weak_match",
				},
			},
			"application_recommended": map[string]any{
				"type": "boolean",
			},
			"summary": map[string]any{
				"type": "string",
			},
			"matched_required_qualifications": map[string]any{
				"type":  "array",
				"items": matchedQualification(),
			},
			"unverified_required_qualifications": map[string]any{
				"type":  "array",
				"items": qualificationGap(),
			},
			"work_arrangement": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required": []string{
					"vacancy",
					"candidate",
					"match",
				},
				"properties": map[string]any{
					"vacancy": map[string]any{
						"type": "string",
					},
					"candidate": map[string]any{
						"type": "string",
					},
					"match": map[string]any{
						"type": "boolean",
					},
				},
			},
			"preferred_qualification_gaps": map[string]any{
				"type":  "array",
				"items": qualificationGap(),
			},
			"hard_gaps":                stringArray(),
			"core_required_skill_gaps": stringArray(),
			"decision": map[string]any{
				"type": "string",
			},
		},
	}
}
