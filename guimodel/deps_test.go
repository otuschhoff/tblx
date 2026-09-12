package guimodel

import (
	"github.com/otuschhoff/tblx/internal/deptest"
	"testing"
)

func TestDependencies(t *testing.T) { deptest.AssertExternalImports(t) }

func TestDependencyBoundary(t *testing.T) {
	deptest.AssertDependencyClosure(t,
		"github.com/otuschhoff/tblx",
		"github.com/otuschhoff/tblx/export",
	)
}
