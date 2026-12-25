package mcpapi

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/resumeclaim"
)

type sourceInput struct {
	Kind string  `json:"kind"`
	Note *string `json:"note,omitempty"`
}

type sourcedEntryInput struct {
	entryInput
	Source *sourceInput `json:"source,omitempty"`
}

type sourcedPersonalDetailsInput struct {
	updatePersonalDetailsInput
	Source *sourceInput `json:"source,omitempty"`
}

type sourcedProjectInput struct {
	updateProjectInput
	Source *sourceInput `json:"source,omitempty"`
}

func parseSource(input *sourceInput) (*resumeclaim.Source, error) {
	if input == nil {
		return nil, nil
	}
	source, err := resumeclaim.ParseSource(input.Kind, input.Note)
	if err != nil {
		return nil, closedToolError("validation_failed")
	}
	return source, nil
}

func stringProperty(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func objectProperty(description string) map[string]any {
	return map[string]any{"type": "object", "additionalProperties": true, "description": description}
}

func sourcedSchema(properties map[string]any, required ...string) map[string]any {
	properties["source"] = map[string]any{
		"type":        "object",
		"description": "where the owner gave what this call adds: an achievement, a number or a fact. Never a job post. Leave it out when the owner gave none",
		"properties": map[string]any{
			"kind": map[string]any{"type": "string", "enum": resumeclaim.Kinds(), "description": "kind of source"},
			"note": stringProperty("short name of the document, resume or library project, at most 12 words; leave it out for owner_statement"),
		},
		"required":             []string{"kind"},
		"additionalProperties": false,
	}
	return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
}

func resumeWriteProperties(properties map[string]any) map[string]any {
	properties["idempotency_key"] = stringProperty("caller-generated UUID reused only for an exact retry")
	properties["resume_id"] = stringProperty("resume UUID")
	properties["revision"] = stringProperty("current decimal revision")
	return properties
}

func sourcedEntrySchema() map[string]any {
	return sourcedSchema(resumeWriteProperties(map[string]any{
		"section_key": stringProperty("section key"),
		"entry":       objectProperty("complete entry object"),
	}), "idempotency_key", "resume_id", "revision", "section_key", "entry")
}

func sourcedPersonalDetailsSchema() map[string]any {
	return sourcedSchema(resumeWriteProperties(map[string]any{
		"personal_details": objectProperty("complete personal details replacement"),
	}), "idempotency_key", "resume_id", "revision", "personal_details")
}

func sourcedProjectSchema() map[string]any {
	return sourcedSchema(map[string]any{
		"idempotency_key": stringProperty("caller-generated UUID reused only for an exact retry"),
		"project_id":      stringProperty("project UUID"),
		"revision":        stringProperty("current decimal project revision"),
		"slug":            stringProperty("project slug; a new value renames the project"),
		"document":        objectProperty("complete replacement project document; an omitted field is cleared"),
	}, "idempotency_key", "project_id", "revision", "slug", "document")
}

func addSourcedWrite[Plain, Sourced any](server *mcp.Server, runtime *toolRuntime, tool *mcp.Tool, schema map[string]any,
	plain toolCall[Plain], sourced toolCall[Sourced],
) {
	if !runtime.changeReview {
		addResumeWrite(server, runtime, tool, plain)
		return
	}
	tool.InputSchema = schema
	addResumeWrite(server, runtime, tool, sourced)
}
