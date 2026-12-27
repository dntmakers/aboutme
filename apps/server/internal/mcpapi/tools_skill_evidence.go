package mcpapi

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
)

type SkillEvidenceExecutor interface {
	ExecuteAgent(context.Context, resumeapi.AgentPrincipal, string) resumeapi.AgentResponse
}

const skillEvidenceInputSchema = `{"type":"object","properties":{"resume_id":{"type":"string","minLength":36,"maxLength":36,` +
	`"description":"resume UUID"}},"required":["resume_id"],"additionalProperties":false}`

type skillEvidenceOutput struct {
	SkillEvidence map[string]any `json:"skill_evidence"`
}

func registerSkillEvidenceTool(server *mcp.Server, runtime *toolRuntime) {
	mcp.AddTool(server, presented(&mcp.Tool{
		Name:        "get_skill_evidence",
		Description: "Return the skills one resume lists and, for each, the owner's library projects that use it and whether those projects carry GitHub items the owner authored or owns. A state is a record, not a level or a score. Takes only the resume id. Records nothing.",
		InputSchema: json.RawMessage(skillEvidenceInputSchema),
	}),
		func(ctx context.Context, _ *mcp.CallToolRequest, input resumeIDInput) (*mcp.CallToolResult, skillEvidenceOutput, error) {
			if len(input.ResumeID) != uuidTextLength || uuid.Validate(input.ResumeID) != nil {
				return nil, skillEvidenceOutput{}, closedToolError("validation_failed")
			}
			authority, err := runtime.require(ctx, oauthsrv.ScopeResumesRead, oauthsrv.ScopeProjectsRead)
			if err != nil {
				return nil, skillEvidenceOutput{}, err
			}
			response := runtime.skillEvidence.ExecuteAgent(ctx, authority.agent, input.ResumeID)
			if response.Status != http.StatusOK {
				return nil, skillEvidenceOutput{}, mapAgentResponseError(response)
			}
			return skillEvidenceResult(response.Body)
		})
}

func skillEvidenceResult(body []byte) (*mcp.CallToolResult, skillEvidenceOutput, error) {
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	var view map[string]any
	if json.Unmarshal(body, &envelope) != nil || json.Unmarshal(envelope.Data, &view) != nil || view == nil {
		return nil, skillEvidenceOutput{}, closedToolError("agent_access_unavailable")
	}
	text := `{"skill_evidence":` + string(envelope.Data) + `}`
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, skillEvidenceOutput{SkillEvidence: view}, nil
}
