package mcpapi

import (
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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
