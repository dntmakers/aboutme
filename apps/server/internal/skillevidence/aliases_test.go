package skillevidence

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestAliases_FileIsCanonical(t *testing.T) {
	a := loadAliases(t)
	if a.Version() < 1 {
		t.Fatalf("version = %d, want at least 1", a.Version())
	}
	for name, key := range a.names {
		if a.names[key] != key {
			t.Errorf("%q names %q, which is not its own key", name, key)
		}
	}
	for name, want := range map[string]string{"golang": "go", "iso 9001": "iso 9001", "c sharp": "c#", "vue3": "vue"} {
		if got := a.names[name]; got != want {
			t.Errorf("names[%q] = %q, want %q", name, got, want)
		}
	}
}

func TestAliases_RefusesAMalformedFile(t *testing.T) {
	var manyKeys, manyVariants strings.Builder
	manyKeys.WriteString("version 1\n")
	for i := range maxAliasKeys + 1 {
		fmt.Fprintf(&manyKeys, "k%04d =\n", i)
	}
	manyVariants.WriteString("version 1\nk =")
	for i := range maxAliasVariants + 1 {
		separator := " |"
		if i == 0 {
			separator = ""
		}
		fmt.Fprintf(&manyVariants, "%s v%05d", separator, i)
	}
	manyVariants.WriteString("\n")
	for name, text := range map[string]string{
		"empty":                    "",
		"no final line feed":       "version 1\ngo = golang",
		"invalid utf-8":            "version 1\n\xff =\n",
		"no version":               "go = golang\n",
		"version zero":             "version 0\n",
		"version with sign":        "version +1\n",
		"blank line":               "version 1\n\ngo = golang\n",
		"comment":                  "version 1\n# go\n",
		"carriage return":          "version 1\ngo = golang\r\n",
		"no separator":             "version 1\ngo\n",
		"empty variant":            "version 1\ngo = \n",
		"upper case":               "version 1\ngo = Golang\n",
		"not nfkc":                 "version 1\ngo = ｇｏ\n",
		"double space":             "version 1\ngo = go  lang\n",
		"equals sign":              "version 1\ngo = a=b\n",
		"round bracket":            "version 1\ngo = go(lang)\n",
		"separator character":      "version 1\ngo = go,lang\n",
		"name too long":            "version 1\ngo = " + strings.Repeat("a", maxAliasRunes+1) + "\n",
		"repeated key":             "version 1\ngo =\ngo =\n",
		"repeated variant":         "version 1\na = x\nb = x\n",
		"variant is also a key":    "version 1\na = b\nb =\n",
		"keys out of order":        "version 1\nb =\na =\n",
		"variants out of order":    "version 1\na = c | b\n",
		"too many keys":            manyKeys.String(),
		"too many variants":        manyVariants.String(),
		"variant repeats its key":  "version 1\na = a\n",
		"version line has a space": "version 1 \n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseAliases(text); !errors.Is(err, errAliasFile) {
				t.Fatalf("parseAliases error = %v, want errAliasFile", err)
			}
		})
	}
}
