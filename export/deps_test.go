package export

import (
	"testing"

	"github.com/otuschhoff/tblx/internal/deptest"
)

func TestDependencyBoundary(t *testing.T) {
	deptest.AssertDependencyClosure(t,
		"github.com/otuschhoff/tblx",
		"github.com/otuschhoff/tblx/internal/tabledata",
		"github.com/xuri/excelize/v2",
	)
}

func TestDependencies(t *testing.T) { deptest.AssertExternalImports(t, "github.com/xuri/excelize/v2") }
