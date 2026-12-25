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
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/pressly/goose/v3"
)

const gooseImport = "github.com/pressly/goose/v3"

// goose matches the annotation in any case after removing every "--" and the first "+goose", and rejects a line that starts with a space or tab (goose v3 internal/sqlparser/parser.go).
func disablesTransaction(line string) bool {
	if !strings.HasPrefix(strings.TrimSpace(line), "--") || !strings.Contains(line, "+goose") ||
		strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
		return false
	}
	command := strings.Replace(strings.ReplaceAll(line, "--", ""), "+goose", "", 1)
	return strings.EqualFold(strings.TrimSpace(command), "NO TRANSACTION")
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
			slices.Contains([]string{"NewGoMigration", "WithGoMigrations"}, call) {
			found = append(found, path+": Go migration through goose."+call)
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
