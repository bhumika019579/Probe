package walker

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWalk(t *testing.T) {
	tests := []struct {
		name  string
		files []string 
		want  []string 
	}{
		{
			"collects files in nested folders",
			[]string{"main.go", "src/app.go"},
			[]string{"main.go", "src/app.go"},
		},
		{
			"skips ignored folders",
			[]string{"main.go", "node_modules/lib/index.js", ".git/config"},
			[]string{"main.go"},
		},
		{
			"skips ignored folders at any depth",
			[]string{"src/app.go", "src/node_modules/pkg.js"},
			[]string{"src/app.go"},
		},
		{
			"a file named like an ignored folder is kept",
			[]string{"build"},
			[]string{"build"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, f := range tc.files {
				full := filepath.Join(root, f)
				assert.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
				assert.NoError(t, os.WriteFile(full, []byte("x"), 0o644))
			}

			var want []string
			for _, f := range tc.want {
				want = append(want, filepath.Join(root, f))
			}

			got, err := Walk(root)

			assert.NoError(t, err)
			assert.ElementsMatch(t, want, got)
		})
	}
}

func TestWalk_MissingRoot(t *testing.T) {
	got, err := Walk(filepath.Join(t.TempDir(), "does-not-exist"))

	assert.Error(t, err)
	assert.Empty(t, got)
}