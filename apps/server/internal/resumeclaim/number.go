package resumeclaim

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type number struct {
	value   string
	written string
}

var suffixShifts = map[string]int{
	"k": 3, "nghìn": 3, "ngàn": 3, "thousand": 3,
	"m": 6, "tr": 6, "triệu": 6, "million": 6,
	"b": 9, "bn": 9, "tỷ": 9, "tỉ": 9, "billion": 9,
}

func numbersIn(line string) []number {
	var out []number
	for i := 0; i < len(line); {
		if !isDigit(line[i]) {
			i++
			continue
		}
		end := digitRunEnd(line, i)
		if before, _ := utf8.DecodeLastRuneInString(line[:i]); i > 0 && isWordLetter(before) {
			i = end
			continue
		}
		whole, fraction := splitSeparators(line[i:end])
		shift, stop := suffixAt(line, end)
		percent, stop := percentAt(line, stop)
		value := canonicalNumber(whole, fraction, shift)
		if percent {
			value += "%"
		}
		out = append(out, number{value: value, written: line[i:stop]})
		i = stop
	}
	return out
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func isWordLetter(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) }

func isWordRune(r rune) bool { return isWordLetter(r) || unicode.IsDigit(r) }

func digitRunEnd(line string, i int) int {
	for i < len(line) {
		switch {
		case isDigit(line[i]):
		case (line[i] == '.' || line[i] == ',') && i+1 < len(line) && isDigit(line[i+1]):
		default:
			return i
		}
		i++
	}
	return i
}

func splitSeparators(run string) (whole, fraction string) {
	groups := strings.FieldsFunc(run, func(r rune) bool { return r == '.' || r == ',' })
	if len(groups) == 1 {
		return groups[0], ""
	}
	thousands := len(groups[0]) <= 3 && groups[0] != "0"
	for _, group := range groups[1:] {
		thousands = thousands && len(group) == 3
	}
	if thousands {
		return strings.Join(groups, ""), ""
	}
	last := len(groups) - 1
	return strings.Join(groups[:last], ""), groups[last]
}

func suffixAt(line string, end int) (shift, stop int) {
	start, spaced := end, false
	if start < len(line) && line[start] == ' ' {
		start, spaced = start+1, true
	}
	wordEnd := start
	for wordEnd < len(line) {
		r, size := utf8.DecodeRuneInString(line[wordEnd:])
		if !isWordRune(r) {
			break
		}
		wordEnd += size
	}
	word := strings.ToLower(line[start:wordEnd])
	shift, ok := suffixShifts[word]
	if !ok || spaced && utf8.RuneCountInString(word) == 1 {
		return 0, end
	}
	return shift, wordEnd
}

func percentAt(line string, end int) (percent bool, stop int) {
	start := end
	if start < len(line) && line[start] == ' ' {
		start++
	}
	if strings.HasPrefix(line[start:], "%") {
		return true, start + 1
	}
	for _, word := range []string{"percent", "phần trăm"} {
		stop = start + len(word)
		if stop > len(line) || !strings.EqualFold(line[start:stop], word) {
			continue
		}
		if next, _ := utf8.DecodeRuneInString(line[stop:]); stop == len(line) || !isWordRune(next) {
			return true, stop
		}
	}
	return false, end
}

func canonicalNumber(whole, fraction string, shift int) string {
	if moved := min(shift, len(fraction)); moved > 0 {
		whole, fraction, shift = whole+fraction[:moved], fraction[moved:], shift-moved
	}
	whole += strings.Repeat("0", shift)
	whole = strings.TrimLeft(whole, "0")
	if whole == "" {
		whole = "0"
	}
	if fraction = strings.TrimRight(fraction, "0"); fraction != "" {
		return whole + "." + fraction
	}
	return whole
}
