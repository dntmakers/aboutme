package testutil

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"testing"
)

func NativeOperations(t *testing.T) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "../auth/native_operations.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse the native operation list: %v", err)
	}
	var operations []string
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Name.Name != "isNativeOperation" {
			continue
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			clause, isCase := node.(*ast.CaseClause)
			if !isCase {
				return true
			}
			for _, value := range clause.List {
				literal, isLiteral := value.(*ast.BasicLit)
				if !isLiteral {
					t.Fatal("the native operation list holds something other than a string literal")
				}
				operation, unquoteErr := strconv.Unquote(literal.Value)
				if unquoteErr != nil {
					t.Fatalf("read a native operation name: %v", unquoteErr)
				}
				operations = append(operations, operation)
			}
			return false
		})
	}
	if len(operations) == 0 {
		t.Fatal("the native operation list is empty")
	}
	slices.Sort(operations)
	return operations
}
