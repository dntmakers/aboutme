package skillevidence

import (
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"
)

func ptr[T any](v T) *T { return &v }

func skill(id, name string) schema.SkillEntry {
	return schema.SkillEntry{ID: id, Name: &name}
}

func testUUID(n int) uuid.UUID {
	return uuid.MustParse(fmt.Sprintf("00000000-0000-4000-8000-%012d", n))
}

func document(main, sidebar []string, content map[string]schema.Section) schema.Resume {
	return schema.Resume{
		Content:       content,
		Customization: schema.Customization{Layout: schema.Layout{Sections: schema.Sections{Main: main, Sidebar: sidebar}}},
	}
}

func skills(entries ...schema.SkillEntry) schema.Section {
	return schema.NewSkillSection(nil, nil, entries)
}

func TestListed_ReadsVisibleSkillNamesInLayoutOrder(t *testing.T) {
	a := loadAliases(t)
	hidden := skill("hidden", "Cobol")
	hidden.IsHidden = ptr(true)
	visible := skill("shown", "Golang")
	visible.IsHidden = ptr(false)
	visible.Level = ptr(int64(5))
	visible.InfoHTML = ptr("<p>Erlang, Elixir</p>")
	first := Resume{ID: testUUID(1), Document: document(
		[]string{"work", "main-skills"}, []string{"languages", "side-skills"},
		map[string]schema.Section{
			"side-skills": skills(skill("s1", "go"), skill("s2", "Kafka")),
			"main-skills": skills(hidden, visible, schema.SkillEntry{ID: "unnamed"}, skill("m2", "(none)"), skill("m3", "Docker, K8s")),
			"languages":   schema.NewLanguageSection(nil, nil, []schema.LanguageEntry{{ID: "l", Name: ptr("English")}}),
			"work":        schema.NewWorkSection(nil, nil, []schema.WorkEntry{{ID: "w", JobTitle: ptr("Rust developer")}}),
			"unplaced":    skills(skill("u", "Perl")),
		},
	)}
	second := Resume{ID: testUUID(2), Document: document([]string{"s"}, nil, map[string]schema.Section{
		"s": skills(skill("t1", "GO"), skill("t2", "golang")),
	})}

	got, truncated := a.listed([]Resume{first, second})
	if truncated {
		t.Fatal("truncated = true, want false")
	}
	var names []string
	for _, s := range got {
		names = append(names, s.Key+"/"+s.Name)
	}
	if want := []string{"go/Golang", "docker/Docker", "kubernetes/K8s", "kafka/Kafka"}; !slices.Equal(names, want) {
		t.Fatalf("skills = %q, want %q", names, want)
	}
	want := []Listing{
		{ResumeID: testUUID(1), EntryID: "shown", Name: "Golang"},
		{ResumeID: testUUID(2), EntryID: "t1", Name: "GO"},
	}
	if !slices.Equal(got[0].Listings, want) {
		t.Fatalf("listings = %+v, want %+v", got[0].Listings, want)
	}
}
