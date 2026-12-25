package mcpapi

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
)

type entryInput struct {
	IdempotencyKey string         `json:"idempotency_key" jsonschema:"caller-generated UUID reused only for an exact retry"`
	ResumeID       string         `json:"resume_id" jsonschema:"resume UUID"`
	Revision       string         `json:"revision" jsonschema:"current decimal revision"`
	SectionKey     string         `json:"section_key" jsonschema:"section key"`
	Entry          map[string]any `json:"entry" jsonschema:"complete entry object"`
}

type deleteEntryInput struct {
	IdempotencyKey string `json:"idempotency_key" jsonschema:"caller-generated UUID reused only for an exact retry"`
	ResumeID       string `json:"resume_id" jsonschema:"resume UUID"`
	Revision       string `json:"revision" jsonschema:"current decimal revision"`
	SectionKey     string `json:"section_key" jsonschema:"section key"`
	EntryID        string `json:"entry_id" jsonschema:"entry UUID"`
}

type updateSectionInput struct {
	IdempotencyKey string `json:"idempotency_key" jsonschema:"caller-generated UUID reused only for an exact retry"`
	ResumeID       string `json:"resume_id" jsonschema:"resume UUID"`
	Revision       string `json:"revision" jsonschema:"current decimal revision"`
	SectionKey     string `json:"section_key" jsonschema:"section key"`
	DisplayName    any    `json:"display_name,omitempty" jsonschema:"section display name"`
	IconKey        any    `json:"icon_key,omitempty" jsonschema:"section icon key, or null to remove the icon. The renderer draws these keys: award, badge-check, book-open, bookmark, briefcase, building-2, camera, chart-line, code, compass, cpu, database, dumbbell, file-text, flag, flask-conical, folder, globe, graduation-cap, heart, heart-handshake, landmark, languages, leaf, library, lightbulb, link, mail, map-pin, medal, megaphone, mic, microscope, music, newspaper, palette, pen-tool, phone, plane, presentation, puzzle, rocket, scale, school, scroll-text, sparkles, star, stethoscope, target, terminal, trending-up, trophy, user, users, wrench. Any other valid key renders the section type's icon instead"`
	EntryOrder     any    `json:"entry_order,omitempty" jsonschema:"complete entry UUID permutation"`
}

type updateStructureInput struct {
	IdempotencyKey string           `json:"idempotency_key" jsonschema:"caller-generated UUID reused only for an exact retry"`
	ResumeID       string           `json:"resume_id" jsonschema:"resume UUID"`
	Revision       string           `json:"revision" jsonschema:"current decimal revision"`
	Commands       []map[string]any `json:"commands" jsonschema:"ordered structure commands"`
}

type updatePersonalDetailsInput struct {
	IdempotencyKey  string         `json:"idempotency_key" jsonschema:"caller-generated UUID reused only for an exact retry"`
	ResumeID        string         `json:"resume_id" jsonschema:"resume UUID"`
	Revision        string         `json:"revision" jsonschema:"current decimal revision"`
	PersonalDetails map[string]any `json:"personal_details" jsonschema:"complete personal details replacement"`
}

type updateCustomizationInput struct {
	IdempotencyKey string           `json:"idempotency_key" jsonschema:"caller-generated UUID reused only for an exact retry"`
	ResumeID       string           `json:"resume_id" jsonschema:"resume UUID"`
	Revision       string           `json:"revision" jsonschema:"current decimal revision"`
	Deltas         []map[string]any `json:"deltas" jsonschema:"ordered customization deltas"`
}

func marshalPayload(value any) ([]byte, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return nil, closedToolError("validation_failed")
	}
	return payload, nil
}

