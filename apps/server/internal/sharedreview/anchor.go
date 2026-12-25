package sharedreview

import (
	"fmt"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/publicresume"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
)

type publicSection struct {
	sectionType string
	entries     map[uuid.UUID]bool
}

type publicAnchors map[string]publicSection

func (a publicAnchors) resolve(ref AnchorRef) (Anchor, bool) {
	section, ok := a[ref.SectionKey]
	if !ok || ref.EntryID != nil && !section.entries[*ref.EntryID] {
		return Anchor{}, false
	}
	return Anchor{SectionKey: ref.SectionKey, SectionType: section.sectionType, EntryID: ref.EntryID}, true
}

func anchorsOfRow(projector *docmigrate.Projector, row store.Resume) (publicAnchors, error) {
	details, content, customization, err := projector.Project(row.PersonalDetails, row.Content, row.Customization, row.SchemaVersion)
	if err != nil {
		return nil, fmt.Errorf("sharedreview: project resume: %w", err)
	}
	doc, err := resume.DecodeParts(details, content, customization, docmigrate.CurrentVersion)
	if err != nil {
		return nil, fmt.Errorf("sharedreview: decode resume: %w", err)
	}
	return anchorsOf(publicresume.ProjectDocument(doc, "").Content), nil
}

func anchorsOf(content publicresume.PublicContent) publicAnchors {
	anchors := make(publicAnchors, len(content))
	for key, section := range content {
		entries := make(map[uuid.UUID]bool)
		for _, raw := range entryIDs(section) {
			if id, err := uuid.Parse(raw); err == nil {
				entries[id] = true
			}
		}
		anchors[key] = publicSection{sectionType: section.SectionType, entries: entries}
	}
	return anchors
}

func entryIDs(section publicresume.PublicSection) []string {
	var ids []string
	for _, entry := range section.ProfileEntries {
		ids = append(ids, entry.ID)
	}
	for _, entry := range section.WorkEntries {
		ids = append(ids, entry.ID)
	}
	for _, entry := range section.EducationEntries {
		ids = append(ids, entry.ID)
	}
	for _, entry := range section.SkillEntries {
		ids = append(ids, entry.ID)
	}
	for _, entry := range section.LanguageEntries {
		ids = append(ids, entry.ID)
	}
	for _, entry := range section.CertificateEntries {
		ids = append(ids, entry.ID)
	}
	for _, entry := range section.ProjectEntries {
		ids = append(ids, entry.ID)
	}
	for _, entry := range section.CustomEntries {
		ids = append(ids, entry.ID)
	}
	return ids
}

func sameTarget(stored *Anchor, ref *AnchorRef) bool {
	if stored == nil || ref == nil {
		return stored == nil && ref == nil
	}
	if stored.SectionKey != ref.SectionKey {
		return false
	}
	if stored.EntryID == nil || ref.EntryID == nil {
		return stored.EntryID == nil && ref.EntryID == nil
	}
	return *stored.EntryID == *ref.EntryID
}

func planComments(stored []Comment, draft []DraftComment, anchors publicAnchors) ([]plannedComment, error) {
	byID := make(map[uuid.UUID]Comment, len(stored))
	for _, comment := range stored {
		byID[comment.ID] = comment
	}
	var issues []Issue
	planned := make([]plannedComment, len(draft))
	for i, next := range draft {
		planned[i] = plannedComment{id: next.ID, body: next.Body}
		if next.ID != nil {
			previous, ok := byID[*next.ID]
			if !ok {
				issues = append(issues, Issue{Path: commentPath(i, "id"), Code: CodeCommentUnknown})
				continue
			}
			if sameTarget(previous.Anchor, next.Anchor) {
				planned[i].anchor = previous.Anchor
				planned[i].resolved = previous.Resolved && previous.Body == next.Body
				continue
			}
		}
		if next.Anchor == nil {
			continue
		}
		anchor, ok := anchors.resolve(*next.Anchor)
		if !ok {
			issues = append(issues, Issue{Path: commentPath(i, "anchor"), Code: CodeAnchorUnknown})
			continue
		}
		planned[i].anchor = &anchor
	}
	return planned, invalid(issues)
}

type plannedComment struct {
	id       *uuid.UUID
	anchor   *Anchor
	body     string
	resolved bool
}
