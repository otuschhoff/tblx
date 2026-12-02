package tblx

import (
	"testing"

	"github.com/otuschhoff/tblx/internal/deptest"
)

func TestCoreUIDependencyBoundary(t *testing.T) {
	deptest.AssertDependencyClosure(t,
		"github.com/otuschhoff/tblx/internal/cellsyntax",
		"github.com/otuschhoff/tblx/internal/sgr",
		"github.com/otuschhoff/tblx/internal/tablecmd",
	)
}
