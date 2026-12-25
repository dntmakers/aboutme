package mcpapi

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/projectapi"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
)

type reviewedProjectOutput struct {
	Project map[string]any `json:"project"`
	Review  reviewOutput   `json:"review"`
	View    map[string]any `json:"view,omitempty"`
}

type reviewedProjectMutationOutput struct {
	Outcome string `json:"outcome"`
	projectMutationOutput
}

type reviewedUpdateProjectOutput struct {
	Outcome string `json:"outcome"`
	updateProjectOutput
	View map[string]any `json:"view,omitempty"`

	UnsourcedClaims []resumeclaim.Item `json:"unsourced_claims,omitempty"`
}

type reviewedDeleteProjectOutput struct {
	Outcome string `json:"outcome"`
	deleteProjectOutput
}

func registerGetProject(server *mcp.Server, runtime *toolRuntime, tool *mcp.Tool, call toolCall[projectIDInput]) {
	addReviewedTool(server, runtime, tool, call,
		func(_ projectIDInput, body []byte) (projectOutput, error) {
			project, err := projectData(body)
			return projectOutput{Project: project}, err
		},
		func(_ projectIDInput, body []byte) (reviewedProjectOutput, error) { return reviewedProject(body) })
}

func reviewedProject(body []byte) (reviewedProjectOutput, error) {
	var envelope struct {
		Data   map[string]any `json:"data"`
		Review *reviewOutput  `json:"review"`
		View   map[string]any `json:"view"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil || envelope.Data == nil || envelope.Review == nil {
		return reviewedProjectOutput{}, closedToolError("agent_access_unavailable")
	}
	return reviewedProjectOutput{Project: envelope.Data, Review: *envelope.Review, View: envelope.View}, nil
}

func reviewedProjectUpdate(input updateProjectInput, body []byte) (reviewedUpdateProjectOutput, error) {
	output, err := updatedProject(input, body)
	if err != nil {
		return reviewedUpdateProjectOutput{}, err
	}
	out := reviewedUpdateProjectOutput{Outcome: outcomeSaved, updateProjectOutput: output}
	data, err := projectData(body)
	if err != nil {
		return reviewedUpdateProjectOutput{}, err
	}
	if data["outcome"] != outcomeProposed {
		return out, nil
	}
	view, ok := data["view"].(map[string]any)
	if !ok {
		return reviewedUpdateProjectOutput{}, closedToolError("agent_access_unavailable")
	}
	out.Outcome, out.View = outcomeProposed, view
	var envelope struct {
		Data struct {
			UnsourcedClaims []resumeclaim.Item `json:"unsourced_claims"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return reviewedUpdateProjectOutput{}, closedToolError("agent_access_unavailable")
	}
	out.UnsourcedClaims = envelope.Data.UnsourcedClaims
	return out, nil
}

func reviewedProjectDeletion(input deleteProjectInput, body []byte) (reviewedDeleteProjectOutput, error) {
	output, err := deletedProject(input, body)
	if err != nil {
		return reviewedDeleteProjectOutput{}, err
	}
	out := reviewedDeleteProjectOutput{Outcome: outcomeSaved, deleteProjectOutput: output}
	if !output.Deleted {
		out.Outcome = outcomeProposed
	}
	return out, nil
}

func registerUpdateProject(server *mcp.Server, runtime *toolRuntime) {
	update := func(ctx context.Context, input updateProjectInput, source *resumeclaim.Source) (resumeapi.AgentResponse, error) {
		payload, err := projectPayload(input.Document, &input.Slug)
		if err != nil {
			return resumeapi.AgentResponse{}, err
		}
		return runtime.executeProject(ctx, projectsChangeScopes, projectapi.AgentCall{
			Operation: projectapi.AgentUpdateProject, IdempotencyKey: input.IdempotencyKey,
			ProjectID: input.ProjectID, Revision: input.Revision, Payload: payload, Source: source,
		})
	}
	tool := &mcp.Tool{Name: "update_project", Description: "Replace a library project's slug and complete document using revision compare-and-swap."}
	if !runtime.changeReview {
		addTool(server, tool, func(ctx context.Context, _ *mcp.CallToolRequest, input updateProjectInput) (resumeapi.AgentResponse, error) {
			return update(ctx, input, nil)
		}, updatedProject)
		return
	}
	tool.InputSchema = sourcedProjectSchema()
	addTool(server, tool, func(ctx context.Context, _ *mcp.CallToolRequest, input sourcedProjectInput) (resumeapi.AgentResponse, error) {
		source, err := parseSource(input.Source)
		if err != nil {
			return resumeapi.AgentResponse{}, err
		}
		return update(ctx, input.updateProjectInput, source)
	}, func(input sourcedProjectInput, body []byte) (reviewedUpdateProjectOutput, error) {
		return reviewedProjectUpdate(input.updateProjectInput, body)
	})
}
