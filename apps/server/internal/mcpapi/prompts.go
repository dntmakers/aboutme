package mcpapi

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/assistantguide"
)

const (
	methodGetPrompt        = "prompts/get"
	promptLanguageArgument = "language"
)

func registerPrompts(server *mcp.Server, changeReview bool) {
	for _, guide := range assistantguide.All() {
		server.AddPrompt(&mcp.Prompt{
			Name:        guide.Name,
			Title:       guide.Title,
			Description: guide.Description,
			Arguments: []*mcp.PromptArgument{{
				Name:        promptLanguageArgument,
				Description: "vi hoặc en, để trống là tiếng Việt / vi or en, empty for Vietnamese",
			}},
		}, func(_ context.Context, request *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			text, err := assistantguide.Text(guide.Name, guideLanguage(request.Params.Arguments[promptLanguageArgument]), changeReview)
			if err != nil {
				return nil, invalidPrompt("validation_failed")
			}
			return &mcp.GetPromptResult{
				Description: guide.Description,
				Messages:    []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: text}}},
			}, nil
		})
	}
}

func guideLanguage(language string) string {
	if language == "" {
		return assistantguide.DefaultLanguage
	}
	return language
}

func invalidPrompt(message string) error {
	return &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: message}
}

func closePromptErrors(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		if method != methodGetPrompt {
			return next(ctx, method, request)
		}
		params, ok := request.GetParams().(*mcp.GetPromptParams)
		if !ok {
			return nil, invalidPrompt("validation_failed")
		}
		if _, known := assistantguide.Lookup(params.Name); !known {
			return nil, invalidPrompt("unknown prompt")
		}
		for name, value := range params.Arguments {
			if name != promptLanguageArgument || !slices.Contains(assistantguide.Languages(), guideLanguage(value)) {
				return nil, invalidPrompt("validation_failed")
			}
		}
		return next(ctx, method, request)
	}
}

// The MCP Go SDK echoes the raw params in its error when they do not decode, so a wrongly typed value is replaced before it reads them.
func canonicalPromptRequest(body []byte) []byte {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil || envelope == nil {
		return body
	}
	var params map[string]json.RawMessage
	if err := json.Unmarshal(envelope["params"], &params); err != nil {
		params = nil
	}
	var name string
	if err := json.Unmarshal(params["name"], &name); err != nil {
		name = ""
	}
	canonical := map[string]any{"name": name}
	if meta, ok := params["_meta"]; ok {
		canonical["_meta"] = meta
	}
	if raw, ok := params["arguments"]; ok {
		var arguments map[string]string
		if err := json.Unmarshal(raw, &arguments); err != nil {
			arguments = map[string]string{"": ""}
		}
		canonical["arguments"] = arguments
	}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return body
	}
	envelope["params"] = encoded
	rewritten, err := json.Marshal(envelope)
	if err != nil {
		return body
	}
	return rewritten
}
