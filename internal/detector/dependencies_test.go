package detector

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func depEv(path, desc string) Evidence {
	return Evidence{
		File:        path,
		Description: desc + " found, dependencies are pinned",
		Confidence:  "high",
		Category:    "dependencies",
	}
}

func TestDependenciesDetector_Detect(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []Evidence
	}{
		// yes: one row per entry in lockFiles
		{"go.sum", []string{"go.sum"}, []Evidence{depEv("go.sum", "Go module checksums")}},
		{"package-lock.json", []string{"package-lock.json"}, []Evidence{depEv("package-lock.json", "npm lockfile")}},
		{"yarn.lock", []string{"yarn.lock"}, []Evidence{depEv("yarn.lock", "Yarn lockfile")}},
		{"requirements.txt", []string{"requirements.txt"}, []Evidence{depEv("requirements.txt", "Python pip requirements")}},
		{"poetry.lock", []string{"poetry.lock"}, []Evidence{depEv("poetry.lock", "Python Poetry lockfile")}},
		{"pom.xml", []string{"pom.xml"}, []Evidence{depEv("pom.xml", "Java Maven config")}},

		// no
		{"package.json is not a lockfile", []string{"package.json"}, nil},
		{"unrelated and near-miss names", []string{"main.go", "go.sum.bak"}, nil},

		// edge
		{"matches by base name in a subfolder", []string{"services/api/go.sum"}, []Evidence{depEv("services/api/go.sum", "Go module checksums")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, dependenciesDetector{}.Detect(tt.files))
		})
	}
}