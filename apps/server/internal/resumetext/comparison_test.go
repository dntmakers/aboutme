package resumetext

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	schema "danny.vn/aboutme/packages/schema/gen/go"
)

func ptr[T any](v T) *T { return &v }

func comparisonDocument() schema.Resume {
	month := func(y, m int64) schema.YearMonth { return schema.YearMonth{Y: y, M: &m} }
	contacts := []schema.PersonalDetail{}
	for i, kind := range []schema.Type{
		schema.Email, schema.Phone, schema.Location, schema.Website,
		schema.Github, schema.Linkedin, schema.Twitter, schema.TypeCustom,
	} {
		contacts = append(contacts, schema.PersonalDetail{
			ID: "secret-contact-id", Type: kind, Value: "secret-contact-value", Label: ptr("secret-contact-label"), IsHidden: i%2 == 0,
		})
	}
	return schema.Resume{
		PersonalDetails: schema.PersonalDetails{
			FullName: ptr("secret-full-name"), Headline: ptr("Backend engineer"), Details: contacts,
			Photo: &schema.Photo{Key: "secret-photo-key"},
		},
		Customization: schema.Customization{Layout: schema.Layout{Sections: schema.Sections{
			Main: []string{"work", "certificates"}, Sidebar: []string{"skills"},
		}}},
		Content: map[string]schema.Section{
			"skills": schema.NewSkillSection(nil, ptr("secret-icon"), []schema.SkillEntry{{ID: "s1", Name: ptr("Go"), Level: ptr(int64(4))}}),
			"work": schema.NewWorkSection(ptr("Experience"), nil, []schema.WorkEntry{
				{
					ID: "w1", JobTitle: ptr("Backend Engineer"), Employer: ptr("A startup"), EmployerLink: ptr("https://secret-link.example"),
					City: ptr("secret-city"), Country: ptr("secret-country"),
					Dates:       &schema.DateRange{Start: month(2022, 3), Present: true},
					Description: ptr(`<ul><li>Cut latency<ul><li>With <a href="https://secret-link.example">Go</a></li></ul></li></ul>`),
				},
				{ID: "w2", IsHidden: ptr(true), Dates: &schema.DateRange{Start: schema.YearMonth{Y: 2019}, End: ptr(month(2021, 11))}},
			}),
			"certificates": schema.NewCertificateSection(nil, nil, []schema.CertificateEntry{
				{ID: "c1", Title: ptr("Cloud certificate"), Issuer: ptr("Issuer"), Date: ptr(month(2024, 1)), TitleLink: ptr("https://secret-link.example")},
			}),
		},
	}
}

func TestCompare_ReturnsOnlyTheComparisonForm(t *testing.T) {
	got := Compare("resume-id", "12", "Backend 2026", "en", comparisonDocument())
	want := Comparison{
		ResumeID: "resume-id", Revision: "12", Title: "Backend 2026", Language: "en", Headline: "Backend engineer",
		Sections: []Section{
			{SectionKey: "work", SectionType: "work", Heading: "Experience", Entries: []Entry{
				{
					EntryID: "w1", Title: "Backend Engineer", Organization: "A startup", Start: "2022-03", End: "present",
					Lines: []string{"Cut latency", "With Go"},
				},
				{EntryID: "w2", Hidden: true, Start: "2019", End: "2021-11"},
			}},
			{SectionKey: "certificates", SectionType: "certificate", Entries: []Entry{
				{EntryID: "c1", Title: "Cloud certificate", Organization: "Issuer", Start: "2024-01"},
			}},
			{SectionKey: "skills", SectionType: "skill", Entries: []Entry{{EntryID: "s1", Title: "Go"}}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("comparison = %#v, want %#v", got, want)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "secret") {
		t.Fatalf("comparison carries a left-out value: %s", raw)
	}
}
