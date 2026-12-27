package migrations_test

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/pressly/goose/v3"
)

const gooseImport = "github.com/pressly/goose/v3"

var transactionWords = []string{"ABORT", "BEGIN", "COMMIT", "END", "RELEASE", "ROLLBACK", "SAVEPOINT", "START"}

// goose matches the annotation in any case after removing every "--" and the first "+goose", and rejects a line that starts with a space or tab (goose v3 internal/sqlparser/parser.go).
func disablesTransaction(line string) bool {
	if !strings.HasPrefix(strings.TrimSpace(line), "--") || !strings.Contains(line, "+goose") ||
		strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
		return false
	}
	command := strings.Replace(strings.ReplaceAll(line, "--", ""), "+goose", "", 1)
	return strings.EqualFold(strings.TrimSpace(command), "NO TRANSACTION")
}

var sqlToken = regexp.MustCompile(`^(?:--[^\n\r]*|'(?:[^']|'')*'?|"(?:[^"]|"")*"?|[\p{L}_][\p{L}\p{N}_$]*|\$(?:[\p{L}_][\p{L}\p{N}_]*)?\$|;|\s+|.)`)

var escapedText = regexp.MustCompile(`^[eE]'(?:[^'\\]|\\(?s:.)|'')*'?`)

func transactionStatements(sql string) []string {
	var found []string
	first, previous, atomic := true, "", 0
	lead, routine := "", false
	for len(sql) > 0 {
		token := escapedText.FindString(sql)
		if token == "" {
			token = sqlToken.FindString(sql)
		}
		if strings.HasPrefix(sql, "/*") {
			token = sql[:blockComment(sql)]
		}
		if len(token) > 1 && token[0] == '$' {
			if end := strings.Index(sql[len(token):], token); end >= 0 {
				token = sql[:2*len(token)+end]
			} else {
				token = sql
			}
		}
		sql = sql[len(token):]
		switch {
		case strings.HasPrefix(token, "--"):
			if strings.Contains(token, "+goose") && atomic == 0 {
				first = true
			}
		case strings.HasPrefix(token, "/*") || strings.TrimSpace(token) == "":
		case token == ";":
			first, previous = atomic == 0, ""
		default:
			word := strings.ToUpper(token)
			if first && atomic == 0 {
				lead, routine = word, false
				if slices.Contains(transactionWords, word) {
					found = append(found, word)
				}
			}
			keyword := previous != "."
			switch {
			case atomic == 0 && previous == "PREPARE" && lead == "PREPARE" && word == "TRANSACTION":
				found = append(found, "PREPARE TRANSACTION")
			case lead == "CREATE" && (previous == "CREATE" || previous == "REPLACE") && (word == "FUNCTION" || word == "PROCEDURE"):
				routine = true
			case routine && previous == "BEGIN" && word == "ATOMIC", atomic > 0 && keyword && word == "CASE":
				atomic++
			case atomic > 0 && keyword && word == "END":
				atomic--
			}
			first, previous = false, word
		}
	}
	return found
}

