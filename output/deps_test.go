package output

import (
	"testing"

	"github.com/otuschhoff/tblx/internal/deptest"
)

func TestDependencyBoundary(t *testing.T) {
	deptest.AssertDependencyClosure(t,
		"github.com/otuschhoff/tblx",
		"github.com/otuschhoff/tblx/cli",
		"github.com/otuschhoff/tblx/export",
	)
}
