package cobraflags

import (
	"testing"

	"github.com/otuschhoff/tblx/internal/deptest"
)

func TestDependencyBoundary(t *testing.T) {
	deptest.AssertDependencyClosure(t,
		"github.com/otuschhoff/tblx",
		"github.com/otuschhoff/tblx/export",
		"github.com/spf13/cobra",
	)
}

func TestDependencies(t *testing.T) {
	deptest.AssertExternalImports(t, "github.com/spf13/cobra", "github.com/spf13/pflag")
}
