package resumetext

import (
	"reflect"
	"testing"
)

func TestLines(t *testing.T) {
	for name, tc := range map[string]struct {
		fragment string
		want     []string
	}{
		"empty":       {"", nil},
		"plain":       {"Cut latency", []string{"Cut latency"}},
		"paragraphs":  {"<p>One</p><p>Two</p>", []string{"One", "Two"}},
		"line break":  {"<p>One<br>Two</p>", []string{"One", "Two"}},
		"inline":      {"<p>Built <strong>the</strong> <em>API</em></p>", []string{"Built the API"}},
		"link":        {`<p>See <a href="https://private.example/x">the demo</a></p>`, []string{"See the demo"}},
		"white space": {"<p>  a \n\t b&nbsp;&nbsp;c </p>", []string{"a b c"}},
		"empty lines": {"<p></p><p> </p><br><ul><li></li></ul>", nil},
		"nested list": {
			"<ul><li>Parent<ul><li>Child<ol><li>Grandchild</li></ol></li><li>Second child</li></ul></li><li>Sibling</li></ul>",
			[]string{"Parent", "Child", "Grandchild", "Second child", "Sibling"},
		},
		"paragraph in item": {"<ul><li><p>One</p></li><li><p>Two</p></li></ul>", []string{"One", "Two"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Lines(tc.fragment); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Lines(%q) = %#v, want %#v", tc.fragment, got, tc.want)
			}
		})
	}
}
