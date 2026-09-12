package tabular

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestCoreUIDependencyBoundary(t *testing.T) {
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
			t.Errorf("parse %s: %v", entry.Name(), err)
			continue
		}
		for _, spec := range file.Decls {
			declaration, ok := spec.(*ast.GenDecl)
			if !ok || declaration.Tok != token.IMPORT {
				continue
			}
			for _, importSpec := range declaration.Specs {
				path, err := strconv.Unquote(importSpec.(*ast.ImportSpec).Path.Value)
				if err != nil {
					t.Errorf("parse import in %s: %v", entry.Name(), err)
					continue
				}
				if strings.Contains(strings.SplitN(path, "/", 2)[0], ".") && !strings.HasPrefix(path, "github.com/jedib0t/go-pretty/v6/") && path != "github.com/xuri/excelize/v2" {
					t.Errorf("%s imports disallowed core UI dependency %q", entry.Name(), path)
				}
			}
		}
	}
}
