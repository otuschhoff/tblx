package deptest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

func AssertExternalImports(t *testing.T, allowed ...string) {
	t.Helper()
	allow := make(map[string]struct{}, len(allowed))
	for _, path := range allowed {
		allow[path] = struct{}{}
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), entry.Name(), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", entry.Name(), err)
		}
		for _, declaration := range file.Decls {
			imports, ok := declaration.(*ast.GenDecl)
			if !ok || imports.Tok != token.IMPORT {
				continue
			}
			for _, item := range imports.Specs {
				path, err := strconv.Unquote(item.(*ast.ImportSpec).Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(strings.SplitN(path, "/", 2)[0], ".") || path == "github.com/otuschhoff/tabular" || strings.HasPrefix(path, "github.com/otuschhoff/tabular/") {
					continue
				}
				if _, ok := allow[path]; !ok {
					t.Errorf("%s imports disallowed external dependency %q", entry.Name(), path)
				}
			}
		}
	}
}
