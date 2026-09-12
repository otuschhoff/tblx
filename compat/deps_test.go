package compat

import (
	"testing"

	"github.com/otuschhoff/tblx/internal/deptest"
)

func TestDependencyBoundary(t *testing.T) {
	deptest.AssertDependencyClosure(t,
		"github.com/otuschhoff/tblx",
		"github.com/jedib0t/go-pretty/v6/table",
		"github.com/jedib0t/go-pretty/v6/text",
	)
}

func TestDependencies(t *testing.T) {
	deptest.AssertExternalImports(t, "github.com/jedib0t/go-pretty/v6/table", "github.com/jedib0t/go-pretty/v6/text")
}
