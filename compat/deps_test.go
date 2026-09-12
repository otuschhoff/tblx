package compat

import (
	"github.com/otuschhoff/tabular/internal/deptest"
	"testing"
)

func TestDependencies(t *testing.T) {
	deptest.AssertExternalImports(t, "github.com/jedib0t/go-pretty/v6/table", "github.com/jedib0t/go-pretty/v6/text")
}
