package mcpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/trackapi"
)

type TrackExecutor interface {
	ExecuteAgent(context.Context, resumeapi.AgentPrincipal, trackapi.AgentCall) resumeapi.AgentResponse
}

type listTrackEntriesInput struct {
	Kind       *string `json:"kind,omitempty" jsonschema:"learning, work, project, achievement or note"`
	Technology *string `json:"technology,omitempty" jsonschema:"technology name, ignoring case"`
	ProjectID  *string `json:"project_id,omitempty" jsonschema:"library project UUID"`
	From       *string `json:"from,omitempty" jsonschema:"earliest entry date, YYYY-MM-DD"`
	To         *string `json:"to,omitempty" jsonschema:"latest entry date, YYYY-MM-DD"`
	Query      *string `json:"query,omitempty" jsonschema:"text contained in the title or body"`
	Cursor     *string `json:"cursor,omitempty" jsonschema:"next_cursor of the previous page with the same filters"`
	Limit      *int    `json:"limit,omitempty" jsonschema:"page size, 1 to 100; default 50"`
}

type trackEntryIDInput struct {
	EntryID string `json:"entry_id" jsonschema:"track entry UUID"`
}

type createTrackEntryInput struct {
	IdempotencyKey string         `json:"idempotency_key" jsonschema:"caller-generated UUID reused only for an exact retry"`
	Entry          map[string]any `json:"entry" jsonschema:"complete entry with the REST field names: date, kind, title, body, technologies, links and projectId"`
}

type updateTrackEntryInput struct {
	IdempotencyKey string         `json:"idempotency_key" jsonschema:"caller-generated UUID reused only for an exact retry"`
	EntryID        string         `json:"entry_id" jsonschema:"track entry UUID"`
	Revision       string         `json:"revision" jsonschema:"current decimal entry revision"`
	Entry          map[string]any `json:"entry" jsonschema:"complete replacement entry; an omitted field is cleared"`
}

type deleteTrackEntryInput struct {
	IdempotencyKey string `json:"idempotency_key" jsonschema:"caller-generated UUID reused only for an exact retry"`
	EntryID        string `json:"entry_id" jsonschema:"track entry UUID"`
	Revision       string `json:"revision" jsonschema:"current decimal entry revision"`
}

type listTrackEntriesOutput struct {
	Entries      []map[string]any `json:"entries"`
	NextCursor   *string          `json:"next_cursor"`
	Total        int              `json:"total"`
	Technologies []string         `json:"technologies"`
}

type trackEntryOutput struct {
	Entry map[string]any `json:"entry"`
}

type trackMutationOutput struct {
	Revision string         `json:"revision"`
	Entry    map[string]any `json:"entry"`
}

type deleteTrackEntryOutput struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

func (r *toolRuntime) executeTrack(ctx context.Context, scope oauthsrv.Scope, call trackapi.AgentCall) (resumeapi.AgentResponse, error) {
	authority, err := r.require(ctx, scope)
	if err != nil {
		return resumeapi.AgentResponse{}, err
	}
	response := r.tracks.ExecuteAgent(ctx, authority.agent, call)
	if response.Status < http.StatusOK || response.Status >= http.StatusMultipleChoices {
		return resumeapi.AgentResponse{}, mapAgentResponseError(response)
	}
	return response, nil
}

func (i listTrackEntriesInput) query() url.Values {
	values := url.Values{}
	for name, value := range map[string]*string{
		"kind": i.Kind, "technology": i.Technology, "projectId": i.ProjectID,
		"from": i.From, "to": i.To, "q": i.Query, "cursor": i.Cursor,
	} {
		if value != nil {
			values.Set(name, *value)
		}
	}
	if i.Limit != nil {
		values.Set("limit", strconv.Itoa(*i.Limit))
	}
	return values
}

func (r *toolRuntime) writeTrack(ctx context.Context, call trackapi.AgentCall) (trackMutationOutput, error) {
	response, err := r.executeTrack(ctx, oauthsrv.ScopeTracksWrite, call)
	if err != nil {
		return trackMutationOutput{}, err
	}
	entry, err := projectData(response.Body)
	if err != nil {
		return trackMutationOutput{}, err
	}
	revision, err := projectRevision(entry)
	return trackMutationOutput{Revision: revision, Entry: entry}, err
}

func trackPayload(entry map[string]any) ([]byte, error) {
	if entry == nil {
		return nil, closedToolError("validation_failed")
	}
	return marshalPayload(entry)
}

