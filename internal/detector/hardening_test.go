package detector

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const hardeningNote = " found code level signal only, not proof of runtime protection"

func TestHardeningDetector_Detect(t *testing.T) {
	tests := []struct {
		name      string
		files     map[string]string // path -> file content
		wantDescs []string
	}{
		{
			"helmet in package.json",
			map[string]string{"package.json": `{"dependencies": {"helmet": "^7.0.0"}}`},
			[]string{`security headers middleware (Node) ("helmet")` + hardeningNote},
		},
		{
			"no hardening libs",
			map[string]string{"go.mod": "require github.com/gin-gonic/gin v1.9.0"},
			nil,
		},
		{
			"wrong filename skipped",
			map[string]string{"app.go": "import helmet"},
			nil,
		},
		{
			// current behavior: "validator" is a substring of "hibernate-validator", so both keys match
			"hibernate-validator also matches validator",
			map[string]string{"pom.xml": "<artifactId>hibernate-validator</artifactId>"},
			[]string{
				`input validation library (Java) ("hibernate-validator")` + hardeningNote,
				`input validation library (Go) ("validator")` + hardeningNote,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths := writeFiles(t, tc.files)
			got := hardeningDetector{}.Detect(paths)

			var gotDescs []string
			for _, e := range got {
				assert.Equal(t, "low", e.Confidence)
				assert.Equal(t, "hardening", e.Category)
				gotDescs = append(gotDescs, e.Description)
			}
			assert.ElementsMatch(t, tc.wantDescs, gotDescs)
		})
	}
}

func TestHardeningDetector_UnreadableFile(t *testing.T) {
	// right filename, but the file doesn't exist -> ReadFile errors -> skipped
	got := hardeningDetector{}.Detect([]string{"does/not/exist/package.json"})
	assert.Empty(t, got)
}