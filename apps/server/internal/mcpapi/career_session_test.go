package mcpapi

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/assistantguide"
)

func TestCareerGuideCalls_WriteNoRow(t *testing.T) {
	w := newProjectToolWorld(t, projectToolAllScopes)
	resumeID := createSkillResume(t, w, w.h.user.ID, "Go")
	createSkillProject(t, w, w.h.user.ID)
	before := tableRowCounts(t, w)

	for _, name := range []string{assistantguide.PlanCareerPath, assistantguide.PracticeInterview} {
		for _, language := range assistantguide.Languages() {
			if _, err := w.session.GetPrompt(context.Background(), &mcp.GetPromptParams{
				Name: name, Arguments: map[string]string{"language": language},
			}); err != nil {
				t.Fatalf("GetPrompt %s %s: %v", name, language, err)
			}
			callGuide(t, w.session, map[string]any{"guide": name, "language": language})
		}
	}
	for name, arguments := range map[string]map[string]any{
		"list_resumes":              {},
		"get_resume_for_comparison": {"resume_id": resumeID.String()},
		"get_skill_evidence":        {"resume_id": resumeID.String()},
		"get_project":               {"project_id": w.atlas.ID.String()},
	} {
		requireProjectToolSuccess(t, w.session, name, arguments)
	}

	if after := tableRowCounts(t, w); after != before {
		t.Fatalf("rows changed:\nbefore %s\nafter  %s", before, after)
	}
}

func tableRowCounts(t *testing.T, w *projectToolWorld) string {
	t.Helper()
	ctx := context.Background()
	rows, err := w.h.pool.Query(ctx, `SELECT tablename::text FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename`)
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	var tables []string
	for rows.Next() {
		var table string
		if scanErr := rows.Scan(&table); scanErr != nil {
			t.Fatalf("scan table: %v", scanErr)
		}
		tables = append(tables, table)
	}
	if rowsErr := rows.Err(); rowsErr != nil || len(tables) == 0 {
		t.Fatalf("list tables = %v, error = %v", tables, rowsErr)
	}
	var out strings.Builder
	for _, table := range tables {
		var count int
		if countErr := w.h.pool.QueryRow(ctx, fmt.Sprintf("SELECT count(*) FROM %q", table)).Scan(&count); countErr != nil {
			t.Fatalf("count %s: %v", table, countErr)
		}
		fmt.Fprintf(&out, "%s=%d ", table, count)
	}
	return out.String()
}
