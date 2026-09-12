package guimodel

import (
	"github.com/otuschhoff/tblx/internal/deptest"
	"testing"
)

func TestDependencies(t *testing.T) { deptest.AssertExternalImports(t) }
