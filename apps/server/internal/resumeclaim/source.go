package resumeclaim

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	KindOwnerStatement = "owner_statement"
	KindOwnerDocument  = "owner_document"
	KindResume         = "resume"
	KindLibraryProject = "library_project"

	minNoteRunes = 2
	maxNoteRunes = 80
	maxNoteWords = 12
)

var ErrSource = errors.New("resume claim: invalid source")

type Source struct {
	Kind string `json:"kind"`
	Note string `json:"note,omitempty"`
}

func Kinds() []string {
	return []string{KindOwnerStatement, KindOwnerDocument, KindResume, KindLibraryProject}
}

func ParseSource(kind string, note *string) (*Source, error) {
	switch kind {
	case KindOwnerStatement:
		if note != nil {
			return nil, ErrSource
		}
		return &Source{Kind: kind}, nil
	case KindOwnerDocument, KindResume, KindLibraryProject:
		if note == nil || !utf8.ValidString(*note) {
			return nil, ErrSource
		}
	default:
		return nil, ErrSource
	}
	name := strings.TrimSpace(norm.NFC.String(*note))
	length := utf8.RuneCountInString(name)
	if length < minNoteRunes || length > maxNoteRunes || len(strings.Fields(name)) > maxNoteWords ||
		strings.ContainsFunc(name, breaksNote) || holdsAddress(name) {
		return nil, ErrSource
	}
	return &Source{Kind: kind, Note: name}, nil
}

func LibrarySource(name string) *Source {
	cleaned := strings.Map(func(r rune) rune {
		if breaksNote(r) {
			return ' '
		}
		return r
	}, norm.NFC.String(strings.ToValidUTF8(name, "")))
	for holdsAddress(cleaned) {
		cleaned = dropAddress(cleaned)
	}
	words := strings.Fields(cleaned)
	cleaned = strings.Join(words[:min(len(words), maxNoteWords)], " ")
	if runes := []rune(cleaned); len(runes) > maxNoteRunes {
		cleaned = strings.TrimSpace(string(runes[:maxNoteRunes]))
	}
	if cleaned == "" {
		return nil
	}
	return &Source{Kind: KindLibraryProject, Note: cleaned}
}

func breaksNote(r rune) bool { return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) }

func holdsAddress(value string) bool {
	lower := strings.ToLower(value)
	return strings.Contains(lower, "://") || strings.Contains(lower, "www.") || strings.Contains(lower, "@")
}

func dropAddress(value string) string {
	words := strings.Fields(value)
	kept := words[:0]
	for _, word := range words {
		if !holdsAddress(word) {
			kept = append(kept, word)
		}
	}
	return strings.Join(kept, " ")
}
