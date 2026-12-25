package resumeclaim

import (
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"
)

const (
	maxKnownLines      = 2000
	maxPostingsPerWord = 64
	maxLineRunes       = 200
)

func collapse(value string) string {
	return strings.Join(strings.Fields(norm.NFKC.String(value)), " ")
}

func normalize(value string) string {
	return strings.ToLower(collapse(value))
}

func wordsOf(line string) []string {
	var out []string
	seen := map[string]bool{}
	for _, word := range strings.FieldsFunc(normalize(line), func(r rune) bool { return !isWordRune(r) }) {
		if !seen[word] && strings.ContainsFunc(word, isWordLetter) {
			seen[word] = true
			out = append(out, word)
		}
	}
	return out
}

type known struct {
	lines   map[string][]int
	numbers map[string]bool
	tokens  map[string]bool
}

func newKnown(lines []string) known {
	out := known{lines: map[string][]int{}, numbers: map[string]bool{}, tokens: map[string]bool{}}
	for i, line := range lines[:min(len(lines), maxKnownLines)] {
		for _, word := range wordsOf(line) {
			out.lines[word] = append(out.lines[word], i)
		}
		for _, held := range numbersIn(collapse(line)) {
			if held.token != "" {
				out.tokens[held.token] = true
			} else {
				out.numbers[held.value] = true
			}
		}
	}
	return out
}

func (k known) holdsHalf(words []string) bool {
	postings := 0
	for _, word := range words {
		postings += len(k.lines[word])
	}
	if postings > maxPostingsPerWord*len(words) {
		return false
	}
	shared := map[int]int{}
	for _, word := range words {
		for _, line := range k.lines[word] {
			shared[line]++
			if 2*shared[line] >= len(words) {
				return true
			}
		}
	}
	return false
}

func (k known) newNumbers(line string) []string {
	var out []string
	for _, held := range numbersIn(collapse(line)) {
		found := k.numbers[held.value]
		if held.token != "" {
			found = k.tokens[held.token]
		}
		if !found {
			out = append(out, held.written)
		}
	}
	return out
}

func cut(line string) string {
	runes := []rune(line)
	if len(runes) <= maxLineRunes {
		return line
	}
	return string(runes[:maxLineRunes-1]) + "…"
}

func yearMonth(year int64, month *int64) string {
	out := strconv.FormatInt(year, 10)
	if month == nil {
		return out
	}
	if *month < 10 {
		out += "-0"
	} else {
		out += "-"
	}
	return out + strconv.FormatInt(*month, 10)
}
