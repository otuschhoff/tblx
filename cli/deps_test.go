package cli

import (
	"testing"

	"github.com/otuschhoff/tblx/internal/deptest"
)

func TestDependencyBoundary(t *testing.T) {
	deptest.AssertDependencyClosure(t,
		"github.com/otuschhoff/tblx",
		"github.com/otuschhoff/tblx/ansi",
		"github.com/otuschhoff/tblx/internal/tabledata",
		"github.com/jedib0t/go-pretty/v6/table",
		"github.com/jedib0t/go-pretty/v6/text",
	)
}
