package ansi

import (
	"testing"

	"github.com/otuschhoff/tblx/internal/deptest"
)

func TestDependencies(t *testing.T) { deptest.AssertExternalImports(t) }
