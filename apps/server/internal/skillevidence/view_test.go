package skillevidence

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/project"
)

const maxResponseBytes = 2 * 1024 * 1024

func libraryProject(n int, name string, technologies ...string) project.Project {
	return project.Project{ID: testUUID(100 + n), Document: project.Document{
		Technologies: technologies, DefaultLanguage: "vi",
		Text: map[string]project.Text{"vi": {Name: name}, "en": {Name: "English " + name}},
	}}
}

func oneResume(names ...string) Resume {
	entries := make([]schema.SkillEntry, len(names))
	for i, name := range names {
		entries[i] = skill(fmt.Sprintf("entry-%d", i), name)
	}
	return Resume{ID: testUUID(1), Title: "Hồ sơ", Lng: "vi", Document: document([]string{"s"}, nil, map[string]schema.Section{"s": skills(entries...)})}
}

func build(t *testing.T, in Input) View {
	t.Helper()
	view, err := loadAliases(t).Build(in)
	if err != nil {
		t.Fatal(err)
	}
	return view
}

func TestBuild_MatchesOnlyEqualKeys(t *testing.T) {
	trap := libraryProject(1, "Java Kafka", "JavaScript", "Kafka Streams")
	trap.Text["vi"] = project.Text{Name: "Java Kafka", Summary: "Java", Description: "Kafka", Role: "Java"}
	match := libraryProject(2, "Thanh toán", "Rust", "Postgres 16", "PostgreSQL")
	linked := oneResume("Java", "Kafka", "PostgreSQL")
	linked.Document.Customization.Layout.Sections.Main = append(linked.Document.Customization.Layout.Sections.Main, "p")
	linked.Document.Content["p"] = schema.NewProjectSection(nil, nil, []schema.ProjectEntry{
		{ID: "p1", ProjectID: ptr(match.ID.String())}, {ID: "p2", ProjectID: ptr(match.ID.String()), IsHidden: ptr(true)},
	})
	view := build(t, Input{
		Resumes: []Resume{linked}, Projects: []project.Project{trap, match}, EvidenceAvailable: true,
		Evidence: map[uuid.UUID][]project.Evidence{trap.ID: {{Title: "Java Kafka", RepositoryName: "a/kafka", Confirmed: true}}},
	})
	for i, want := range []State{StateNone, StateNone, StateProject} {
		if view.Skills[i].Evidence != want {
			t.Errorf("%s evidence = %s, want %s", view.Skills[i].Key, view.Skills[i].Evidence, want)
		}
	}
	if want := []Match{{ProjectID: match.ID, Technology: "Postgres 16"}}; !slices.Equal(view.Skills[2].Matches, want) {
		t.Fatalf("matches = %+v, want %+v", view.Skills[2].Matches, want)
	}
	if len(view.Projects) != 1 || view.Projects[0].ID != match.ID || view.Projects[0].Name != "Thanh toán" ||
		!slices.Equal(view.Projects[0].ResumeIDs, []uuid.UUID{linked.ID}) || view.ProjectCount != 2 {
		t.Fatalf("projects = %+v, projectCount = %d", view.Projects, view.ProjectCount)
	}
}

