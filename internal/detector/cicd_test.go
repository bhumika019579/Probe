package detector

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCICDDetector_Detect(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string // path -> file content
		wantDesc string
		wantConf string // empty means no evidence expected
	}{
		{"workflow with test step", map[string]string{".github/workflows/ci.yml": "run: go test ./..."},
			"GitHub Actions workflow found, appears to run a test step", "high"},
		{"workflow without test step", map[string]string{".github/workflows/build.yml": "run: go build ./..."},
			"Github Actions Workflow Found", "medium"},
		{".yaml extension", map[string]string{".github/workflows/ci.yaml": "run: go test ./..."},
			"GitHub Actions workflow found, appears to run a test step", "high"},
		{"txt file in workflows dir", map[string]string{".github/workflows/notes.txt": "go test"}, "", ""},
		{"yml outside workflows dir", map[string]string{"ci.yml": "go test"}, "", ""},
		{"Jenkinsfile", map[string]string{"Jenkinsfile": "pipeline {}"},
			"Jenkinsfile CI/CD configuration found", "high"},
		{"gitlab ci", map[string]string{".gitlab-ci.yml": "stages: [test]"},
			".gitlab-ci.yml CI/CD configuration found", "high"},
		{"PR template", map[string]string{".github/PULL_REQUEST_TEMPLATE.md": "## Summary"},
			"pull request template found — indicates a defined review process", "high"},
		// current behavior: "latest" contains "test", so this counts as a test step
		{"ubuntu-latest false positive", map[string]string{".github/workflows/build.yml": "runs-on: ubuntu-latest"},
			"GitHub Actions workflow found, appears to run a test step", "high"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths := writeFiles(t, tt.files)
			got := cicdDetector{}.Detect(paths)

			if tt.wantConf == "" {
				assert.Empty(t, got)
				return
			}
			assert.Len(t, got, 1)
			assert.Equal(t, tt.wantDesc, got[0].Description)
			assert.Equal(t, tt.wantConf, got[0].Confidence)
		})
	}
}