package mcpapi

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
)

func registerProposalTools(server *mcp.Server, runtime *toolRuntime) {
	addTool(server, &mcp.Tool{
		Name:        "list_proposals",
		Description: "List this connection's proposed changes that are pending or were decided in the last 7 days.",
	},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (resumeapi.AgentResponse, error) {
			return runtime.execute(ctx, oauthsrv.ScopeResumesRead, resumeapi.AgentCall{Operation: resumeapi.AgentListProposals})
		},
		func(_ emptyInput, body []byte) (resumeapi.AgentProposals, error) {
			var envelope struct {
				Data resumeapi.AgentProposals `json:"data"`
			}
			if err := json.Unmarshal(body, &envelope); err != nil || envelope.Data.Proposals == nil {
				return resumeapi.AgentProposals{}, closedToolError("agent_access_unavailable")
			}
			return envelope.Data, nil
		})
}
