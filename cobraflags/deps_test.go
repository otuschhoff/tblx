package cobraflags

import (
	"github.com/otuschhoff/tblx/internal/deptest"
	"testing"
)

func TestDependencies(t *testing.T) {
	deptest.AssertExternalImports(t, "github.com/spf13/cobra", "github.com/spf13/pflag")
}
