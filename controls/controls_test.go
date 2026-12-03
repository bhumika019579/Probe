package controls

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadControls_RealFile(t *testing.T) {
	got, err := LoadControls()

	assert.NoError(t, err)
	assert.NotEmpty(t, got)
}

func TestLoadControls_Valid(t *testing.T) {
	orig := controlsYAML
	t.Cleanup(func() { controlsYAML = orig })
	controlsYAML = []byte(`
controls:
  - id: C1
    domain: Access
    name: Authentication
    detector: auth
    description: d1
  - id: C2
    domain: Docs
    name: Documentation
    detector: docs
    description: d2
`)

	got, err := LoadControls()

	require.NoError(t, err)
	assert.Equal(t, []Control{
		{ID: "C1", Domain: "Access", Name: "Authentication", Detector: "auth", Description: "d1"},
		{ID: "C2", Domain: "Docs", Name: "Documentation", Detector: "docs", Description: "d2"},
	}, got)
}

func TestLoadControls_Errors(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr string
	}{
		{"invalid yaml", "controls: [", "parsing controls file"},
		{"no controls", "controls: []", "no controls found"},
		{"missing id", "controls:\n  - detector: auth", "control missing id"},
		{"duplicate id", "controls:\n  - id: C1\n    detector: auth\n  - id: C1\n    detector: docs", "duplicate control ID C1"},
		{"missing detector", "controls:\n  - id: C1", "control C1 missing detector key"},
		{"detector used by two controls", "controls:\n  - id: C1\n    detector: auth\n  - id: C2\n    detector: auth", "mapped to more than one control"},
	}

	orig := controlsYAML
	t.Cleanup(func() { controlsYAML = orig })

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			controlsYAML = []byte(tc.yaml)

			_, err := LoadControls()

			assert.ErrorContains(t, err, tc.wantErr)
		})
	}
}