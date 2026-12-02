package detector

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDocsDetector_Detect(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string // expected descriptions
	}{
		// yes: one row per key in docFiles
		{"SECURITY.md", []string{"SECURITY.md"}, []string{"security policy documentation found"}},
		{"README.md", []string{"README.md"}, []string{"contains crucial information about project found"}},
		{"CONTRIBUTING.md", []string{"CONTRIBUTING.md"}, []string{"contribution guidelines found"}},
		{"LICENSE", []string{"LICENSE"}, []string{"license file found"}},
		{"LICENSE.md", []string{"LICENSE.md"}, []string{"license file found"}},
		{"LICENSE.txt", []string{"LICENSE.txt"}, []string{"license file found"}},

		// no
		{"unrelated and wrong-case names", []string{"main.go", "readme.md"}, nil},

		// edge
		{"matches by base name in a subfolder", []string{"docs/SECURITY.md"}, []string{"security policy documentation found"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := docsDetector{}.Detect(tc.files)

			var gotDescs []string
			for _, e := range got {
				assert.Equal(t, "high", e.Confidence)
				assert.Equal(t, "docs", e.Category)
				gotDescs = append(gotDescs, e.Description)
			}
			assert.Equal(t, tc.want, gotDescs)
		})
	}
}