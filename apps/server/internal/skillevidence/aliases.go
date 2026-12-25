package skillevidence

import (
	_ "embed"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

//go:embed aliases.txt
var aliasFile string

const (
	maxAliasKeys     = 500
	maxAliasVariants = 2000
	maxAliasRunes    = 40
)

var errAliasFile = errors.New("skillevidence: alias file is invalid")

type Aliases struct {
	version int
	names   map[string]string
}

func LoadAliases() (*Aliases, error) { return parseAliases(aliasFile) }

func (a *Aliases) Version() int { return a.version }

func parseAliases(text string) (*Aliases, error) {
	if !utf8.ValidString(text) || !strings.HasSuffix(text, "\n") {
		return nil, fmt.Errorf("%w: want UTF-8 with a line feed after each line", errAliasFile)
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	version, err := aliasVersion(lines[0])
	if err != nil {
		return nil, err
	}
	a := &Aliases{version: version, names: make(map[string]string)}
	keys, variants, previous := 0, 0, ""
	for i, line := range lines[1:] {
		key, list, lineErr := aliasLine(line)
		if lineErr == nil && keys > 0 && key <= previous {
			lineErr = errors.New("keys are not in byte order")
		}
		if lineErr == nil {
			lineErr = a.add(key, list)
		}
		if lineErr != nil {
			return nil, fmt.Errorf("%w: line %d: %w", errAliasFile, i+2, lineErr)
		}
		previous = key
		keys++
		variants += len(list)
	}
	if keys > maxAliasKeys || variants > maxAliasVariants {
		return nil, fmt.Errorf("%w: %d keys and %d variants exceed the size bound", errAliasFile, keys, variants)
	}
	return a, nil
}

func aliasVersion(line string) (int, error) {
	digits, found := strings.CutPrefix(line, "version ")
	version, err := strconv.Atoi(digits)
	if !found || err != nil || version < 1 || strconv.Itoa(version) != digits {
		return 0, fmt.Errorf("%w: line 1: want \"version N\"", errAliasFile)
	}
	return version, nil
}

func aliasLine(line string) (string, []string, error) {
	if strings.HasPrefix(line, "# ") {
		return "", nil, errors.New("comments are not allowed")
	}
	if key, ok := strings.CutSuffix(line, " ="); ok {
		return key, nil, nil
	}
	key, list, ok := strings.Cut(line, " = ")
	if !ok {
		return "", nil, errors.New("want \"key = variant | variant\" or \"key =\"")
	}
	variants := strings.Split(list, " | ")
	for i := 1; i < len(variants); i++ {
		if variants[i] <= variants[i-1] {
			return "", nil, errors.New("variants are not in byte order")
		}
	}
	return key, variants, nil
}

func (a *Aliases) add(key string, variants []string) error {
	for _, name := range append([]string{key}, variants...) {
		if !validAliasName(name) {
			return fmt.Errorf("name %q is not allowed", name)
		}
		if _, repeated := a.names[name]; repeated {
			return fmt.Errorf("name %q appears twice", name)
		}
		a.names[name] = key
	}
	return nil
}

func validAliasName(name string) bool {
	length := utf8.RuneCountInString(name)
	return length >= 1 && length <= maxAliasRunes &&
		name == strings.ToLower(name) && norm.NFKC.IsNormalString(name) && name == collapseSpace(name) &&
		!strings.ContainsAny(name, "=()"+separators)
}
