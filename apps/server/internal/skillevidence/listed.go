package skillevidence

import (
	"slices"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"
)

const maxSkills = 100

type Resume struct {
	ID       uuid.UUID
	Title    string
	Lng      string
	Document schema.Resume
}

func (a *Aliases) listed(resumes []Resume) (skills []Skill, truncated bool) {
	skills = []Skill{}
	index := make(map[string]int)
	for _, resume := range resumes {
		for _, entry := range skillEntries(resume.Document) {
			if entry.IsHidden != nil && *entry.IsHidden || entry.Name == nil {
				continue
			}
			for _, term := range a.Terms(*entry.Name) {
				at, known := index[term.Key]
				if !known {
					if len(skills) == maxSkills {
						truncated = true
						continue
					}
					at = len(skills)
					index[term.Key] = at
					skills = append(skills, Skill{Key: term.Key, Name: term.Shown, Listings: []Listing{}, Matches: []Match{}})
				}
				if slices.ContainsFunc(skills[at].Listings, func(l Listing) bool { return l.ResumeID == resume.ID }) {
					continue
				}
				skills[at].Listings = append(skills[at].Listings, Listing{ResumeID: resume.ID, EntryID: entry.ID, Name: term.Shown})
			}
		}
	}
	return skills, truncated
}

func skillEntries(doc schema.Resume) []schema.SkillEntry {
	sections := doc.Customization.Layout.Sections
	var entries []schema.SkillEntry
	for _, key := range slices.Concat(sections.Main, sections.Sidebar) {
		if section, ok := doc.Content[key]; ok && section.SectionType == schema.Skill {
			entries = append(entries, section.SkillEntries...)
		}
	}
	return entries
}