func blockComment(sql string) int {
	depth := 0
	for i := 0; i+1 < len(sql); i++ {
		switch sql[i : i+2] {
		case "/*":
			depth++
			i++
		case "*/":
			depth--
			i++
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(sql)
}

func transactionViolations(fsys fs.FS) ([]string, error) {
	var found []string
	err := fs.WalkDir(fsys, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		switch {
		case strings.HasSuffix(path, ".sql"):
			lines := bufio.NewScanner(bytes.NewReader(data))
			lines.Buffer(nil, len(data)+1)
			for n := 1; lines.Scan(); n++ {
				if disablesTransaction(lines.Text()) {
					found = append(found, fmt.Sprintf("%s:%d: NO TRANSACTION", path, n))
				}
			}
			for _, statement := range transactionStatements(string(data)) {
				found = append(found, path+": "+statement+" statement")
			}
			return lines.Err()
		case strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go"):
			if _, err := goose.NumericComponent(entry.Name()); err == nil {
				found = append(found, path+": Go migration file")
			}
			uses, err := goMigrationUses(path, data)
			found = append(found, uses...)
			return err
		}
		return nil
	})
	return found, err
}

func goMigrationUses(path string, source []byte) ([]string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, source, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var name string
	for _, spec := range file.Imports {
		if value, err := strconv.Unquote(spec.Path.Value); err != nil || value != gooseImport {
			continue
		}
		name = "goose"
		if spec.Name != nil {
			name = spec.Name.Name
		}
	}
	if name == "." {
		return []string{path + ": dot import of goose hides Go migrations"}, nil
	}
	if name == "" {
		return nil, nil
	}
	var found []string
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if pkg, ok := selector.X.(*ast.Ident); !ok || pkg.Name != name {
			return true
		}
		call := selector.Sel.Name
		if strings.HasPrefix(call, "AddMigration") || strings.HasPrefix(call, "AddNamedMigration") ||
			slices.Contains([]string{"NewGoMigration", "WithGoMigrations", "WithIsolateDDL"}, call) {
			found = append(found, path+": goose."+call+" leaves goose's transaction")
		}
		return true
	})
	return found, nil
}

func TestMigrations_KeepGooseTransactions(t *testing.T) {
	t.Parallel()

	for _, dir := range []string{".", ".."} {
		found, err := transactionViolations(os.DirFS(dir))
		if err != nil {
			t.Fatalf("scan %s: %v", dir, err)
		}
		if len(found) != 0 {
			t.Errorf("%s: a migration must run in goose's transaction:\n%s", dir, strings.Join(found, "\n"))
		}
	}
}

