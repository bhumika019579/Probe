package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bhumika019579/probe/reports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runProbe runs the real CLI: go run . <args>
func runProbe(t *testing.T, args ...string) (string, error) {
	t.Helper()
	if testing.Short() {
		t.Skip("end-to-end test skipped with -short")
	}
	out, err := exec.Command("go", append([]string{"run", "."}, args...)...).CombinedOutput()
	return string(out), err
}

// makeRepo creates the given files (path -> content) in a temp folder.
func makeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for path, content := range files {
		full := filepath.Join(root, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
	}
	return root
}

func readReport(t *testing.T, path string) reports.Report {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var rep reports.Report
	require.NoError(t, json.Unmarshal(data, &rep))
	return rep
}

func TestScan_EndToEnd(t *testing.T) {
	repo := makeRepo(t, map[string]string{
		"README.md":                 "# demo",
		"go.sum":                    "x",
		"go.mod":                    "require github.com/golang-jwt/jwt/v5 v5.0.0",
		"main_test.go":              "package main",
		".github/workflows/ci.yml":  "run: go test ./...",
		"node_modules/pkg/README.md": "# must be ignored",
	})
	jsonPath := filepath.Join(t.TempDir(), "report.json")

	out, err := runProbe(t, "scan", repo, "--json", jsonPath)

	require.NoError(t, err, out)
	assert.Contains(t, out, "Summary:")

	rep := readReport(t, jsonPath)
	assert.Equal(t, repo, rep.Target)
	assert.Equal(t, len(rep.Controls), rep.Summary.Found+rep.Summary.Partial+rep.Summary.Gap)

	var files []string
	for _, c := range rep.Controls {
		for _, e := range c.Evidence {
			files = append(files, filepath.ToSlash(e.File))
		}
	}

	for _, suffix := range []string{"/README.md", "/go.sum", "/main_test.go", "/.github/workflows/ci.yml"} {
		found := false
		for _, f := range files {
			if strings.HasSuffix(f, suffix) {
				found = true
			}
		}
		assert.True(t, found, "no evidence for %s reached the report", suffix)
	}
	for _, f := range files {
		assert.NotContains(t, f, "node_modules")
	}
}

func TestScan_EmptyRepoIsAllGaps(t *testing.T) {
	repo := t.TempDir()
	jsonPath := filepath.Join(t.TempDir(), "report.json")

	out, err := runProbe(t, "scan", repo, "--json", jsonPath)

	require.NoError(t, err, out)
	rep := readReport(t, jsonPath)
	assert.NotEmpty(t, rep.Controls)
	assert.Equal(t, 0, rep.Summary.Found)
	assert.Equal(t, 0, rep.Summary.Partial)
	assert.Equal(t, len(rep.Controls), rep.Summary.Gap)
}

func TestScan_BadTarget(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")

	out, err := runProbe(t, "scan", missing)

	assert.Error(t, err)
	assert.Contains(t, out, "walking")
}