func registerTrackTools(server *mcp.Server, runtime *toolRuntime) {
	mcp.AddTool(server, presented(&mcp.Tool{Name: "list_track_entries", Description: "List the authorized user's private track entries, newest first."}),
		func(ctx context.Context, _ *mcp.CallToolRequest, input listTrackEntriesInput) (*mcp.CallToolResult, listTrackEntriesOutput, error) {
			response, err := runtime.executeTrack(ctx, oauthsrv.ScopeTracksRead, trackapi.AgentCall{Operation: trackapi.AgentListEntries, Query: input.query()})
			if err != nil {
				return nil, listTrackEntriesOutput{}, err
			}
			var envelope struct {
				Data struct {
					Entries      []map[string]any `json:"entries"`
					NextCursor   *string          `json:"nextCursor"`
					Total        int              `json:"total"`
					Technologies []string         `json:"technologies"`
				} `json:"data"`
			}
			if err := json.Unmarshal(response.Body, &envelope); err != nil || envelope.Data.Entries == nil || envelope.Data.Technologies == nil {
				return nil, listTrackEntriesOutput{}, closedToolError("agent_access_unavailable")
			}
			data := envelope.Data
			return nil, listTrackEntriesOutput{Entries: data.Entries, NextCursor: data.NextCursor, Total: data.Total, Technologies: data.Technologies}, nil
		})

	mcp.AddTool(server, presented(&mcp.Tool{Name: "get_track_entry", Description: "Read one private track entry."}),
		func(ctx context.Context, _ *mcp.CallToolRequest, input trackEntryIDInput) (*mcp.CallToolResult, trackEntryOutput, error) {
			response, err := runtime.executeTrack(ctx, oauthsrv.ScopeTracksRead, trackapi.AgentCall{Operation: trackapi.AgentGetEntry, EntryID: input.EntryID})
			if err != nil {
				return nil, trackEntryOutput{}, err
			}
			entry, err := projectData(response.Body)
			if err != nil {
				return nil, trackEntryOutput{}, err
			}
			return nil, trackEntryOutput{Entry: entry}, nil
		})

	mcp.AddTool(server, presented(&mcp.Tool{Name: "create_track_entry", Description: "Save a new private track entry. It is saved at once and marked as written by an assistant."}),
		func(ctx context.Context, _ *mcp.CallToolRequest, input createTrackEntryInput) (*mcp.CallToolResult, trackMutationOutput, error) {
			payload, err := trackPayload(input.Entry)
			if err != nil {
				return nil, trackMutationOutput{}, err
			}
			output, err := runtime.writeTrack(ctx, trackapi.AgentCall{Operation: trackapi.AgentCreateEntry, IdempotencyKey: input.IdempotencyKey, Payload: payload})
			return nil, output, err
		})

	mcp.AddTool(server, presented(&mcp.Tool{Name: "update_track_entry", Description: "Replace a private track entry using revision compare-and-swap."}),
		func(ctx context.Context, _ *mcp.CallToolRequest, input updateTrackEntryInput) (*mcp.CallToolResult, trackMutationOutput, error) {
			payload, err := trackPayload(input.Entry)
			if err != nil {
				return nil, trackMutationOutput{}, err
			}
			output, err := runtime.writeTrack(ctx, trackapi.AgentCall{
				Operation: trackapi.AgentUpdateEntry, IdempotencyKey: input.IdempotencyKey,
				EntryID: input.EntryID, Revision: input.Revision, Payload: payload,
			})
			return nil, output, err
		})

	mcp.AddTool(server, presented(&mcp.Tool{Name: "delete_track_entry", Description: "Delete a private track entry using its current revision. It cannot be restored."}),
		func(ctx context.Context, _ *mcp.CallToolRequest, input deleteTrackEntryInput) (*mcp.CallToolResult, deleteTrackEntryOutput, error) {
			_, err := runtime.executeTrack(ctx, oauthsrv.ScopeTracksWrite, trackapi.AgentCall{
				Operation: trackapi.AgentDeleteEntry, IdempotencyKey: input.IdempotencyKey,
				EntryID: input.EntryID, Revision: input.Revision,
			})
			if err != nil {
				return nil, deleteTrackEntryOutput{}, err
			}
			return nil, deleteTrackEntryOutput{ID: input.EntryID, Deleted: true}, nil
		})
}
