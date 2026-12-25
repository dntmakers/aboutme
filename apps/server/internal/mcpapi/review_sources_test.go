package mcpapi

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
	"danny.vn/aboutme/apps/server/internal/store"
)

type listedClaims struct {
	Proposals []struct {
		Kind    string `json:"kind"`
		Changes []struct {
			State  string             `json:"state"`
			Claims []resumeclaim.Item `json:"claims"`
		} `json:"changes"`
	} `json:"proposals"`
}

func (w *reviewWorld) claims(t *testing.T, kind string) []resumeclaim.Item {
	t.Helper()
	var out listedClaims
	if err := json.Unmarshal(requireProjectToolSuccess(t, w.session, "list_proposals", map[string]any{}), &out); err != nil {
		t.Fatal(err)
	}
	var claims []resumeclaim.Item
	for _, held := range out.Proposals {
		for _, change := range held.Changes {
			if held.Kind == kind {
				claims = append(claims, change.Claims...)
			}
		}
	}
	return claims
}

func (w *reviewWorld) headline(value string, source map[string]any) map[string]any {
	fields := map[string]any{"personal_details": map[string]any{"headline": value}}
	if source != nil {
		fields["source"] = source
	}
	return w.write(fields)
}

func (w *reviewWorld) unsourced(t *testing.T, tool string, arguments map[string]any) []resumeclaim.Item {
	t.Helper()
	var out struct {
		UnsourcedClaims []resumeclaim.Item `json:"unsourced_claims"`
	}
	if err := json.Unmarshal(requireProjectToolSuccess(t, w.session, tool, arguments), &out); err != nil {
		t.Fatal(err)
	}
	return out.UnsourcedClaims
}

func (w *reviewWorld) storedPersonalDetails(t *testing.T) map[string]any {
	t.Helper()
	raw, err := json.Marshal(w.resume.Doc.PersonalDetails)
	if err != nil {
		t.Fatal(err)
	}
	var details map[string]any
	if err = json.Unmarshal(raw, &details); err != nil {
		t.Fatal(err)
	}
	delete(details, "photo")
	return details
}

func TestReviewSources_ResumeClaimsAreStoredListedAndCleared(t *testing.T) {
	w := newReviewWorld(t)
	const value = "Led 40 migrations"
	if got := w.unsourced(t, "update_personal_details", w.headline(value, nil)); len(got) != 1 {
		t.Fatalf("unsourced = %+v", got)
	}
	got := w.claims(t, "resume")
	if len(got) != 1 || got[0].Source != nil || got[0].Line != value {
		t.Fatalf("claims = %+v", got)
	}
	if left := w.unsourced(t, "update_personal_details", w.headline(value, map[string]any{"kind": "owner_statement"})); len(left) != 0 {
		t.Fatalf("unsourced after naming a source = %+v", left)
	}
	if got = w.claims(t, "resume"); len(got) != 1 || got[0].Source == nil || got[0].Source.Kind != resumeclaim.KindOwnerStatement {
		t.Fatalf("claims = %+v", got)
	}

	const stored = `SELECT count(*) FROM resume_proposals WHERE resume_id = $1 AND claims IS NOT NULL`
	w.exec(t, `UPDATE resume_proposals SET claims = NULL WHERE resume_id = $1`, w.resume.ID)
	if got = w.claims(t, "resume"); len(got) != 1 || got[0].Source != nil {
		t.Fatalf("claims without a record = %+v", got)
	}
	if w.count(t, stored, w.resume.ID) != 0 {
		t.Fatal("a read wrote the claims")
	}
	w.unsourced(t, "update_personal_details", w.headline("Led 41 migrations", nil))
	if w.count(t, stored, w.resume.ID) != 1 {
		t.Fatal("a write stored no claims")
	}
	w.unsourced(t, "update_personal_details", w.write(map[string]any{"personal_details": w.storedPersonalDetails(t)}))
	if left := w.count(t, `SELECT count(*) FROM resume_proposals WHERE resume_id = $1`, w.resume.ID); left != 0 {
		t.Fatalf("an edit back to the stored values left %d proposals", left)
	}
}

func TestReviewSources_DirectSaveKeepsNoTrace(t *testing.T) {
	w := newReviewWorld(t)
	w.exec(t, `UPDATE resumes SET live = false, seo_geo_enabled = false, review_enabled = false WHERE id = $1`, w.resume.ID)
	bad := w.headline("Led 40 migrations", map[string]any{"kind": "resume", "note": "see https://x.example"})
	requireProjectToolError(t, w.session, "update_personal_details", bad, "validation_failed")
	if stored := w.storedResume(t); stored.Revision != w.resume.Revision {
		t.Fatal("a refused source saved the write")
	}
	good := w.headline("Led 40 migrations", map[string]any{"kind": "owner_document", "note": "trace-sentinel"})
	requireProjectToolSuccess(t, w.session, "update_personal_details", good)
	if w.count(t, `SELECT count(*) FROM resume_proposals p WHERE p::text LIKE '%trace-sentinel%'`) != 0 ||
		w.count(t, `SELECT count(*) FROM resumes r WHERE r::text LIKE '%trace-sentinel%'`) != 0 {
		t.Fatal("a saved write kept its source")
	}
}

