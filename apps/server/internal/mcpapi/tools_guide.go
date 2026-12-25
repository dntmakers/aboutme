package mcpapi

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/assistantguide"
)

type getGuideInput struct {
	Guide    string `json:"guide"`
	Language string `json:"language,omitempty"`
}

type getGuideOutput struct {
	Guide    string `json:"guide"`
	Language string `json:"language"`
	Text     string `json:"text"`
}

func getGuideInputSchema() (json.RawMessage, error) {
	return json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"guide":    map[string]any{"type": "string", "enum": assistantguide.Names(), "description": "guide name"},
			"language": map[string]any{"type": "string", "enum": assistantguide.Languages(), "description": "guide language, vi when absent"},
		},
		"required":             []string{"guide"},
		"additionalProperties": false,
	})
}

func registerGuideTool(server *mcp.Server, runtime *toolRuntime) {
	schema, err := getGuideInputSchema()
	if err != nil {
		panic("mcp tools: get_guide input schema: " + err.Error())
	}
	mcp.AddTool(server, presented(&mcp.Tool{
		Name:        "get_guide",
		Description: "Return aboutme's own guide for one task as text. Use it before reviewing a resume (review_resume), comparing one with a job post (compare_job_post), planning a career path (plan_career_path) or practicing for an interview (practice_interview).",
		InputSchema: schema,
	}),
		func(ctx context.Context, _ *mcp.CallToolRequest, input getGuideInput) (*mcp.CallToolResult, getGuideOutput, error) {
			if _, err := runtime.require(ctx); err != nil {
				return nil, getGuideOutput{}, err
			}
			language := guideLanguage(input.Language)
			text, err := assistantguide.Text(input.Guide, language, runtime.changeReview)
			if err != nil {
				return nil, getGuideOutput{}, closedToolError("validation_failed")
			}
			return nil, getGuideOutput{Guide: input.Guide, Language: language, Text: text}, nil
		})
}
