package resumeclaim

import (
	"maps"
	"slices"
	"strings"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/resumetext"
)

const ProjectPart = "project"

func dateText(dates *schema.DateRange) string {
	if dates == nil {
		return ""
	}
	out := yearMonth(dates.Start.Y, dates.Start.M) + " – "
	if dates.End != nil {
		out += yearMonth(dates.End.Y, dates.End.M)
	}
	return strings.TrimSpace(out)
}

func plainLines(value string) []string {
	var out []string
	for line := range strings.SplitSeq(value, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

func projectLines(stored project.Document) []string {
	var out []string
	for _, language := range slices.Sorted(maps.Keys(stored.Text)) {
		text := stored.Text[language]
		for _, value := range []string{text.Name, text.Role, text.Summary, text.Outcome} {
			out = append(out, plainLines(value)...)
		}
		out = append(out, resumetext.Lines(text.Description)...)
	}
	out = append(out, stored.Technologies...)
	if dates := dateText(stored.Dates); dates != "" {
		out = append(out, dates)
	}
	return out
}

func detectProject(stored, next project.Document) []Claim {
	texts := newKnown(projectLines(stored))
	var out []Claim
	for _, language := range slices.Sorted(maps.Keys(next.Text)) {
		was, now := stored.Text[language], next.Text[language]
		prefix := "text." + language + "."
		out = append(out, factClaim(ProjectPart, prefix+"name", now.Name, was.Name)...)
		out = append(out, factClaim(ProjectPart, prefix+"role", now.Role, was.Role)...)
		out = append(out, lineClaims(ProjectPart, prefix+"summary", plainLines(now.Summary), texts)...)
		out = append(out, lineClaims(ProjectPart, prefix+"outcome", plainLines(now.Outcome), texts)...)
		out = append(out, lineClaims(ProjectPart, prefix+"description", resumetext.Lines(now.Description), texts)...)
	}
	held := make(map[string]bool, len(stored.Technologies))
	for _, name := range stored.Technologies {
		held[normalize(name)] = true
	}
	var added []string
	for _, name := range next.Technologies {
		if !held[normalize(name)] {
			added = append(added, name)
		}
	}
	if len(added) > 0 {
		joined := strings.Join(added, " · ")
		out = append(out, newClaim(ProjectPart, "technologies", joined, joined, []string{ReasonFact}, nil))
	}
	return append(out, factClaim(ProjectPart, "dates", dateText(next.Dates), dateText(stored.Dates))...)
}
