package detector

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllDetectors(t *testing.T) {
	all := AllDetectors()

	assert.Len(t, all, 8)

	seen := map[string]bool{}
	for _, d := range all {
		assert.False(t, seen[d.Category()], "duplicate category %q", d.Category())
		seen[d.Category()] = true
	}
}