func TestReviewSources_ProjectClaims(t *testing.T) {
	w := newReviewWorld(t)
	arguments := func(source map[string]any) map[string]any {
		document := projectToolDocumentArgument("Atlas")
		text, ok := document["text"].(map[string]any)["en"].(map[string]any)
		if !ok {
			t.Fatal("project document holds no English text")
		}
		text["outcome"] = "Saved 30% of the spend"
		out := map[string]any{
			"idempotency_key": uuid.NewString(), "project_id": w.atlas.ID.String(), "revision": "1",
			"slug": w.atlas.Slug, "document": document,
		}
		if source != nil {
			out["source"] = source
		}
		return out
	}
	silent := w.unsourced(t, "update_project", arguments(nil))
	if len(silent) == 0 || !strings.Contains(silent[len(silent)-1].Line, "30%") && !strings.Contains(silent[0].Line, "30%") {
		t.Fatalf("unsourced = %+v", silent)
	}
	named := map[string]any{"kind": "owner_document", "note": "Cost report"}
	if left := w.unsourced(t, "update_project", arguments(named)); len(left) != 0 {
		t.Fatalf("unsourced after naming a source = %+v", left)
	}
	got := w.claims(t, "project")
	if len(got) == 0 || got[0].Source == nil || got[0].Source.Note != "Cost report" {
		t.Fatalf("claims = %+v", got)
	}
}

func TestReviewSources_ClosingLeavesNoClaims(t *testing.T) {
	w := newReviewWorld(t)
	w.unsourced(t, "update_personal_details", w.headline("Led 40 migrations", nil))
	w.unsourced(t, "update_project", map[string]any{
		"idempotency_key": uuid.NewString(), "project_id": w.atlas.ID.String(), "revision": "1",
		"slug": w.atlas.Slug, "document": projectToolDocumentArgument("Claimed"),
	})
	const held = `SELECT (SELECT count(*) FROM resume_proposals WHERE resume_id = $1 AND claims IS NOT NULL)
		+ (SELECT count(*) FROM project_proposals WHERE project_id = $2 AND claims IS NOT NULL)`
	if w.count(t, held, w.resume.ID, w.atlas.ID) != 2 {
		t.Fatal("the proposals hold no claims")
	}
	later := w.h.clock.Now().Add(2 * proposal.PendingLifetime)
	if _, err := w.h.q.ExpireResumeProposalsPage(t.Context(), store.ExpireResumeProposalsPageParams{Now: later, PageLimit: 100}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.h.q.ExpireProjectProposalsPage(t.Context(), store.ExpireProjectProposalsPageParams{Now: later, PageLimit: 100}); err != nil {
		t.Fatal(err)
	}
	if w.count(t, held, w.resume.ID, w.atlas.ID) != 0 {
		t.Fatal("a closed proposal keeps claims")
	}
}

func TestReviewSources_WithdrawalAndDeletionLeaveNoClaims(t *testing.T) {
	w := newReviewWorld(t)
	w.unsourced(t, "update_personal_details", w.headline("Led 40 migrations", nil))
	var grant uuid.UUID
	if err := w.h.pool.QueryRow(t.Context(), `SELECT grant_id FROM resume_proposals WHERE resume_id = $1`, w.resume.ID).Scan(&grant); err != nil {
		t.Fatal(err)
	}
	if _, err := w.h.q.WithdrawResumeProposalsForGrant(t.Context(), store.WithdrawResumeProposalsForGrantParams{
		Now: w.h.clock.Now(), UserID: w.h.user.ID, GrantID: grant,
	}); err != nil {
		t.Fatal(err)
	}
	const held = `SELECT count(*) FROM resume_proposals WHERE resume_id = $1 AND claims IS NOT NULL`
	if w.count(t, held, w.resume.ID) != 0 {
		t.Fatal("a withdrawn proposal keeps claims")
	}
	w.unsourced(t, "update_personal_details", w.headline("Led 41 migrations", nil))
	w.exec(t, `DELETE FROM resumes WHERE id = $1`, w.resume.ID)
	if w.count(t, held, w.resume.ID) != 0 {
		t.Fatal("a deleted resume keeps claims")
	}
}
