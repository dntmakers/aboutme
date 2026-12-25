package sharedreview

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"
)

const (
	CodeRequired          = "required"
	CodeTooLong           = "too_long"
	CodeTooMany           = "too_many"
	CodeTooLarge          = "too_large"
	CodeDuplicate         = "duplicate"
	CodeInvalidCharacters = "invalid_characters"
	CodeLinkNotAllowed    = "link_not_allowed"
	CodeAnchorUnknown     = "anchor_unknown"
	CodeCommentUnknown    = "comment_unknown"
)

type Issue struct {
	Path string
	Code string
}

type InvalidError struct {
	Issues []Issue
}

func (e *InvalidError) Error() string { return "sharedreview: review is not valid" }

func invalid(issues []Issue) error {
	if len(issues) == 0 {
		return nil
	}
	return &InvalidError{Issues: issues}
}

func commentPath(index int, field string) string { return fmt.Sprintf("comments[%d].%s", index, field) }

func cleanDraft(draft Draft) (Draft, error) {
	var issues []Issue
	add := func(path, code string) {
		if code != "" {
			issues = append(issues, Issue{Path: path, Code: code})
		}
	}
	clean := Draft{ReviewerName: cleanText(draft.ReviewerName), Comments: make([]DraftComment, len(draft.Comments))}
	add("reviewerName", textProblem(clean.ReviewerName, MaxNameRunes, false))
	anchored, overall, size := 0, 0, 0
	seen := make(map[uuid.UUID]bool, len(draft.Comments))
	for i, comment := range draft.Comments {
		limit := MaxCommentRunes
		if comment.Anchor == nil {
			limit = MaxOverallRunes
			if overall++; overall == 2 {
				add(commentPath(i, "anchor"), CodeDuplicate)
			}
		} else {
			anchored++
		}
		if comment.ID != nil {
			if seen[*comment.ID] {
				add(commentPath(i, "id"), CodeDuplicate)
			}
			seen[*comment.ID] = true
		}
		comment.Body = cleanText(comment.Body)
		size += len(comment.Body)
		add(commentPath(i, "body"), textProblem(comment.Body, limit, true))
		clean.Comments[i] = comment
	}
	switch {
	case len(draft.Comments) == 0:
		add("comments", CodeRequired)
	case anchored > MaxAnchored:
		add("comments", CodeTooMany)
	case size > MaxCommentBytes:
		add("comments", CodeTooLarge)
	}
	return clean, invalid(issues)
}

func cleanText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return norm.NFC.String(strings.TrimFunc(text, func(r rune) bool { return unicode.IsSpace(r) || r == '\ufeff' }))
}

func textProblem(text string, limit int, multiline bool) string {
	switch {
	case strings.TrimFunc(text, func(r rune) bool { return unicode.IsSpace(r) || joinsGlyphs(r) || r == '\ufeff' || r == '\u2800' }) == "":
		return CodeRequired
	case strings.ContainsFunc(text, func(r rune) bool {
		return r == '\n' && !multiline || r != '\n' && !joinsGlyphs(r) && unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp,
			unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
	}):
		return CodeInvalidCharacters
	case holdsLink(text):
		return CodeLinkNotAllowed
	case utf8.RuneCountInString(text) > limit:
		return CodeTooLong
	}
	return ""
}

func joinsGlyphs(r rune) bool { return r == '\u200d' || r == '\ufe0e' || r == '\ufe0f' }

func holdsLink(text string) bool {
	visible := strings.Map(func(r rune) rune {
		if joinsGlyphs(r) {
			return -1
		}
		return r
	}, text)
	folded := strings.ToLower(norm.NFKC.String(visible))
	return strings.Contains(folded, "://") || strings.Contains(folded, "www.")
}
