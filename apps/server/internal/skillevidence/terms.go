package skillevidence

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	maxTermRunes  = 120
	maxLabelRunes = 30
	separators    = ",;|•·、"
	labelEnd      = ": "
)

var versionWord = regexp.MustCompile(`^v?[0-9]+(\.[0-9x]+)*\+?$`)

type Term struct {
	Shown string
	Key   string
}

func (a *Aliases) Terms(text string) []Term {
	plain := withoutBrackets(collapseSpace(norm.NFKC.String(text)))
	var terms []Term
	for _, piece := range strings.FieldsFunc(plain, isSeparator) {
		shown := withoutLabel(collapseSpace(piece))
		if shown == "" {
			continue
		}
		key := a.key(strings.ToLower(shown))
		if utf8.RuneCountInString(shown) > maxTermRunes || utf8.RuneCountInString(key) > maxTermRunes {
			continue
		}
		terms = append(terms, Term{Shown: shown, Key: key})
	}
	return terms
}

func (a *Aliases) key(name string) string {
	if key, ok := a.names[name]; ok {
		return key
	}
	cut := strings.LastIndexByte(name, ' ')
	if cut < 0 || !versionWord.MatchString(name[cut+1:]) {
		return name
	}
	rest := name[:cut]
	if key, ok := a.names[rest]; ok {
		return key
	}
	return rest
}

func withoutLabel(piece string) string {
	label, rest, found := strings.Cut(piece, labelEnd)
	if !found || utf8.RuneCountInString(label) > maxLabelRunes {
		return piece
	}
	return rest
}

func isSeparator(r rune) bool { return strings.ContainsRune(separators, r) }

func collapseSpace(text string) string { return strings.Join(strings.Fields(text), " ") }

func withoutBrackets(text string) string {
	var out strings.Builder
	depth := 0
	for _, r := range text {
		switch {
		case r == '(':
			depth++
		case r == ')' && depth > 0:
			depth--
		case depth == 0:
			out.WriteRune(r)
		}
	}
	return out.String()
}
