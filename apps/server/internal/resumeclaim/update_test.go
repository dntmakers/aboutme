package resumeclaim

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
)

var (
	statement = &Source{Kind: KindOwnerStatement}
	document  = &Source{Kind: KindOwnerDocument, Note: "Review 2025"}
)

type proposalFlow struct {
	t        *testing.T
	changes  []proposal.Change
	raw      json.RawMessage
	sequence int64
}

func (f *proposalFlow) call(source *Source, target Target, viewChanged bool, parts ...proposal.Part) ([]Claim, []proposal.MergedChange) {
	f.t.Helper()
	next := []proposal.MergedChange{}
	for _, held := range parts {
		next = append(next, proposal.MergedChange{Change: proposal.Change{Parts: []proposal.Part{held}}, Touched: viewChanged})
	}
	claims, err := UpdateResume(ResumeUpdate{
		Stored: knownDocument(f.t), Previous: f.changes, Claims: f.raw, Sequence: f.sequence,
		Next: next, ViewChanged: viewChanged, Source: source, Target: target,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	f.changes = nil
	for _, change := range next {
		f.changes = append(f.changes, change.Change)
	}
	f.sequence++
	if f.raw, err = Encode(claims, f.sequence); err != nil {
		f.t.Fatal(err)
	}
	return claims, next
}

func sourcesByLine(claims []Claim) map[string]*Source {
	out := map[string]*Source{}
	for _, claim := range claims {
		out[claim.Line] = claim.Source
	}
	return out
}

func TestClaimsKeepTheirSourceAcrossCalls(t *testing.T) {
	t.Parallel()
	key := "entry:work:" + jobID + ":description"
	entry := Target{Entry: jobID}
	f := &proposalFlow{t: t}
	f.call(document, entry, true, part(t, key, list("Led a migration")))
	title := part(t, "entry:work:"+otherID+":jobTitle", "Lead Analyst")
	held := part(t, key, list("Led a migration"))
	claims, next := f.call(statement, Target{Entry: otherID}, true, held, title)
	got := sourcesByLine(claims)
	if *got["Led a migration"] != *document || *got["Lead Analyst"] != *statement || len(next) != 2 {
		t.Fatalf("claims = %+v", claims)
	}
	claims, _ = f.call(statement, entry, true, part(t, key, list("Led a migration", "Cut spend 9%")), title)
	got = sourcesByLine(claims)
	if *got["Led a migration"] != *document || *got["Cut spend 9%"] != *statement {
		t.Fatalf("after adding a line = %+v", claims)
	}
}

func TestAddingCallDoesNotSourceAnOlderClaim(t *testing.T) {
	t.Parallel()
	key := "entry:work:" + jobID + ":description"
	f := &proposalFlow{t: t}
	f.call(nil, Target{Entry: jobID}, true, part(t, key, list("Led a migration")))
	claims, _ := f.call(statement, Target{Entry: jobID}, true, part(t, key, list("Led a migration", "Cut spend 9%")))
	got := sourcesByLine(claims)
	if got["Led a migration"] != nil || got["Cut spend 9%"] == nil {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestRepeatWithASourceSourcesWhatTheToolWrites(t *testing.T) {
	t.Parallel()
	mine := part(t, "entry:work:"+jobID+":description", list("Led a migration"))
	other := part(t, "entry:work:"+otherID+":jobTitle", "Lead Analyst")
	f := &proposalFlow{t: t}
	f.call(nil, Target{Entry: jobID}, true, mine, other)
	claims, next := f.call(statement, Target{Entry: jobID}, false, mine, other)
	got := sourcesByLine(claims)
	if got["Led a migration"] == nil || got["Lead Analyst"] != nil || !next[0].Touched || next[1].Touched {
		t.Fatalf("claims = %+v, touched %t %t", claims, next[0].Touched, next[1].Touched)
	}
	if unsourced := Unsourced(next, claims); len(unsourced) != 0 {
		t.Fatalf("unsourced = %+v", unsourced)
	}
	_, next = f.call(statement, Target{Entry: jobID}, false, mine, other)
	if next[0].Touched || next[1].Touched {
		t.Fatal("a repeat that changes nothing gives out a number")
	}
}

func TestSilentCallLeavesTheMark(t *testing.T) {
	t.Parallel()
	mine := part(t, "entry:work:"+jobID+":description", list("Led a migration"))
	f := &proposalFlow{t: t}
	claims, next := f.call(nil, Target{Entry: jobID}, true, mine)
	if len(claims) != 1 || claims[0].Source != nil || len(Unsourced(next, claims)) != 1 {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestStaleRecordIsDetectedAgainAndKeepsSources(t *testing.T) {
	t.Parallel()
	mine := part(t, "entry:work:"+jobID+":description", list("Led a migration"))
	f := &proposalFlow{t: t}
	first, _ := f.call(document, Target{Entry: jobID}, true, mine)
	added := part(t, "entry:work:"+otherID+":jobTitle", "Lead Analyst")
	changes := append(slices.Clone(f.changes), proposal.Change{Parts: []proposal.Part{added}})
	before := slices.Clone(f.raw)
	for name, raw := range map[string]json.RawMessage{"old sequence": f.raw, "no record": nil} {
		got, err := ForResume(knownDocument(t), changes, raw, f.sequence+1)
		if err != nil || len(got) != 2 {
			t.Fatalf("%s: %+v, %v", name, got, err)
		}
		if raw != nil && *sourcesByLine(got)[first[0].Line] != *document {
			t.Errorf("%s lost the source", name)
		}
	}
	if !slices.Equal(before, f.raw) {
		t.Fatal("a read changed the stored record")
	}
}

func TestEncodedRecordShape(t *testing.T) {
	t.Parallel()
	raw, err := Encode([]Claim{newClaim("p", "description", "x <b> & 1", "x <b> & 1", []string{ReasonNumber}, []string{"1"})}, 12)
	if err != nil || !strings.HasPrefix(string(raw), `{"sequence":"12","claims":[{"part":"p",`) ||
		!strings.Contains(string(raw), `x <b> & 1`) || !strings.Contains(string(raw), `"source":null`) {
		t.Fatalf("record = %s, %v", raw, err)
	}
	if raw, err = Encode(nil, 1); err != nil || string(raw) != `{"sequence":"1","claims":[]}` {
		t.Fatalf("empty record = %s, %v", raw, err)
	}
}

func TestUpdateProjectSources(t *testing.T) {
	t.Parallel()
	stored := project.Document{DefaultLanguage: "en", Text: map[string]project.Text{"en": {Name: "Atlas"}}}
	next := project.Document{DefaultLanguage: "en", Text: map[string]project.Text{"en": {Name: "Atlas", Outcome: "Saved 30%"}}}
	claims, changed := UpdateProject(ProjectUpdate{Stored: stored, Next: next})
	if !changed || len(claims) != 1 || claims[0].Source != nil {
		t.Fatalf("first = %+v, %t", claims, changed)
	}
	raw, err := Encode(claims, 1)
	if err != nil {
		t.Fatal(err)
	}
	repeat := ProjectUpdate{Stored: stored, Claims: raw, Sequence: 1, Previous: &next, Next: next, SameResult: true}
	if _, changed = UpdateProject(repeat); changed {
		t.Fatal("a repeat without a source changes the record")
	}
	repeat.Source = statement
	if claims, changed = UpdateProject(repeat); !changed || claims[0].Source != statement {
		t.Fatalf("repeat with a source = %+v, %t", claims, changed)
	}
	wider := next
	wider.Text = map[string]project.Text{"en": {Name: "Atlas", Outcome: "Saved 30%", Summary: "Served 7 banks"}}
	claims, _ = UpdateProject(ProjectUpdate{Stored: stored, Claims: raw, Sequence: 1, Previous: &next, Next: wider, Source: statement})
	got := sourcesByLine(claims)
	if got["Saved 30%"] != nil || got["Served 7 banks"] == nil {
		t.Fatalf("adding call = %+v", claims)
	}
}

func TestRebasedPartKeepsItsSource(t *testing.T) {
	t.Parallel()
	mine := part(t, "entry:work:"+jobID+":description", list("Led a migration"))
	f := &proposalFlow{t: t}
	f.call(document, Target{Entry: jobID}, true, mine)
	mine.Base = json.RawMessage(`"<p>Changed by the owner</p>"`)
	claims, _ := f.call(statement, Target{Entry: jobID}, true, mine)
	if len(claims) != 1 || claims[0].Source == nil || *claims[0].Source != *document {
		t.Fatalf("claims = %+v", claims)
	}
}
