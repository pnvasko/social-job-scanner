package analyzer

import (
	"errors"
	"fmt"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

func (a *Analyzer) EstimateChannel(cmd *Command) {
	if cmd.Request.Data == "" {
		cmd.Reply(&Response{Id: cmd.Id, Error: fmt.Errorf("empty message text")})
		return
	}

	targetTechnologies := []string{
		"go",
		"python",
		"vue",
		"rust",
	}

	format := responses.ResponseFormatTextConfigParamOfJSONSchema(
		"channel_vacancy_extraction",
		channelExtractionSchema(targetTechnologies),
	)

	format.OfJSONSchema.Strict = openai.Bool(true)
	format.OfJSONSchema.Description = openai.String(
		"Unique concrete vacancies extracted from Telegram channel messages.",
	)

	contentItems := []responses.ResponseInputContentUnionParam{
		{OfInputText: &responses.ResponseInputTextParam{Text: cmd.Request.Data}},
	}

	var items []responses.ResponseInputItemUnionParam
	items = append(items, responses.ResponseInputItemParamOfInputMessage(contentItems, "user"))

	// ChannelPrompt fills the candidate-profile placeholders; the raw prompt
	// would reach the model as literal {{TARGET_TECHNOLOGIES}}.
	estimatePrompt := ChannelPrompt()

	params := responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{
			OfInputItemList: items,
		},
		Store:        openai.Bool(false),
		Model:        a.config.OpenAiModel,
		Instructions: openai.String(estimatePrompt),
		// force syntactically valid JSON; the prompt alone is not binding
		Text: responses.ResponseTextConfigParam{
			Format:    format,
			Verbosity: responses.ResponseTextConfigVerbosityLow,
		},
		//Text: responses.ResponseTextConfigParam{
		//	Format: responses.ResponseFormatTextConfigUnionParam{
		//		OfJSONObject: &shared.ResponseFormatJSONObjectParam{},
		//	},
		//},
	}

	if !strings.HasPrefix(a.config.OpenAiModel, "gpt-5.6") {
		params.Temperature = openai.Float(0.1)
	} else {
		params.Reasoning = openai.ReasoningParam{
			Effort: openai.ReasoningEffortLow,
		}
	}

	// https://developers.openai.com/api/docs/guides/tools-web-search
	// const response = await client.responses.create({
	//  model: "gpt-5.6",
	//  tools: [{ type: "web_search" }],
	//  input: "What was a positive news story from today?",
	//});

	resp, err := a.openAiCli.Responses.New(a.ctx, params)
	if err != nil {
		cmd.Reply(&Response{Id: cmd.Id, Error: err})
		return
	}
	output := resp.OutputText()
	if output == "" {
		cmd.Reply(&Response{Id: cmd.Id, Error: errors.New("empty model output")})
		return
	}

	cmd.Reply(&Response{Id: cmd.Id, Data: resp.OutputText()})
}

func channelExtractionSchema(targetTechnologies []string) map[string]any {
	levelEnum := []string{
		"junior",
		"middle",
		"senior",
		"lead",
		"staff",
		"principal",
		"engineering_manager",
		"head_of_engineering",
		"other",
	}

	usageEnum := []string{
		"required",
		"primary",
		"preferred",
		"mentioned",
	}

	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required": []string{
			"vacancies",
			"candidate_post_message_ids",
		},
		"properties": map[string]any{
			"vacancies": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required": []string{
						"canonical_message_id",
						"source_message_ids",
						"company",
						"role_title",
						"role_category",
						"detected_levels",
						"work_type",
						"matched_stack",
						"evidence",
					},
					"properties": map[string]any{
						"canonical_message_id": map[string]any{
							"type": "string",
						},
						"source_message_ids": map[string]any{
							"type":     "array",
							"minItems": 1,
							"items": map[string]any{
								"type": "string",
							},
						},
						"company": map[string]any{
							"anyOf": []any{
								map[string]any{"type": "string"},
								map[string]any{"type": "null"},
							},
						},
						"role_title": map[string]any{
							"type": "string",
						},
						"role_category": map[string]any{
							"type": "string",
							"enum": []string{
								"software_engineering",
								"engineering_leadership",
								"other",
								"unknown",
							},
						},
						"detected_levels": map[string]any{
							"anyOf": []any{
								map[string]any{
									"type":     "array",
									"minItems": 1,
									"items": map[string]any{
										"type": "string",
										"enum": levelEnum,
									},
								},
								map[string]any{"type": "null"},
							},
						},
						"work_type": map[string]any{
							"type": "string",
							"enum": []string{
								"fully_remote",
								"remote_optional",
								"on_site",
								"unknown",
							},
						},
						"matched_stack": map[string]any{
							"anyOf": []any{
								map[string]any{
									"type": "array",
									"items": map[string]any{
										"type":                 "object",
										"additionalProperties": false,
										"required": []string{
											"technology",
											"usage",
										},
										"properties": map[string]any{
											"technology": map[string]any{
												"type": "string",
												"enum": targetTechnologies,
											},
											"usage": map[string]any{
												"type": "string",
												"enum": usageEnum,
											},
										},
									},
								},
								map[string]any{"type": "null"},
							},
						},
						"evidence": map[string]any{
							"type": "string",
						},
					},
				},
			},
			"candidate_post_message_ids": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "string",
				},
			},
		},
	}
}
