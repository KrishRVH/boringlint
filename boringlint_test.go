package boringlint_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/KrishRVH/boringlint"
)

func TestNoIterator(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), boringlint.NoIterator,
		"iteratorboundary", "iteratorsignature", "rangefunc", "typeset")
}

func TestNoGenericMethod(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), boringlint.NoGenericMethod,
		"genericmethod", "genericmethod/dependency")
}
