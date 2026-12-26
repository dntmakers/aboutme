package skillevidence

import (
	"slices"
	"strings"
	"testing"
)

func loadAliases(t *testing.T) *Aliases {
	t.Helper()
	a, err := LoadAliases()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestTerms_FoldsSplitsAndDropsVersions(t *testing.T) {
	a := loadAliases(t)
	for _, tc := range []struct {
		name  string
		text  string
		shown []string
		keys  []string
	}{
		{"comma list", "Java, Spring Boot, REST API", []string{"Java", "Spring Boot", "REST API"}, []string{"java", "spring boot", "rest api"}},
		{"mixed separators", "ReactJS; Node JS | Golang", []string{"ReactJS", "Node JS", "Golang"}, []string{"react", "node.js", "go"}},
		{"bracketed list", "Excel (Pivot, Power Query)", []string{"Excel"}, []string{"excel"}},
		{"version", "PostgreSQL 16", []string{"PostgreSQL 16"}, []string{"postgresql"}},
		{"alias", "Postgres", []string{"Postgres"}, []string{"postgresql"}},
		{"leading dot", ".NET (C#)", []string{".NET"}, []string{".net"}},
		{"slash", "CI/CD", []string{"CI/CD"}, []string{"ci/cd"}},
		{"vietnamese", "Kiểm thử tự động", []string{"Kiểm thử tự động"}, []string{"kiểm thử tự động"}},
		{"number in a protected name", "Microsoft 365", []string{"Microsoft 365"}, []string{"microsoft 365"}},
		{"html5", "HTML5", []string{"HTML5"}, []string{"html"}},
		{"javascript", "JavaScript", []string{"JavaScript"}, []string{"javascript"}},
		{"java", "Java", []string{"Java"}, []string{"java"}},
		{"key without variant", "ISO 9001", []string{"ISO 9001"}, []string{"iso 9001"}},
		{"unnamed version rest", "Delphi v7.x+", []string{"Delphi v7.x+"}, []string{"delphi"}},
		{"one version only", "Oracle 11 2", []string{"Oracle 11 2"}, []string{"oracle 11"}},
		{"alias after version", "Node 20", []string{"Node 20"}, []string{"node.js"}},
		{"single word number", "365", []string{"365"}, []string{"365"}},
		{"and is not a separator", "Phân tích và thiết kế & UX", []string{"Phân tích và thiết kế & UX"}, []string{"phân tích và thiết kế & ux"}},
		{"decomposed vietnamese", "Ti\u0065\u0302\u0301ng Vi\u0065\u0323\u0302t", []string{"Tiếng Việt"}, []string{"tiếng việt"}},
		{"full width", "Ｊａｖａ，Ｇｏ（ｗｅｂ）、Ｒｕｓｔ", []string{"Java", "Go", "Rust"}, []string{"java", "go", "rust"}},
		{"mixed script", "Thiết kế UI・Tiếng 日本語 • ĐỒ HỌA · Node.JS", []string{"Thiết kế UI・Tiếng 日本語", "ĐỒ HỌA", "Node.JS"}, []string{"thiết kế ui・tiếng 日本語", "đồ họa", "node.js"}},
		{"white space", "  Spring\t\n Boot\u00a0 ", []string{"Spring Boot"}, []string{"spring boot"}},
		{"nested brackets", "A (b (c) d) E", []string{"A E"}, []string{"a e"}},
		{"unclosed bracket", "Go, Excel (Pivot, Power Query", []string{"Go", "Excel"}, []string{"go", "excel"}},
		{"leading label", "Backend: Go, PostgreSQL", []string{"Go", "PostgreSQL"}, []string{"go", "postgresql"}},
		{"label per group", "Backend: Go; Cơ sở dữ liệu: Postgres 16", []string{"Go", "Postgres 16"}, []string{"go", "postgresql"}},
		{"full width label", "Backend： Go", []string{"Go"}, []string{"go"}},
		{"label before slashes", "DevOps: CI/CD, TCP/IP, HTML/CSS", []string{"CI/CD", "TCP/IP", "HTML/CSS"}, []string{"ci/cd", "tcp/ip", "html/css"}},
		{"colon inside a name", "std::vector, AWS re:Invent, ISO 27001:2022", []string{"std::vector", "AWS re:Invent", "ISO 27001:2022"}, []string{"std::vector", "aws re:invent", "iso 27001:2022"}},
		{"label alone", "Backend:", []string{"Backend:"}, []string{"backend:"}},
		{"long text before a colon", "Everything I have used at work so far: Go", []string{"Everything I have used at work so far: Go"}, []string{"everything i have used at work so far: go"}},
		{"empty pieces", " , ; | ", nil, nil},
		{"only brackets", "(Java)", nil, nil},
		{"expanded past the bound", strings.Repeat("\ufdfa", 7), nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := a.Terms(tc.text)
			var shown, keys []string
			for _, term := range first {
				shown = append(shown, term.Shown)
				keys = append(keys, term.Key)
			}
			if !slices.Equal(shown, tc.shown) || !slices.Equal(keys, tc.keys) {
				t.Fatalf("Terms(%q) = %q %q, want %q %q", tc.text, shown, keys, tc.shown, tc.keys)
			}
			if again := a.Terms(tc.text); !slices.Equal(first, again) {
				t.Fatalf("Terms(%q) is not stable: %q then %q", tc.text, first, again)
			}
		})
	}
}
