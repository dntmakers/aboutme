package resumetext

import (
	"fmt"

	schema "danny.vn/aboutme/packages/schema/gen/go"
)

type Comparison struct {
	ResumeID string    `json:"resume_id"`
	Revision string    `json:"revision"`
	Title    string    `json:"title"`
	Language string    `json:"language"`
	Headline string    `json:"headline"`
	Sections []Section `json:"sections"`
}

type Section struct {
	SectionKey  string  `json:"section_key"`
	SectionType string  `json:"section_type"`
	Heading     string  `json:"heading"`
	Entries     []Entry `json:"entries"`
}

type Entry struct {
	EntryID      string   `json:"entry_id"`
	Hidden       bool     `json:"hidden"`
	Title        string   `json:"title,omitempty"`
	Organization string   `json:"organization,omitempty"`
	Start        string   `json:"start,omitempty"`
	End          string   `json:"end,omitempty"`
	Lines        []string `json:"lines,omitempty"`
}

func Compare(resumeID, revision, title, language string, document schema.Resume) Comparison {
	order := document.Customization.Layout.Sections
	keys := append(append([]string{}, order.Main...), order.Sidebar...)
	sections := make([]Section, 0, len(keys))
	for _, key := range keys {
		section, ok := document.Content[key]
		if !ok {
			continue
		}
		sections = append(sections, Section{
			SectionKey: key, SectionType: string(section.SectionType),
			Heading: value(section.DisplayName), Entries: entries(section),
		})
	}
	return Comparison{
		ResumeID: resumeID, Revision: revision, Title: title, Language: language,
		Headline: value(document.PersonalDetails.Headline), Sections: sections,
	}
}

func entries(section schema.Section) []Entry {
	out := []Entry{}
	for _, e := range section.ProfileEntries {
		out = append(out, Entry{EntryID: e.ID, Hidden: hidden(e.IsHidden), Lines: richLines(e.Text)})
	}
	for _, e := range section.WorkEntries {
		out = append(out, withRange(Entry{
			EntryID: e.ID, Hidden: hidden(e.IsHidden), Title: value(e.JobTitle),
			Organization: value(e.Employer), Lines: richLines(e.Description),
		}, e.Dates))
	}
	for _, e := range section.EducationEntries {
		out = append(out, withRange(Entry{
			EntryID: e.ID, Hidden: hidden(e.IsHidden), Title: value(e.Degree),
			Organization: value(e.School), Lines: richLines(e.Description),
		}, e.Dates))
	}
	for _, e := range section.SkillEntries {
		out = append(out, Entry{EntryID: e.ID, Hidden: hidden(e.IsHidden), Title: value(e.Name), Lines: richLines(e.InfoHTML)})
	}
	for _, e := range section.LanguageEntries {
		out = append(out, Entry{EntryID: e.ID, Hidden: hidden(e.IsHidden), Title: value(e.Name)})
	}
	for _, e := range section.CertificateEntries {
		entry := Entry{
			EntryID: e.ID, Hidden: hidden(e.IsHidden), Title: value(e.Title),
			Organization: value(e.Issuer), Lines: richLines(e.Description),
		}
		if e.Date != nil {
			entry.Start = yearMonth(*e.Date)
		}
		out = append(out, entry)
	}
	for _, e := range section.ProjectEntries {
		out = append(out, withRange(Entry{
			EntryID: e.ID, Hidden: hidden(e.IsHidden), Title: value(e.Title),
			Organization: value(e.Subtitle), Lines: richLines(e.Description),
		}, e.Dates))
	}
	for _, e := range section.CustomEntries {
		out = append(out, withRange(Entry{
			EntryID: e.ID, Hidden: hidden(e.IsHidden), Title: value(e.Title),
			Organization: value(e.Subtitle), Lines: richLines(e.Description),
		}, e.Dates))
	}
	return out
}

func withRange(entry Entry, dates *schema.DateRange) Entry {
	if dates == nil {
		return entry
	}
	entry.Start = yearMonth(dates.Start)
	switch {
	case dates.Present:
		entry.End = "present"
	case dates.End != nil:
		entry.End = yearMonth(*dates.End)
	}
	return entry
}

func yearMonth(date schema.YearMonth) string {
	if date.Y == 0 {
		return ""
	}
	if date.M == nil {
		return fmt.Sprintf("%04d", date.Y)
	}
	return fmt.Sprintf("%04d-%02d", date.Y, *date.M)
}

func richLines(fragment *string) []string {
	return Lines(value(fragment))
}

func value(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func hidden(flag *bool) bool { return flag != nil && *flag }
