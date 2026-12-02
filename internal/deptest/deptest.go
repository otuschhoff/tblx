// Package deptest verifies package import boundaries from tests.
package deptest

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// AssertExternalImports checks direct imports in the current package against allowed paths.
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
		for _, item := range file.Imports {
			path, err := strconv.Unquote(item.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			first, _, _ := strings.Cut(path, "/")
			if !strings.Contains(first, ".") || path == "github.com/otuschhoff/tblx" || strings.HasPrefix(path, "github.com/otuschhoff/tblx/") {
				continue
			}
			if _, ok := allow[path]; !ok {
				t.Errorf("%s imports disallowed external dependency %q", entry.Name(), path)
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
		if exitError, ok := errors.AsType[*exec.ExitError](err); ok {
			t.Fatalf("go list %s: %s", strings.Join(patterns, " "), exitError.Stderr)
		}
		t.Fatalf("go list %s: %v", strings.Join(patterns, " "), err)
	}
	result := make(map[string]listedPackage)
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var item listedPackage
		err := decoder.Decode(&item)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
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
	allowed := make(map[string]struct{})
	if len(allowedPackages) > 0 {
		for path := range dependencies(t, allowedPackages...) {
			allowed[path] = struct{}{}
		}
	}
	for path, item := range current {
		if item.Standard || !item.DepOnly {
			continue
		}
		if _, ok := allowed[path]; !ok {
			t.Errorf("dependency closure contains disallowed package %q", path)
		}
	}
}
