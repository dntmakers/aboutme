package mcpapi

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/resumeapi"
)

const (
	outcomeSaved    = "saved"
	outcomeProposed = "proposed"
)

type reviewOutput struct {
	Effective bool `json:"effective"`
}

type reviewedResumeOutput struct {
	State  map[string]any `json:"state"`
	Review reviewOutput   `json:"review"`
	View   map[string]any `json:"view,omitempty"`
}

type reviewedMutationOutput struct {
	Outcome string `json:"outcome"`
	mutationOutput
	View map[string]any `json:"view,omitempty"`
}

type reviewedDeleteResumeOutput struct {
	Outcome string `json:"outcome"`
	deleteResumeOutput
}

type reviewedProjectMutationOutput struct {
	Outcome string `json:"outcome"`
	projectMutationOutput
}

type reviewedUpdateProjectOutput struct {
	Outcome string `json:"outcome"`
	updateProjectOutput
}

type reviewedDeleteProjectOutput struct {
	Outcome string `json:"outcome"`
	deleteProjectOutput
}

type toolCall[In any] func(context.Context, *mcp.CallToolRequest, In) (resumeapi.AgentResponse, error)

type toolAnswer[In, Out any] func(In, []byte) (Out, error)

func addTool[In, Out any](server *mcp.Server, tool *mcp.Tool, call toolCall[In], answer toolAnswer[In, Out]) {
	mcp.AddTool(server, presented(tool),
		func(ctx context.Context, request *mcp.CallToolRequest, input In) (*mcp.CallToolResult, Out, error) {
			var none Out
			response, err := call(ctx, request, input)
			if err != nil {
				return nil, none, err
			}
			output, err := answer(input, response.Body)
			return nil, output, err
		})
}

func addReviewedTool[In, Plain, Reviewed any](server *mcp.Server, runtime *toolRuntime, tool *mcp.Tool, call toolCall[In],
	plain toolAnswer[In, Plain], reviewed toolAnswer[In, Reviewed],
) {
	if runtime.changeReview {
		addTool(server, tool, call, reviewed)
		return
	}
	addTool(server, tool, call, plain)
}

func addResumeWrite[In any](server *mcp.Server, runtime *toolRuntime, tool *mcp.Tool, call toolCall[In]) {
	addReviewedTool(server, runtime, tool, call,
		func(_ In, body []byte) (mutationOutput, error) { return responseMutation(body) },
		func(_ In, body []byte) (reviewedMutationOutput, error) { return reviewedMutation(body) })
}

func reviewedMutation(body []byte) (reviewedMutationOutput, error) {
	saved, err := responseMutation(body)
	if err != nil {
		return reviewedMutationOutput{}, err
	}
	out := reviewedMutationOutput{Outcome: outcomeSaved, mutationOutput: saved}
	proposed, err := proposedData(body)
	if err != nil {
		return reviewedMutationOutput{}, err
	}
	if proposed != nil {
		out.Outcome, out.View = outcomeProposed, proposed.View
	}
	return out, nil
}

type proposedEnvelope struct {
	Outcome string         `json:"outcome"`
	Resume  map[string]any `json:"resume"`
	View    map[string]any `json:"view"`
}

func proposedData(body []byte) (*proposedEnvelope, error) {
	var envelope struct {
		Data proposedEnvelope `json:"data"`
	}
	if err := decodeNumbers(body, &envelope); err != nil {
		return nil, closedToolError("agent_access_unavailable")
	}
	if envelope.Data.Outcome != outcomeProposed {
		return nil, nil
	}
	if envelope.Data.Resume == nil || envelope.Data.View == nil {
		return nil, closedToolError("agent_access_unavailable")
	}
	return &envelope.Data, nil
}

func reviewedResume(body []byte) (reviewedResumeOutput, error) {
	state, err := responseData(body)
	if err != nil {
		return reviewedResumeOutput{}, closedToolError("agent_access_unavailable")
	}
	var envelope struct {
		Review *reviewOutput  `json:"review"`
		View   map[string]any `json:"view"`
	}
	if err = decodeNumbers(body, &envelope); err != nil || envelope.Review == nil {
		return reviewedResumeOutput{}, closedToolError("agent_access_unavailable")
	}
	return reviewedResumeOutput{State: state, Review: *envelope.Review, View: envelope.View}, nil
}

func decodeNumbers(body []byte, into any) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	return decoder.Decode(into)
}
