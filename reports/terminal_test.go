package reports

import (
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
)

func TestStatusLabel(t *testing.T) {
	// turn colors off so we compare plain text
	orig := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = orig })

	tests := []struct {
		name   string
		status string
		want   string
	}{
		{"found", "found", "FOUND"},
		{"partial", "partial", "PARTIAL"},
		{"gap", "gap", "GAP"},
		{"unknown status is returned as is", "weird", "weird"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, statusLabel(tc.status))
		})
	}
}