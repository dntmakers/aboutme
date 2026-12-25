package mcpapi

import (
	"encoding/base64"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type reviewWorld struct {
	*projectToolWorld
}

func newReviewWorld(t *testing.T) *reviewWorld {
	t.Helper()
	w := &reviewWorld{newToolWorld(t, staticAllScopes, true)}
	photo := base64.StdEncoding.EncodeToString(testPhotoPNG(t))
	requireProjectToolSuccess(t, w.session, "upload_photo", w.write(map[string]any{"data_base64": photo}))
	w.exec(t, `UPDATE resumes SET slug = $2, live = true, review_enabled = true, seo_geo_enabled = true, revision = revision + 1 WHERE id = $1`,
		w.resume.ID, "review-"+uuid.NewString()[:8])
	w.exec(t, `INSERT INTO resume_showcase (resume_id, requested_at, role, card_version)
		VALUES ($1, now(), 'backend', '0123456789abcdef')`, w.resume.ID)
	w.exec(t, `INSERT INTO resume_preview_cards (resume_id, version, png, rendered_at) VALUES ($1, '0123456789abcdef', '\x01', now())`, w.resume.ID)
	w.exec(t, `INSERT INTO project_evidence (project_id, position, kind, repository_id, item_id, url, repository_name, title, item_date, checked_at, checked_binding, rule_met)
		VALUES ($1, 0, 'repository', 7, 7, 'https://github.com/ada/atlas', 'ada/atlas', 'atlas', now(), now(), 1, true)`, w.atlas.ID)
	w.resume = w.storedResume(t)
	return w
}

func (w *reviewWorld) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := w.h.pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func (w *reviewWorld) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var count int
	if err := w.h.pool.QueryRow(t.Context(), query, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func (w *reviewWorld) write(fields map[string]any) map[string]any {
	out := map[string]any{
		"idempotency_key": uuid.NewString(), "resume_id": w.resume.ID.String(), "revision": strconv.FormatInt(w.resume.Revision, 10),
	}
	maps.Copy(out, fields)
	return out
}

func (w *reviewWorld) publicState(t *testing.T) string {
	t.Helper()
	var state string
	err := w.h.pool.QueryRow(t.Context(), `SELECT string_agg(row_text, '|' ORDER BY row_text) FROM (
		SELECT 'resume ' || r::text AS row_text FROM resumes r WHERE r.id = $1
		UNION ALL SELECT 'project ' || p::text FROM projects p WHERE p.id = ANY($2)
		UNION ALL SELECT 'showcase ' || s::text FROM resume_showcase s WHERE s.resume_id = $1
		UNION ALL SELECT 'card ' || c::text FROM resume_preview_cards c WHERE c.resume_id = $1
		UNION ALL SELECT 'evidence ' || e::text FROM project_evidence e WHERE e.project_id = ANY($2)
		UNION ALL SELECT 'discovery ' || g::text FROM public_state g
		UNION ALL SELECT 'media ' || m::text FROM media_deletion_jobs m WHERE m.resume_id = $1
		UNION ALL SELECT 'hold ' || h::text FROM project_slug_holds h WHERE h.user_id = $3
		UNION ALL SELECT 'tombstone ' || b::text FROM slug_tombstones b WHERE b.released_by_user_id = $3
		UNION ALL SELECT 'checkpoint ' || k.id::text FROM resume_checkpoints k WHERE k.resume_id = $1
	) rows`, w.resume.ID, []uuid.UUID{w.atlas.ID, w.beacon.ID, w.carto.ID}, w.h.user.ID).Scan(&state)
	if err != nil {
		t.Fatal(err)
	}
	return state + "\n" + w.representations(t)
}

func (w *reviewWorld) trackEntry(t *testing.T) string {
	t.Helper()
	var id string
	if err := w.h.pool.QueryRow(t.Context(), `INSERT INTO track_entries (user_id, entry_date, kind, title, project_id, created_by, updated_by, byte_size)
		VALUES ($1, '2026-01-02', 'work', 'Private note', $2, 'owner', 'owner', 100) RETURNING id::text`, w.h.user.ID, w.atlas.ID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

type toolStep struct {
	tool      string
	arguments map[string]any
}

func (w *reviewWorld) everyTool(t *testing.T) []toolStep {
	t.Helper()
	resumeID := map[string]any{"resume_id": w.resume.ID.String()}
	added := uuid.NewString()
	track := func(entry map[string]any) map[string]any {
		return map[string]any{"idempotency_key": uuid.NewString(), "entry_id": w.trackEntry(t), "revision": "1", "entry": entry}
	}
	deleted := track(nil)
	delete(deleted, "entry")
	atlas := func(fields map[string]any) map[string]any {
		out := map[string]any{
			"idempotency_key": uuid.NewString(), "project_id": w.atlas.ID.String(), "revision": strconv.FormatInt(w.atlas.Revision, 10),
		}
		maps.Copy(out, fields)
		return out
	}
	return []toolStep{
		{"list_resumes", map[string]any{}},
		{"get_resume", resumeID},
		{"get_photo", resumeID},
		{"list_projects", map[string]any{}},
		{"get_project", map[string]any{"project_id": w.atlas.ID.String()}},
		{"get_guide", map[string]any{"guide": "review_resume", "language": "en"}},
		{"get_resume_for_comparison", resumeID},
		{"get_skill_evidence", resumeID},
		{"list_track_entries", map[string]any{}},
		{"get_track_entry", map[string]any{"entry_id": w.trackEntry(t)}},
		{"create_track_entry", map[string]any{"idempotency_key": uuid.NewString(), "entry": toolEntry()}},
		{"update_track_entry", track(toolEntry())},
		{"delete_track_entry", deleted},
		{"create_resume", map[string]any{
			"idempotency_key": uuid.NewString(), "title": "Second", "document": projectToolDocumentMap(t, projectToolResumeDocument(t)),
		}},
		{"create_project", w.arguments("create_project")},
		{"update_resume_metadata", w.write(map[string]any{"title": "Proposed title"})},
		{"update_personal_details", w.write(map[string]any{"personal_details": map[string]any{"headline": "Proposed headline"}})},
		{"update_customization", w.write(map[string]any{"deltas": []any{map[string]any{"op": "set", "path": "colors.primary", "value": "#112233"}}})},
		{"update_section", w.write(map[string]any{"section_key": projectToolSectionKey, "display_name": "Proposed section"})},
		{"update_structure", w.write(map[string]any{"commands": []any{map[string]any{
			"op": "createSection", "key": "skills", "sectionType": "skill", "displayName": "Skills", "column": "main", "index": 1,
		}}})},
		{"upsert_entry", w.write(map[string]any{
			"section_key": projectToolSectionKey, "entry": map[string]any{"id": added, "title": "Proposed entry"},
		})},
		{"refresh_project_entry", w.write(map[string]any{"entry_id": w.linkedEntry})},
		{"link_project", w.write(map[string]any{"project_id": w.beacon.ID.String()})},
		{"delete_entry", w.write(map[string]any{"section_key": projectToolSectionKey, "entry_id": w.plainEntry})},
		{"update_photo_crop", w.write(map[string]any{"crop": map[string]any{"x": 0.1, "y": 0.2, "width": 0.7, "height": 0.6}})},
		{"delete_photo", w.write(nil)},
		{"upload_photo", w.write(map[string]any{"data_base64": base64.StdEncoding.EncodeToString(testPhotoPNG(t))})},
		{"delete_resume", w.write(nil)},
		{"update_project", atlas(map[string]any{"slug": w.atlas.Slug, "document": projectToolDocumentArgument("Changed")})},
		{"delete_project", atlas(nil)},
		{"list_proposals", map[string]any{}},
	}
}

func (w *reviewWorld) call(t *testing.T, step toolStep) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(requireProjectToolSuccess(t, w.session, step.tool, step.arguments), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (w *reviewWorld) requireProposed(t *testing.T, step toolStep) {
	t.Helper()
	got := w.call(t, step)
	held := got["outcome"] == "proposed"
	switch step.tool {
	case "update_project":
		stored, _ := got["project"].(map[string]any)
		held = held && got["view"] != nil && stored["revision"] == step.arguments["revision"] && reflect.DeepEqual(got["changed_resumes"], []any{})
	case "delete_project":
		held = held && got["deleted"] == false && reflect.DeepEqual(got["changed_resumes"], []any{})
	default:
		held = held && got["view"] != nil && got["revision"] == strconv.FormatInt(w.resume.Revision, 10)
	}
	if !held {
		t.Fatalf("%s did not propose: %v", step.tool, got)
	}
}

func TestReviewRelease_NoToolChangesAnythingPublic(t *testing.T) {
	w := newReviewWorld(t)
	listed, err := w.session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var registered, called []string
	for _, tool := range listed.Tools {
		registered = append(registered, tool.Name)
	}
	steps := w.everyTool(t)
	for _, step := range steps {
		called = append(called, step.tool)
	}
	slices.Sort(registered)
	slices.Sort(called)
	if !slices.Equal(registered, called) {
		t.Fatalf("called %v, want the whole registry %v", called, registered)
	}
	before := w.publicState(t)
	for _, step := range steps {
		switch toolsUnderReview()[step.tool] {
		case reviewRefuses:
			requireProjectToolError(t, w.session, step.tool, step.arguments, "owner_review_required")
		case reviewProposes:
			w.requireProposed(t, step)
		case reviewSaves:
			if got := w.call(t, step); got["outcome"] != "saved" {
				t.Fatalf("%s outcome = %v", step.tool, got["outcome"])
			}
		case reviewReads:
			w.call(t, step)
		case reviewPrivate:
			if got := w.call(t, step); got["outcome"] != nil {
				t.Fatalf("%s outcome = %v", step.tool, got["outcome"])
			}
		default:
			t.Fatalf("%s declares no behavior", step.tool)
		}
		if after := w.publicState(t); after != before {
			t.Fatalf("%s changed public state:\n%s\nwas\n%s", step.tool, after, before)
		}
	}
	if stored := w.storedResume(t); stored.Revision != w.resume.Revision || !stored.Live {
		t.Fatalf("resume is at revision %d, live %t", stored.Revision, stored.Live)
	}
	if rows := w.count(t, `SELECT count(*) FROM resume_proposals WHERE resume_id = $1 AND state = 'pending'`, w.resume.ID); rows != 1 {
		t.Fatalf("%d pending proposals, want 1", rows)
	}
	if rows := w.count(t, `SELECT count(*) FROM project_proposals WHERE project_id = $1 AND state = 'pending' AND kind = 'delete'`, w.atlas.ID); rows != 1 {
		t.Fatalf("%d pending library proposals, want 1", rows)
	}
	w.call(t, toolStep{"get_photo", map[string]any{"resume_id": w.resume.ID.String()}})
}

func TestReviewStolenToken_ReachesNoOtherProposalOrOwnerPower(t *testing.T) {
	w := newReviewWorld(t)
	const secret = "Only the first assistant wrote this"
	w.call(t, toolStep{"update_personal_details", w.write(map[string]any{"personal_details": map[string]any{"headline": secret}})})
	w.exec(t, `INSERT INTO resume_checkpoints (resume_id, started_at, cause, title, schema_version, personal_details, content, customization, byte_size)
		SELECT id, now(), 'edit', 'Checkpoint secret', schema_version, personal_details - 'photo', content, customization, 100 FROM resumes WHERE id = $1`, w.resume.ID)
	second := w.grantSession(t, projectToolAllScopes)
	resumeID := map[string]any{"resume_id": w.resume.ID.String()}
	for _, tool := range []string{"list_proposals", "list_resumes", "get_resume", "get_resume_for_comparison", "list_projects"} {
		arguments := map[string]any{}
		if strings.HasPrefix(tool, "get_") {
			arguments = resumeID
		}
		body := string(requireProjectToolSuccess(t, second, tool, arguments))
		if strings.Contains(body, secret) || strings.Contains(body, "Checkpoint secret") || strings.Contains(body, `"view"`) || strings.Contains(body, "reviewEnabled") {
			t.Errorf("%s shows another assistant's work: %s", tool, body)
		}
		if tool == "list_proposals" && body != `{"proposals":[]}` {
			t.Errorf("list_proposals = %s", body)
		}
		if tool == "list_resumes" && !strings.Contains(body, `"pending_changes":0`) {
			t.Errorf("list_resumes counts another assistant's changes: %s", body)
		}
	}
	before := w.publicState(t)
	for _, extra := range []string{"review_enabled", "reviewEnabled", "live", "slug"} {
		requireProjectToolError(t, second, "update_resume_metadata", w.write(map[string]any{"title": "x", extra: false}), "validation_failed")
	}
	if w.publicState(t) != before {
		t.Fatal("a refused write changed public state")
	}
	if rows := w.count(t, `SELECT count(*) FROM resume_proposals WHERE resume_id = $1`, w.resume.ID); rows != 1 {
		t.Fatalf("%d proposals, want only the first assistant's", rows)
	}
	narrow := w.grantSession(t, "projects:read projects:write")
	requireProjectToolError(t, narrow, "list_proposals", map[string]any{}, "scope_denied")
	foreign := w.write(map[string]any{"title": "x"})
	foreign["resume_id"] = w.otherResume.ID.String()
	requireProjectToolError(t, second, "update_resume_metadata", foreign, "not_found")
}

func (w *reviewWorld) editProject(id uuid.UUID, slug string, revision int64) []toolStep {
	base := func() map[string]any {
		return map[string]any{"idempotency_key": uuid.NewString(), "project_id": id.String(), "revision": strconv.FormatInt(revision, 10)}
	}
	update := base()
	update["slug"], update["document"] = slug, projectToolDocumentArgument("Changed")
	return []toolStep{{"update_project", update}, {"delete_project", base()}}
}

func TestReviewProject_LinkedLibraryProjectsWaitForTheOwner(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setUp func(*testing.T, *reviewWorld) uuid.UUID
		under bool
	}{
		{"linked entry", func(_ *testing.T, w *reviewWorld) uuid.UUID { return w.atlas.ID }, true},
		{"hidden entry", func(t *testing.T, w *reviewWorld) uuid.UUID {
			w.exec(t, `UPDATE resumes SET content = jsonb_set(content, '{projects,entries,0,isHidden}', 'true') WHERE id = $1`, w.resume.ID)
			return w.atlas.ID
		}, true},
		{"another assistant's pending link", func(t *testing.T, w *reviewWorld) uuid.UUID {
			requireProjectToolSuccess(t, w.grantSession(t, projectToolAllScopes), "link_project", w.write(map[string]any{"project_id": w.beacon.ID.String()}))
			return w.beacon.ID
		}, true},
		{"expired pending link", func(t *testing.T, w *reviewWorld) uuid.UUID {
			requireProjectToolSuccess(t, w.session, "link_project", w.write(map[string]any{"project_id": w.beacon.ID.String()}))
			w.exec(t, `UPDATE resume_proposals SET created_at = $2::timestamptz - interval '15 days', expires_at = $2::timestamptz - interval '1 day' WHERE resume_id = $1`,
				w.resume.ID, w.h.clock.Now())
			return w.beacon.ID
		}, false},
		{"not linked", func(_ *testing.T, w *reviewWorld) uuid.UUID { return w.carto.ID }, false},
		{"review turned off", func(t *testing.T, w *reviewWorld) uuid.UUID {
			w.exec(t, `UPDATE resumes SET review_enabled = false WHERE id = $1`, w.resume.ID)
			return w.atlas.ID
		}, false},
		{"unpublished", func(t *testing.T, w *reviewWorld) uuid.UUID {
			w.exec(t, `UPDATE resumes SET live = false, seo_geo_enabled = false WHERE id = $1`, w.resume.ID)
			return w.atlas.ID
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newReviewWorld(t)
			id := tc.setUp(t, w)
			slugs := map[uuid.UUID]string{w.atlas.ID: "atlas", w.beacon.ID: "beacon", w.carto.ID: "carto"}
			before := w.publicState(t)
			for _, step := range w.editProject(id, slugs[id], 1) {
				if !tc.under {
					if got := w.call(t, step); got["outcome"] != "saved" {
						t.Fatalf("%s outcome = %v", step.tool, got["outcome"])
					}
					return
				}
				w.requireProposed(t, step)
			}
			if w.publicState(t) != before {
				t.Fatal("a proposed project edit changed stored values")
			}
		})
	}
}

func TestReviewReplay_OutlivesTheSetting(t *testing.T) {
	w := newReviewWorld(t)
	setReview := func(on bool) {
		w.exec(t, `UPDATE resumes SET review_enabled = $2 WHERE id = $1`, w.resume.ID, on)
	}
	proposed := toolStep{"update_resume_metadata", w.write(map[string]any{"title": "Proposed"})}
	refused := toolStep{"delete_resume", w.write(nil)}
	first := w.call(t, proposed)
	requireProjectToolError(t, w.session, refused.tool, refused.arguments, "owner_review_required")
	setReview(false)
	if again := w.call(t, proposed); again["outcome"] != "proposed" || first["outcome"] != "proposed" {
		t.Fatalf("replay outcome = %v, first %v", again["outcome"], first["outcome"])
	}
	saved := toolStep{"update_personal_details", w.write(map[string]any{"personal_details": map[string]any{"headline": "Saved"}})}
	if got := w.call(t, saved); got["outcome"] != "saved" {
		t.Fatalf("write with review off = %v", got["outcome"])
	}
	setReview(true)
	if got := w.call(t, saved); got["outcome"] != "saved" {
		t.Fatalf("replay with review on = %v", got["outcome"])
	}
	setReview(false)
	w.resume = w.storedResume(t)
	refused.arguments["revision"] = strconv.FormatInt(w.resume.Revision, 10)
	if got := w.call(t, refused); got["outcome"] != "saved" || got["deleted"] != true {
		t.Fatalf("delete after the setting changed = %v", got)
	}
}
