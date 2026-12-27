package mcpapi

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/resumetext"
)

const uuidTextLength = 36

const comparisonInputSchema = `{"type":"object","properties":{"resume_id":{"type":"string","minLength":36,"maxLength":36,` +
	`"description":"resume UUID"}},"required":["resume_id"],"additionalProperties":false}`

func registerComparisonTool(server *mcp.Server, runtime *toolRuntime) {
	mcp.AddTool(server, presented(&mcp.Tool{
		Name:        "get_resume_for_comparison",
		Description: "Return one resume as plain text lines for comparing with a job post in this conversation. Takes only the resume id. Records nothing.",
		InputSchema: json.RawMessage(comparisonInputSchema),
	}),
		func(ctx context.Context, _ *mcp.CallToolRequest, input resumeIDInput) (*mcp.CallToolResult, resumetext.Comparison, error) {
			if len(input.ResumeID) != uuidTextLength || uuid.Validate(input.ResumeID) != nil {
				return nil, resumetext.Comparison{}, closedToolError("validation_failed")
			}
			response, err := runtime.execute(ctx, oauthsrv.ScopeResumesRead, resumeapi.AgentCall{
				Operation: resumeapi.AgentGetResume, ResumeID: input.ResumeID,
			})
			if err != nil {
				return nil, resumetext.Comparison{}, err
			}
			comparison, err := comparisonOf(response.Body)
			return nil, comparison, err
		})
}

func comparisonOf(body []byte) (resumetext.Comparison, error) {
	var envelope struct {
		Data *struct {
			ID       string        `json:"id"`
			Revision string        `json:"revision"`
			Title    string        `json:"title"`
			Lng      string        `json:"lng"`
			Document schema.Resume `json:"document"`
		} `json:"data"`
		View *struct {
			Title    string        `json:"title"`
			Lng      string        `json:"lng"`
			Document schema.Resume `json:"document"`
		} `json:"view"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil || envelope.Data == nil ||
		envelope.Data.ID == "" || envelope.Data.Revision == "" {
		return resumetext.Comparison{}, closedToolError("agent_access_unavailable")
	}
	data := envelope.Data
	if view := envelope.View; view != nil {
		data.Title, data.Lng, data.Document = view.Title, view.Lng, view.Document
	}
	return resumetext.Compare(data.ID, data.Revision, data.Title, data.Lng, data.Document), nil
}
