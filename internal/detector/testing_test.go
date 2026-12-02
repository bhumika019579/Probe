package detector

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTestingDetector_Patterns(t *testing.T) {
	tests := []struct {
		name string
		file string
		want bool // true = detected as a test file
	}{
		// yes: one row per condition in the || chain
		{"go _test.go", "main_test.go", true},
		{"test_ prefix", "test_utils.py", true},
		{"python _test.py", "utils_test.py", true},
		{"js .test.js", "app.test.js", true},
		{"ts .test.ts", "app.test.ts", true},
		{"js .spec.js", "app.spec.js", true},
		{"ts .spec.ts", "app.spec.ts", true},
		{"java src/test/java folder", "src/test/java/AppTest.java", true},
		{"uppercase name is lowercased", "Main_Test.go", true},

		// no
		{"normal file", "main.go", false},
		{"test.go has no underscore", "test.go", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := testingDetector{}.Detect([]string{tc.file})

			if tc.want {
				assert.Len(t, got, 1)
			} else {
				assert.Empty(t, got)
			}
		})
	}
}

func TestTestingDetector_CountsFilesAndReportsFirst(t *testing.T) {
	files := []string{"a_test.go", "main.go", "b_test.go"}

	got := testingDetector{}.Detect(files)

	require.Len(t, got, 1)
	assert.Equal(t, "a_test.go", got[0].File)
	assert.Equal(t, "found 2 test file(s), e.g. a_test.go", got[0].Description)
	assert.Equal(t, "medium", got[0].Confidence)
	assert.Equal(t, "testing", got[0].Category)
}