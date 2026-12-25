package resumeclaim

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resumetext"
)

const (
	headlineOwner = "headline"
	entryField    = "entry"
)

var factFields = []string{"jobTitle", "employer", "degree", "school", "title", "issuer", "subtitle", "name", "level", "date", "dates"}

func isRich(field string) bool {
	return field == "description" || field == "infoHtml" || field == "text"
}

type resumeText struct {
	entries map[string]map[string]any
	whole   []string
	summary *known
}

func readResume(doc schema.Resume) (*resumeText, error) {
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("resume claim: encode document: %w", err)
	}
	var held struct {
		PersonalDetails map[string]any `json:"personalDetails"`
		Content         map[string]struct {
			DisplayName string           `json:"displayName"`
			Entries     []map[string]any `json:"entries"`
		} `json:"content"`
	}
	if err = json.Unmarshal(raw, &held); err != nil {
		return nil, fmt.Errorf("resume claim: read document: %w", err)
	}
	out := &resumeText{entries: map[string]map[string]any{}}
	for _, name := range []string{"fullName", "headline"} {
		if value := factText(held.PersonalDetails[name]); value != "" {
			out.whole = append(out.whole, value)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(held.Content)) {
		section := held.Content[key]
		if section.DisplayName != "" {
			out.whole = append(out.whole, section.DisplayName)
		}
		for _, entry := range section.Entries {
			if id, ok := entry["id"].(string); ok {
				out.entries[id] = entry
			}
			out.whole = append(out.whole, entryLines(entry)...)
		}
	}
	return out, nil
}

func (r *resumeText) all() known {
	if r.summary == nil {
		built := newKnown(r.whole)
		r.summary = &built
	}
	return *r.summary
}

func entryLines(entry map[string]any) []string {
	var out []string
	for _, field := range slices.Sorted(maps.Keys(entry)) {
		switch {
		case field == "id" || field == "projectId" || field == "isHidden":
		case isRich(field):
			out = append(out, richLines(entry[field])...)
		default:
			if value := factText(entry[field]); value != "" {
				out = append(out, value)
			}
		}
	}
	return out
}

func richLines(value any) []string {
	fragment, ok := value.(string)
	if !ok {
		return nil
	}
	return resumetext.Lines(fragment)
}

func factText(value any) string {
	switch held := value.(type) {
	case string:
		return strings.TrimSpace(held)
	case float64:
		return strconv.FormatFloat(held, 'f', -1, 64)
	case map[string]any:
		if start, ok := held["start"].(map[string]any); ok {
			return strings.TrimSpace(monthText(start) + " – " + factText(held["end"]))
		}
		return monthText(held)
	default:
		return ""
	}
}

func monthText(value map[string]any) string {
	year, ok := value["y"].(float64)
	if !ok {
		return ""
	}
	var month *int64
	if m, held := value["m"].(float64); held {
		month = new(int64(m))
	}
	return yearMonth(int64(year), month)
}

func (r *resumeText) detect(part proposal.Part) []Claim {
	key, err := proposal.ParseKey(part.Key)
	if err != nil || len(part.Result) == 0 {
		return nil
	}
	var value any
	if json.Unmarshal(part.Result, &value) != nil {
		return nil
	}
	switch key.Kind {
	case proposal.KindHeadline:
		headline, ok := value.(string)
		if !ok {
			return nil
		}
		return owned(headlineOwner, lineClaims(part.Key, "headline", []string{headline}, r.all()))
	case proposal.KindEntryField:
		return owned(key.Entry, r.fieldClaims(part.Key, key.Field, value, r.entries[key.Entry]))
	case proposal.KindEntry:
		entry, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		return r.entryClaims(part.Key, entry)
	case proposal.KindSection:
		section, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		entries, ok := section["entries"].([]any)
		if !ok {
			return nil
		}
		var out []Claim
		for _, item := range entries {
			if entry, isObject := item.(map[string]any); isObject {
				out = append(out, r.entryClaims(part.Key, entry)...)
			}
		}
		return out
	default:
		return nil
	}
}

func owned(owner string, claims []Claim) []Claim {
	for i := range claims {
		claims[i].owner = owner
	}
	return claims
}

func (r *resumeText) entryClaims(part string, entry map[string]any) []Claim {
	id := factText(entry["id"])
	stored, held := r.entries[id]
	var out []Claim
	if held {
		for _, field := range slices.Sorted(maps.Keys(entry)) {
			out = append(out, r.fieldClaims(part, field, entry[field], stored)...)
		}
		return owned(id, out)
	}
	var facts []string
	for _, field := range factFields {
		if value := factText(entry[field]); value != "" {
			facts = append(facts, value)
		}
	}
	if len(facts) > 0 {
		joined := strings.Join(facts, " · ")
		out = append(out, newClaim(part, entryField, joined, joined, []string{ReasonFact}, nil))
	}
	for _, field := range slices.Sorted(maps.Keys(entry)) {
		if isRich(field) {
			out = append(out, r.fieldClaims(part, field, entry[field], nil)...)
		}
	}
	return owned(id, out)
}

func (r *resumeText) fieldClaims(part, field string, value any, stored map[string]any) []Claim {
	switch {
	case field == "text":
		return lineClaims(part, field, richLines(value), r.all())
	case isRich(field):
		return lineClaims(part, field, richLines(value), newKnown(entryLines(stored)))
	case slices.Contains(factFields, field):
		return factClaim(part, field, factText(value), factText(stored[field]))
	default:
		return nil
	}
}

func factClaim(part, field, value, stored string) []Claim {
	if normalize(value) == "" || normalize(value) == normalize(stored) {
		return nil
	}
	return []Claim{newClaim(part, field, value, value, []string{ReasonFact}, nil)}
}

func lineClaims(part, field string, lines []string, texts known) []Claim {
	var out []Claim
	for _, line := range lines {
		var reasons []string
		if words := wordsOf(line); len(words) > 0 && !texts.holdsHalf(words) {
			reasons = append(reasons, ReasonAchievement)
		}
		numbers := texts.newNumbers(line)
		if len(numbers) > 0 {
			reasons = append(reasons, ReasonNumber)
		}
		if len(reasons) > 0 {
			out = append(out, newClaim(part, field, line, line, reasons, numbers))
		}
	}
	return out
}