func TestTransactionViolations_RefusesFixtures(t *testing.T) {
	t.Parallel()

	annotated := func(line string) string {
		return "-- +goose Up\n" + line + "\nCREATE INDEX CONCURRENTLY i ON t (c);\n"
	}
	registers := func(imports, call string) string {
		return "package x\n\nimport " + imports + " \"" + gooseImport + "\"\n\nfunc init() { " + call + "(nil, nil) }\n"
	}
	for _, tc := range []struct {
		name, file, content string
		refused             bool
	}{
		{"exact", "1_a.sql", annotated("-- +goose NO TRANSACTION"), true},
		{"lower case", "1_a.sql", annotated("-- +goose no transaction"), true},
		{"mixed case", "1_a.sql", annotated("-- +goose No Transaction"), true},
		{"folded letter", "1_a.sql", annotated("-- +goose NO TRAN\u017fACTION"), true},
		{"wide spacing", "1_a.sql", annotated("--   +goose\t\tNO TRANSACTION  \t"), true},
		{"no spacing", "1_a.sql", annotated("--+gooseNO TRANSACTION"), true},
		{"carriage return", "1_a.sql", annotated("-- +goose NO TRANSACTION\r"), true},
		{"dashes inside", "1_a.sql", annotated("-- +goose NO TRANS--ACTION"), true},
		{"marker last", "1_a.sql", annotated("-- NO TRANSACTION +goose"), true},
		{"other leading space", "1_a.sql", annotated("\u00a0-- +goose NO TRANSACTION"), true},
		{"in the down part", "1_a.sql", "-- +goose Up\n-- +goose Down\n-- +goose NO TRANSACTION\n", true},
		{"indented, which goose rejects", "1_a.sql", annotated("  -- +goose NO TRANSACTION"), false},
		{"two inner spaces, which goose rejects", "1_a.sql", annotated("-- +goose NO  TRANSACTION"), false},
		{"prose", "1_a.sql", annotated("-- this uses NO TRANSACTION"), false},
		{"other annotation", "1_a.sql", annotated("-- +goose StatementBegin"), false},
		{"numbered Go file", "2_backfill.go", "package x\n", true},
		{"registration", "register.go", registers("", "goose.AddMigrationContext"), true},
		{"aliased registration", "register.go", registers("g", "g.AddNamedMigrationNoTxContext"), true},
		{"constructed", "register.go", registers("", "goose.NewGoMigration"), true},
		{"dot import", "register.go", registers(".", "AddMigration"), true},
		{"provider", "open.go", registers("", "goose.NewProvider"), false},
		{"isolated DDL", "open.go", registers("", "goose.WithIsolateDDL"), true},
		{"begin", "1_a.sql", "-- +goose Up\nBEGIN;\nSELECT 1;\n", true},
		{"commit after a statement", "1_a.sql", "-- +goose Up\nSELECT 1; commit ;\n", true},
		{"rollback without semicolon", "1_a.sql", "-- +goose Up\nSELECT 1;\nRollback\n", true},
		{"savepoint", "1_a.sql", "-- +goose Up\n  SAVEPOINT a;\n", true},
		{"end", "1_a.sql", "-- +goose Up\nEND TRANSACTION;\n", true},
		{"start transaction", "1_a.sql", "-- +goose Up\nSTART TRANSACTION;\n", true},
		{"after a block comment", "1_a.sql", "-- +goose Up\n/* a /* nested */ ; */ COMMIT;\n", true},
		{"after a function body", "1_a.sql", "-- +goose Up\nDO $x$ BEGIN END $x$;\nCOMMIT;\n", true},
		{"in a function body", "1_a.sql", "-- +goose Up\nCREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$\nBEGIN\n  RETURN 1;\nEND;\n$$;\n", false},
		{"in a tagged body", "1_a.sql", "-- +goose Up\nCREATE FUNCTION f() RETURNS int AS $body$ SELECT 1; COMMIT; $body$ LANGUAGE sql;\n", false},
		{"in a standard body", "1_a.sql", "-- +goose Up\nCREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC\n  SELECT CASE WHEN true THEN 1 END;\n  SELECT 2;\nEND;\n", false},
		{"in text", "1_a.sql", "-- +goose Up\nINSERT INTO t VALUES ('; COMMIT;', E'\\'; BEGIN;');\n", false},
		{"in a quoted name", "1_a.sql", "-- +goose Up\nSELECT \"a;commit\" FROM t;\n", false},
		{"in a comment", "1_a.sql", "-- +goose Up\n-- ; COMMIT;\n/* ; END; */\nSELECT 1;\n", false},
		{"word later in a statement", "1_a.sql", "-- +goose Up\nCREATE TABLE t (i int) ON COMMIT DROP;\n", false},
		{"after a carriage return comment", "1_a.sql", "-- +goose Up\n-- note\rCOMMIT;\n", true},
		{"prepare transaction", "1_a.sql", "-- +goose Up\nPREPARE TRANSACTION 'a';\n", true},
		{"prepared statement", "1_a.sql", "-- +goose Up\nPREPARE s AS SELECT 1;\n", false},
		{"begin atomic outside a routine", "1_a.sql", "-- +goose Up\nSELECT begin atomic FROM t;\nCOMMIT;\n", true},
		{"replaced procedure", "1_a.sql", "-- +goose Up\nCREATE OR REPLACE PROCEDURE p() LANGUAGE sql BEGIN ATOMIC\n  SELECT 1;\nEND;\n", false},
		{"column named case", "1_a.sql", "-- +goose Up\nCREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC\n  SELECT t.case FROM t;\nEND;\nCOMMIT;\n", true},
		{"column named end", "1_a.sql", "-- +goose Up\nCREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC\n  SELECT t . end FROM t;\n  SELECT 2;\nEND;\n", false},
		{"test file", "2_backfill_test.go", "package x\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			found, err := transactionViolations(fstest.MapFS{tc.file: {Data: []byte(tc.content)}})
			if err != nil {
				t.Fatal(err)
			}
			if (len(found) != 0) != tc.refused {
				t.Errorf("violations = %v, want refused %t", found, tc.refused)
			}
		})
	}
}