func TestBuild_StateFollowsConfirmedEvidence(t *testing.T) {
	flag := project.FlagRuleFailed
	plain := project.Evidence{URL: "https://github.com/a/b"}
	flagged := project.Evidence{FlagReason: &flag}
	confirmed := project.Evidence{Confirmed: true}
	first, second := libraryProject(1, "One", "Go"), libraryProject(2, "Two", "Go")
	for _, tc := range []struct {
		name      string
		available bool
		first     []project.Evidence
		second    []project.Evidence
		want      State
		counts    []int
	}{
		{"no items", true, nil, nil, StateProject, []int{0, 0}},
		{"flagged and plain", true, []project.Evidence{flagged, plain}, nil, StateProject, []int{0, 0}},
		{"confirmed on the later match", true, []project.Evidence{flagged}, []project.Evidence{confirmed, plain, confirmed}, StateGitHub, []int{0, 2}},
		{"confirmed then unconfirmed", true, []project.Evidence{confirmed}, nil, StateGitHub, []int{1, 0}},
		{"capability off", false, []project.Evidence{confirmed}, []project.Evidence{confirmed}, StateProject, []int{0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := build(t, Input{
				Resumes: []Resume{oneResume("Go")}, Projects: []project.Project{first, second}, EvidenceAvailable: tc.available,
				Evidence: map[uuid.UUID][]project.Evidence{first.ID: tc.first, second.ID: tc.second},
			})
			if view.Skills[0].Evidence != tc.want || view.EvidenceAvailable != tc.available {
				t.Fatalf("evidence = %s available = %v, want %s %v", view.Skills[0].Evidence, view.EvidenceAvailable, tc.want, tc.available)
			}
			if got := []int{view.Projects[0].ConfirmedEvidence, view.Projects[1].ConfirmedEvidence}; !slices.Equal(got, tc.counts) {
				t.Fatalf("confirmed = %v, want %v", got, tc.counts)
			}
		})
	}
}

func TestBuild_EmptyListsAreArrays(t *testing.T) {
	body, err := json.Marshal(build(t, Input{}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"aliasVersion":1,"evidenceAvailable":false,"truncated":false,"projectCount":0,"resumes":[],"projects":[],"skills":[]}`
	if string(body) != want {
		t.Fatalf("body = %s, want %s", body, want)
	}
}

func TestBuild_CapsSkillsAndFitsTheBound(t *testing.T) {
	names := make([]string, maxSkills+1)
	for i := range names {
		names[i] = fmt.Sprintf("skill%03d", i)
	}
	full := oneResume(names[:maxSkills]...)
	if view := build(t, Input{Resumes: []Resume{full}}); view.Truncated || len(view.Skills) != maxSkills {
		t.Fatalf("truncated = %v, skills = %d, want false, %d", view.Truncated, len(view.Skills), maxSkills)
	}
	later := oneResume(names[0], names[maxSkills])
	later.ID = testUUID(2)
	in := Input{Resumes: []Resume{full, later}}
	view := build(t, in)
	if !view.Truncated || len(view.Skills) != maxSkills || len(view.Skills[0].Listings) != 2 {
		t.Fatalf("truncated = %v, skills = %d, first listings = %d", view.Truncated, len(view.Skills), len(view.Skills[0].Listings))
	}
	first, second := encode(t, view), encode(t, build(t, in))
	if !bytes.Equal(first, second) {
		t.Fatal("equal input gave different bytes")
	}
	if size := len(encode(t, largestView())); size > maxResponseBytes {
		t.Fatalf("largest response = %d bytes, want at most %d", size, maxResponseBytes)
	}
}

func encode(t *testing.T, view View) []byte {
	t.Helper()
	recorder := httptest.NewRecorder()
	api.WriteData(recorder, 200, view)
	return recorder.Body.Bytes()
}

func largestView() View {
	const resumeCount, projectCount = 3, project.MaxProjects
	widest := func(runes int) string { return strings.Repeat("<", runes) }
	id := testUUID(1)
	resumeIDs := []uuid.UUID{id, id, id}
	view := View{AliasVersion: 1 << 30, Truncated: true, ProjectCount: projectCount}
	for range resumeCount {
		view.Resumes = append(view.Resumes, ResumeRef{ID: id, Title: widest(160), Lng: widest(35)})
	}
	for range projectCount {
		view.Projects = append(view.Projects, ProjectRef{ID: id, Name: widest(120), ConfirmedEvidence: project.MaxEvidence, ResumeIDs: resumeIDs})
	}
	for range maxSkills {
		s := Skill{Key: widest(maxTermRunes), Name: widest(maxTermRunes), Evidence: StateProject}
		for range resumeCount {
			s.Listings = append(s.Listings, Listing{ResumeID: id, EntryID: id.String(), Name: widest(maxTermRunes)})
		}
		for range projectCount {
			s.Matches = append(s.Matches, Match{ProjectID: id, Technology: widest(40)})
		}
		view.Skills = append(view.Skills, s)
	}
	return view
}
