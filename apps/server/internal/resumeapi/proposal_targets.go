package resumeapi

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/proposal"
)

type proposalTargetJSON struct {
	Section *proposalSectionRefJSON `json:"section"`
	Entry   *proposalEntryRefJSON   `json:"entry"`
	Field   *string                 `json:"field"`
}

type proposalSectionRefJSON struct {
	Key         string             `json:"key"`
	SectionType schema.SectionType `json:"sectionType"`
	DisplayName string             `json:"displayName"`
}

type proposalEntryRefJSON struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type proposalStructureJSON struct {
	Main    []proposalSectionRefJSON `json:"main"`
	Sidebar []proposalSectionRefJSON `json:"sidebar"`
}

type proposalSectionValue struct {
	SectionType schema.SectionType `json:"sectionType"`
	DisplayName *string            `json:"displayName"`
	Entries     []map[string]any   `json:"entries"`
}

type proposalIndex struct {
	documents []*proposal.Values
	parts     []proposal.Part
}

func newProposalIndex(item proposal.OwnerProposal, evaluation proposal.Evaluation) (*proposalIndex, error) {
	view, err := proposal.ReadValues(evaluation.View.Snapshot)
	if err != nil {
		return nil, fmt.Errorf("resumeapi: read proposal view: %w", err)
	}
	index := &proposalIndex{documents: []*proposal.Values{view, evaluation.Stored}}
	for _, change := range item.Changes {
		index.parts = append(index.parts, change.Parts...)
	}
	return index, nil
}

func (x *proposalIndex) sections(key string) []proposalSectionValue {
	var out []proposalSectionValue
	section := proposal.Key{Kind: proposal.KindSection, Section: key}
	for _, document := range x.documents {
		if raw, held := document.Value(section); held && len(raw) > 0 {
			var value proposalSectionValue
			if json.Unmarshal(raw, &value) == nil {
				out = append(out, value)
			}
		}
	}
	return out
}

func (x *proposalIndex) sectionRef(key string) proposalSectionRefJSON {
	ref := proposalSectionRefJSON{Key: key}
	if sections := x.sections(key); len(sections) > 0 {
		section := sections[0]
		ref.SectionType = section.SectionType
		if section.DisplayName != nil {
			ref.DisplayName = *section.DisplayName
		}
		return ref
	}
	ref.SectionType = x.proposedSectionType(key)
	return ref
}

func (x *proposalIndex) proposedSectionType(key string) schema.SectionType {
	name := proposal.Key{Kind: proposal.KindSection, Section: key}.String()
	for _, part := range x.parts {
		if part.Key != name {
			continue
		}
		for _, raw := range []json.RawMessage{part.Result, part.Base} {
			var value proposalSectionValue
			if len(raw) > 0 && json.Unmarshal(raw, &value) == nil && value.SectionType != "" {
				return value.SectionType
			}
		}
	}
	switch kind := schema.SectionType(key); kind {
	case schema.Profile, schema.Work, schema.Education, schema.Skill, schema.Language, schema.Certificate, schema.Project:
		return kind
	default:
		return schema.SectionTypeCustom
	}
}

func (x *proposalIndex) sectionRefs(keys []string) []proposalSectionRefJSON {
	refs := make([]proposalSectionRefJSON, len(keys))
	for i, key := range keys {
		refs[i] = x.sectionRef(key)
	}
	return refs
}

func (x *proposalIndex) entryRef(section, id string) proposalEntryRefJSON {
	ref := proposalEntryRefJSON{ID: id}
	for _, value := range x.sections(section) {
		for _, entry := range value.Entries {
			if entry["id"] == id {
				if ref.Label = entryLabel(value.SectionType, entry); ref.Label != "" {
					return ref
				}
			}
		}
	}
	return ref
}

func entryLabel(kind schema.SectionType, entry map[string]any) string {
	var fields []string
	switch kind {
	case schema.Work:
		fields = []string{"jobTitle", "employer"}
	case schema.Education:
		fields = []string{"degree", "school"}
	case schema.Skill, schema.Language:
		fields = []string{"name"}
	case schema.Certificate, schema.Project, schema.SectionTypeCustom:
		fields = []string{"title"}
	}
	for _, field := range fields {
		if value, ok := entry[field].(string); ok && strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func (x *proposalIndex) target(key proposal.Key) proposalTargetJSON {
	var out proposalTargetJSON
	if key.Section != "" {
		section := x.sectionRef(key.Section)
		out.Section = &section
	}
	if key.Entry != "" {
		entry := x.entryRef(key.Section, key.Entry)
		out.Entry = &entry
	}
	if key.Kind == proposal.KindEntryField || key.Kind == proposal.KindCustomization {
		field := key.Field
		out.Field = &field
	}
	return out
}

func (x *proposalIndex) entryNaming(change proposal.Change, projectID uuid.UUID) string {
	want := projectID.String()
	for _, document := range x.documents {
		for _, part := range change.Parts {
			key, err := proposal.ParseKey(part.Key)
			if err != nil || key.Section == "" {
				continue
			}
			raw, held := document.Value(proposal.Key{Kind: proposal.KindSection, Section: key.Section})
			var section proposalSectionValue
			if !held || json.Unmarshal(raw, &section) != nil {
				continue
			}
			for _, entry := range section.Entries {
				id, ok := entry["id"].(string)
				if ok && entry["projectId"] == want && (key.Entry == "" || key.Entry == id) {
					return id
				}
			}
		}
	}
	return proposedEntryNaming(change, want)
}

func proposedEntryNaming(change proposal.Change, projectID string) string {
	for _, part := range change.Parts {
		key, err := proposal.ParseKey(part.Key)
		if err != nil {
			continue
		}
		if key.Kind == proposal.KindSection {
			section, _ := read[proposalSectionValue](part.Result)
			for _, entry := range section.Entries {
				if id, ok := entry["id"].(string); ok && entry["projectId"] == projectID {
					return id
				}
			}
			continue
		}
		var entry struct {
			ProjectID string `json:"projectId"`
		}
		if key.Kind == proposal.KindEntry && json.Unmarshal(part.Result, &entry) == nil && entry.ProjectID == projectID {
			return key.Entry
		}
	}
	for _, part := range change.Parts {
		if key, err := proposal.ParseKey(part.Key); err == nil && key.Entry != "" {
			return key.Entry
		}
	}
	return ""
}
