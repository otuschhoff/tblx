package deptest

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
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
				if !strings.Contains(strings.SplitN(path, "/", 2)[0], ".") || path == "github.com/otuschhoff/tblx" || strings.HasPrefix(path, "github.com/otuschhoff/tblx/") {
					continue
				}
				if _, ok := allow[path]; !ok {
					t.Errorf("%s imports disallowed external dependency %q", entry.Name(), path)
				}
			}
		}
	}
}

type listedPackage struct {
	ImportPath string
	Standard   bool
	DepOnly    bool
}

func dependencies(t *testing.T, patterns ...string) map[string]listedPackage {
	t.Helper()
	command := exec.Command("go", append([]string{"list", "-deps", "-json"}, patterns...)...)
	output, err := command.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			t.Fatalf("go list %s: %s", strings.Join(patterns, " "), exitError.Stderr)
		}
		t.Fatalf("go list %s: %v", strings.Join(patterns, " "), err)
	}
	result := make(map[string]listedPackage)
	decoder := json.NewDecoder(strings.NewReader(string(output)))
	for decoder.More() {
		var item listedPackage
		if err := decoder.Decode(&item); err != nil {
			t.Fatalf("decode go list output for %s: %v", strings.Join(patterns, " "), err)
		}
		result[item.ImportPath] = item
	}
	return result
}

// AssertDependencyClosure verifies that the current package depends only on
// the standard library and the dependency closures of the listed packages.
func AssertDependencyClosure(t *testing.T, allowedPackages ...string) {
	t.Helper()
	current := dependencies(t, ".")
	command := exec.Command("go", "list", "-f", "{{.ImportPath}}", ".")
	output, err := command.Output()
	if err != nil {
		t.Fatalf("go list current package: %v", err)
	}
	currentPath := strings.TrimSpace(string(output))
	allowed := make(map[string]struct{})
	if len(allowedPackages) > 0 {
		for path := range dependencies(t, allowedPackages...) {
			allowed[path] = struct{}{}
		}
	}
	for path, item := range current {
		if item.Standard || path == currentPath {
			continue
		}
		if _, ok := allowed[path]; !ok {
			t.Errorf("dependency closure contains disallowed package %q", path)
		}
	}
}
