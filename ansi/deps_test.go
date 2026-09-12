package ansi

import (
	"github.com/otuschhoff/tabular/internal/deptest"
	"testing"
)

func TestDependencies(t *testing.T) { deptest.AssertExternalImports(t) }
