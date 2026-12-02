package detector

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	descWorkflowTest  = "GitHub Actions workflow found, appears to run a test step"
	descWorkflowPlain = "Github Actions Workflow Found"
	descPRTemplate    = "pull request template found — indicates a defined review process"
)

// cicdWant uses a relative path; the full temp path is resolved at runtime.
type cicdWant struct {
	file        string
	description string
	confidence  string
}

// pathFor finds the full path (returned by writeFiles) for a relative file.
func pathFor(t *testing.T, paths []string, rel string) string {
	t.Helper()
	for _, p := range paths {
		if strings.HasSuffix(filepath.ToSlash(p), "/"+rel) {
			return p
		}
	}
	t.Fatalf("no written path ends with %q", rel)
	return ""
}

func TestCICDDetector_Detect(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []cicdWant
	}{
		{
			name:  "workflow with test step -> high",
			files: map[string]string{".github/workflows/ci.yml": "run: go test ./..."},
			want:  []cicdWant{{".github/workflows/ci.yml", descWorkflowTest, "high"}},
		},
		{
			name:  "workflow without test step -> medium",
			files: map[string]string{".github/workflows/build.yml": "run: go build ./..."},
			want:  []cicdWant{{".github/workflows/build.yml", descWorkflowPlain, "medium"}},
		},
		{
			name:  ".yaml extension is accepted",
			files: map[string]string{".github/workflows/ci.yaml": "run: go test ./..."},
			want:  []cicdWant{{".github/workflows/ci.yaml", descWorkflowTest, "high"}},
		},
		{
			name:  "non-yaml file inside workflows dir is ignored",
			files: map[string]string{".github/workflows/notes.txt": "go test"},
			want:  nil,
		},
		{
			name:  "yml outside workflows dir is ignored",
			files: map[string]string{"ci.yml": "go test"},
			want:  nil,
		},
		{
			name:  "Jenkinsfile",
			files: map[string]string{"Jenkinsfile": "pipeline {}"},
			want:  []cicdWant{{"Jenkinsfile", "Jenkinsfile CI/CD configuration found", "high"}},
		},
		{
			name:  "Jenkinsfile in subfolder matches by base name",
			files: map[string]string{"services/api/Jenkinsfile": "pipeline {}"},
			want:  []cicdWant{{"services/api/Jenkinsfile", "Jenkinsfile CI/CD configuration found", "high"}},
		},
		{
			name:  ".gitlab-ci.yml",
			files: map[string]string{".gitlab-ci.yml": "stages: [test]"},
			want:  []cicdWant{{".gitlab-ci.yml", ".gitlab-ci.yml CI/CD configuration found", "high"}},
		},
		{
			name:  "PR template",
			files: map[string]string{".github/PULL_REQUEST_TEMPLATE.md": "## Summary"},
			want:  []cicdWant{{".github/PULL_REQUEST_TEMPLATE.md", descPRTemplate, "high"}},
		},
		{
			name:  "unrelated files produce nothing",
			files: map[string]string{"main.go": "package main", "README.md": "# hi"},
			want:  nil,
		},
		{
			name:  "'latest' counts as a test step (known false positive)",
			files: map[string]string{".github/workflows/build.yml": "runs-on: ubuntu-latest\nrun: go build"},
			want:  []cicdWant{{".github/workflows/build.yml", descWorkflowTest, "high"}},
		},
		{
			name:  "uppercase TEST is not detected",
			files: map[string]string{".github/workflows/ci.yml": "run: go TEST"},
			want:  []cicdWant{{".github/workflows/ci.yml", descWorkflowPlain, "medium"}},
		},
		{
			name: "mixed repo returns one evidence per CI file",
			files: map[string]string{
				".github/workflows/ci.yml":         "run: go test ./...",
				"Jenkinsfile":                      "pipeline {}",
				".github/PULL_REQUEST_TEMPLATE.md": "## Summary",
				"main.go":                          "package main",
			},
			want: []cicdWant{
				{".github/workflows/ci.yml", descWorkflowTest, "high"},
				{"Jenkinsfile", "Jenkinsfile CI/CD configuration found", "high"},
				{".github/PULL_REQUEST_TEMPLATE.md", descPRTemplate, "high"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths := writeFiles(t, tt.files)

			var want []Evidence
			for _, w := range tt.want {
				want = append(want, Evidence{
					File:        pathFor(t, paths, w.file),
					Description: w.description,
					Confidence:  w.confidence,
					Category:    "cicd",
				})
			}

			got := cicdDetector{}.Detect(paths)
			assert.ElementsMatch(t, want, got)
		})
	}
}

func TestCICDDetector_EmptyInput(t *testing.T) {
	assert.Empty(t, cicdDetector{}.Detect(nil))
}

// Characterization: if the workflow file can't be read, it still reports
// the workflow, just at medium confidence.
func TestCICDDetector_UnreadableWorkflow(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".github", "workflows", "ghost.yml")

	got := cicdDetector{}.Detect([]string{path})

	assert.Equal(t, []Evidence{{
		File:        path,
		Description: descWorkflowPlain,
		Confidence:  "medium",
		Category:    "cicd",
	}}, got)
}

func TestCICDDetector_Metadata(t *testing.T) {
	d := cicdDetector{}
	assert.Equal(t, "Change Management / CI-CD Detector", d.Name())
	assert.Equal(t, "cicd", d.Category())
}