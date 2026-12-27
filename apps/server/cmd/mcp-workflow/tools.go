package main

import (
	"context"
	"errors"
	"sort"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var errToolRegistry = errors.New("tool_registry_invalid")

var requiredTools = [...]string{
	"create_project", "create_resume", "create_track_entry", "delete_entry", "delete_photo", "delete_project",
	"delete_resume", "delete_track_entry", "get_guide", "get_photo", "get_project", "get_resume",
	"get_resume_for_comparison", "get_skill_evidence", "get_track_entry", "link_project", "list_projects",
	"list_resumes", "list_track_entries", "refresh_project_entry", "update_customization",
	"update_personal_details", "update_photo_crop", "update_project", "update_resume_metadata",
	"update_section", "update_structure", "update_track_entry",
	"upload_photo", "upsert_entry",
}

const (
	reviewTool       = "list_proposals"
	maxToolListPages = 32
)

func discoverTools(ctx context.Context, client sdkToolClient) ([]string, error) {
	seenTools := make(map[string]struct{}, len(requiredTools))
	seenCursors := make(map[string]struct{}, maxToolListPages)
	var cursor string
	for page := 0; ; page++ {
		if page == maxToolListPages {
			return nil, errToolRegistry
		}
		if _, ok := seenCursors[cursor]; ok {
			return nil, errToolRegistry
		}
		seenCursors[cursor] = struct{}{}

		result, err := client.ListTools(ctx, &mcp.ListToolsParams{Cursor: cursor})
		if err != nil {
			return nil, err
		}
		if result == nil {
			return nil, errToolRegistry
		}
		for _, tool := range result.Tools {
			if tool == nil || tool.Name == "" {
				return nil, errToolRegistry
			}
			if len(seenTools) == len(requiredTools)+1 {
				return nil, errToolRegistry
			}
			if _, ok := seenTools[tool.Name]; ok {
				return nil, errToolRegistry
			}
			seenTools[tool.Name] = struct{}{}
		}
		if result.NextCursor == "" {
			break
		}
		cursor = result.NextCursor
	}
	names := make([]string, 0, len(seenTools))
	if _, ok := seenTools[reviewTool]; ok {
		names = append(names, reviewTool)
	}
	if len(seenTools) != len(requiredTools)+len(names) {
		return nil, errToolRegistry
	}
	for _, expected := range requiredTools {
		if _, ok := seenTools[expected]; !ok {
			return nil, errToolRegistry
		}
		names = append(names, expected)
	}
	sort.Strings(names)
	return names, nil
}
