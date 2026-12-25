package mcpapi

import "github.com/modelcontextprotocol/go-sdk/mcp"

type toolEffect int

const (
	effectRead toolEffect = iota
	effectCreate
	effectLink
	effectPrivateWrite
	effectWrite
)

type toolPresentation struct {
	title  string
	effect toolEffect
}

func toolPresentationFor(name string) (toolPresentation, bool) {
	presentation, ok := map[string]toolPresentation{
		"list_resumes":              {"List resumes", effectRead},
		"get_resume":                {"Get a resume", effectRead},
		"get_photo":                 {"Get a photo", effectRead},
		"list_projects":             {"List projects", effectRead},
		"get_project":               {"Get a project", effectRead},
		"get_guide":                 {"Get an aboutme guide", effectRead},
		"get_resume_for_comparison": {"Get a resume for comparison", effectRead},
		"get_skill_evidence":        {"Get skill evidence", effectRead},
		"list_track_entries":        {"List track entries", effectRead},
		"get_track_entry":           {"Get a track entry", effectRead},
		"list_proposals":            {"List proposals", effectRead},
		"create_resume":             {"Create a resume", effectCreate},
		"create_project":            {"Create a project", effectCreate},
		"create_track_entry":        {"Create a track entry", effectCreate},
		"link_project":              {"Link a project", effectLink},
		"update_track_entry":        {"Update a track entry", effectPrivateWrite},
		"delete_track_entry":        {"Delete a track entry", effectPrivateWrite},
		"delete_resume":             {"Delete a resume", effectWrite},
		"update_resume_metadata":    {"Update resume metadata", effectWrite},
		"upsert_entry":              {"Add or replace an entry", effectWrite},
		"delete_entry":              {"Delete an entry", effectWrite},
		"update_section":            {"Update a section", effectWrite},
		"update_structure":          {"Update the section structure", effectWrite},
		"update_personal_details":   {"Update personal details", effectWrite},
		"update_customization":      {"Update customization", effectWrite},
		"upload_photo":              {"Upload a photo", effectWrite},
		"update_photo_crop":         {"Update the photo crop", effectWrite},
		"delete_photo":              {"Delete a photo", effectWrite},
		"update_project":            {"Update a project", effectWrite},
		"delete_project":            {"Delete a project", effectWrite},
		"refresh_project_entry":     {"Refresh a project entry", effectWrite},
	}[name]
	return presentation, ok
}

func IsReadOnlyTool(name string) bool {
	presentation, ok := toolPresentationFor(name)
	return ok && presentation.effect == effectRead
}

func presented(tool *mcp.Tool) *mcp.Tool {
	presentation, ok := toolPresentationFor(tool.Name)
	if !ok {
		panic("mcp tools: no title and annotations for " + tool.Name)
	}
	destructive := presentation.effect == effectWrite || presentation.effect == effectPrivateWrite
	openWorld := presentation.effect == effectWrite || presentation.effect == effectLink
	tool.Title = presentation.title
	tool.Annotations = &mcp.ToolAnnotations{
		ReadOnlyHint:    presentation.effect == effectRead,
		DestructiveHint: &destructive,
		OpenWorldHint:   &openWorld,
		IdempotentHint:  presentation.effect != effectCreate,
	}
	return tool
}