func registerContentTools(server *mcp.Server, runtime *toolRuntime) {
	upsertEntry := func(ctx context.Context, input entryInput, source *resumeclaim.Source) (resumeapi.AgentResponse, error) {
		payload, err := marshalPayload(map[string]any{"entry": input.Entry})
		if err != nil {
			return resumeapi.AgentResponse{}, err
		}
		return runtime.execute(ctx, oauthsrv.ScopeResumesWrite, resumeapi.AgentCall{
			Operation: resumeapi.AgentUpsertEntry, IdempotencyKey: input.IdempotencyKey,
			ResumeID: input.ResumeID, Revision: input.Revision,
			SectionKey: input.SectionKey, Payload: payload, Source: source,
		})
	}
	addSourcedWrite(server, runtime, &mcp.Tool{Name: "upsert_entry", Description: "Insert or replace one entry using revision compare-and-swap."},
		sourcedEntrySchema(),
		func(ctx context.Context, _ *mcp.CallToolRequest, input entryInput) (resumeapi.AgentResponse, error) {
			return upsertEntry(ctx, input, nil)
		},
		func(ctx context.Context, _ *mcp.CallToolRequest, input sourcedEntryInput) (resumeapi.AgentResponse, error) {
			source, err := parseSource(input.Source)
			if err != nil {
				return resumeapi.AgentResponse{}, err
			}
			return upsertEntry(ctx, input.entryInput, source)
		})

	addResumeWrite(server, runtime, &mcp.Tool{Name: "delete_entry", Description: "Delete one entry using revision compare-and-swap."},
		func(ctx context.Context, _ *mcp.CallToolRequest, input deleteEntryInput) (resumeapi.AgentResponse, error) {
			return runtime.execute(ctx, oauthsrv.ScopeResumesWrite, resumeapi.AgentCall{
				Operation: resumeapi.AgentDeleteEntry, IdempotencyKey: input.IdempotencyKey,
				ResumeID: input.ResumeID, Revision: input.Revision,
				SectionKey: input.SectionKey, EntryID: input.EntryID,
			})
		})

	addResumeWrite(server, runtime, &mcp.Tool{Name: "update_section", Description: "Update section metadata or entry order using revision compare-and-swap."},
		func(ctx context.Context, request *mcp.CallToolRequest, input updateSectionInput) (resumeapi.AgentResponse, error) {
			var arguments map[string]json.RawMessage
			if err := json.Unmarshal(request.Params.Arguments, &arguments); err != nil {
				return resumeapi.AgentResponse{}, closedToolError("validation_failed")
			}
			fields := make(map[string]json.RawMessage, 3)
			if raw, ok := arguments["display_name"]; ok {
				fields["displayName"] = raw
			}
			if raw, ok := arguments["icon_key"]; ok {
				fields["iconKey"] = raw
			}
			if raw, ok := arguments["entry_order"]; ok {
				fields["entryOrder"] = raw
			}
			payload, err := marshalPayload(fields)
			if err != nil {
				return resumeapi.AgentResponse{}, err
			}
			return runtime.execute(ctx, oauthsrv.ScopeResumesWrite, resumeapi.AgentCall{
				Operation: resumeapi.AgentUpdateSection, IdempotencyKey: input.IdempotencyKey,
				ResumeID: input.ResumeID, Revision: input.Revision,
				SectionKey: input.SectionKey, Payload: payload,
			})
		})

	addResumeWrite(server, runtime, &mcp.Tool{Name: "update_structure", Description: "Apply ordered section structure commands using revision compare-and-swap."},
		func(ctx context.Context, _ *mcp.CallToolRequest, input updateStructureInput) (resumeapi.AgentResponse, error) {
			payload, err := marshalPayload(map[string]any{"commands": input.Commands})
			if err != nil {
				return resumeapi.AgentResponse{}, err
			}
			return runtime.execute(ctx, oauthsrv.ScopeResumesWrite, resumeapi.AgentCall{
				Operation: resumeapi.AgentUpdateStructure, IdempotencyKey: input.IdempotencyKey, ResumeID: input.ResumeID,
				Revision: input.Revision, Payload: payload,
			})
		})

	updatePersonal := func(ctx context.Context, input updatePersonalDetailsInput, source *resumeclaim.Source) (resumeapi.AgentResponse, error) {
		payload, err := marshalPayload(input.PersonalDetails)
		if err != nil {
			return resumeapi.AgentResponse{}, err
		}
		return runtime.execute(ctx, oauthsrv.ScopeResumesWrite, resumeapi.AgentCall{
			Operation: resumeapi.AgentUpdatePersonalDetails, IdempotencyKey: input.IdempotencyKey, ResumeID: input.ResumeID,
			Revision: input.Revision, Payload: payload, Source: source,
		})
	}
	addSourcedWrite(server, runtime,
		&mcp.Tool{Name: "update_personal_details", Description: "Replace personal details while preserving server-owned photo data."},
		sourcedPersonalDetailsSchema(),
		func(ctx context.Context, _ *mcp.CallToolRequest, input updatePersonalDetailsInput) (resumeapi.AgentResponse, error) {
			return updatePersonal(ctx, input, nil)
		},
		func(ctx context.Context, _ *mcp.CallToolRequest, input sourcedPersonalDetailsInput) (resumeapi.AgentResponse, error) {
			source, err := parseSource(input.Source)
			if err != nil {
				return resumeapi.AgentResponse{}, err
			}
			return updatePersonal(ctx, input.updatePersonalDetailsInput, source)
		})

	addResumeWrite(server, runtime, &mcp.Tool{Name: "update_customization", Description: "Apply bounded customization deltas using revision compare-and-swap."},
		func(ctx context.Context, _ *mcp.CallToolRequest, input updateCustomizationInput) (resumeapi.AgentResponse, error) {
			payload, err := marshalPayload(map[string]any{"deltas": input.Deltas})
			if err != nil {
				return resumeapi.AgentResponse{}, err
			}
			return runtime.execute(ctx, oauthsrv.ScopeResumesWrite, resumeapi.AgentCall{
				Operation: resumeapi.AgentUpdateCustomization, IdempotencyKey: input.IdempotencyKey, ResumeID: input.ResumeID,
				Revision: input.Revision, Payload: payload,
			})
		})
}
