package detector

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// acDesc builds the expected description for a keyword match.
// The format mirrors access_control.go.
func acDesc(keyword string) string {
	return accessControlKeywords[keyword] + ` ("` + keyword + `")`
}

// acWant is the comparable subset of Evidence. File is just the base name,
// because the full path is a random temp dir.
type acWant struct {
	File       string
	Line       int
	Desc       string
	Confidence string
}

const codeownersDesc = "CODEOWNERS file present — ownership/access boundaries defined"

func TestAccessControlDetector_Detect(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []acWant
	}{
		{
			// literal description on purpose: pins the exact format independently of acDesc
			"isAdmin in go file",
			map[string]string{"main.go": "if isAdmin(user) {}"},
			[]acWant{{"main.go", 1, `admin-check logic found ("isAdmin")`, "low"}},
		},
		{
			"line number is 1-based",
			map[string]string{"main.go": "package main\n\nfunc f() { hasRole(u) }"},
			[]acWant{{"main.go", 3, acDesc("hasRole"), "low"}},
		},
		{
			"two keywords on one line",
			map[string]string{"main.go": "if isAdmin(u) && hasPermission(u) {}"},
			[]acWant{
				{"main.go", 1, acDesc("isAdmin"), "low"},
				{"main.go", 1, acDesc("hasPermission"), "low"},
			},
		},
		{
			"same keyword on two lines",
			map[string]string{"main.go": "isAdmin(a)\nisAdmin(b)"},
			[]acWant{
				{"main.go", 1, acDesc("isAdmin"), "low"},
				{"main.go", 2, acDesc("isAdmin"), "low"},
			},
		},
		{
			"same keyword twice on one line counts once",
			map[string]string{"main.go": "isAdmin(a) || isAdmin(b)"},
			[]acWant{{"main.go", 1, acDesc("isAdmin"), "low"}},
		},
		{
			"python file",
			map[string]string{"auth.py": "# RBAC check here"},
			[]acWant{{"auth.py", 1, acDesc("RBAC"), "low"}},
		},
		{
			"keyword as substring",
			map[string]string{"app.js": "router.use(RequireAuthV2())"},
			[]acWant{{"app.js", 1, acDesc("RequireAuth"), "low"}},
		},
		{
			"CODEOWNERS file",
			map[string]string{"CODEOWNERS": "* @team"},
			[]acWant{{"CODEOWNERS", 0, codeownersDesc, "high"}},
		},
		{
			"CODEOWNERS in .github folder",
			map[string]string{".github/CODEOWNERS": "* @team"},
			[]acWant{{"CODEOWNERS", 0, codeownersDesc, "high"}},
		},
		{
			"CODEOWNERS content is not scanned for keywords",
			map[string]string{"CODEOWNERS": "isAdmin"},
			[]acWant{{"CODEOWNERS", 0, codeownersDesc, "high"}},
		},
		{
			"wrong extension skipped",
			map[string]string{"notes.md": "isAdmin hasRole"},
			nil,
		},
		{
			"CODEOWNERS.md is not CODEOWNERS",
			map[string]string{"CODEOWNERS.md": "* @team"},
			nil,
		},
		{
			"match is case sensitive",
			map[string]string{"main.go": "isadmin(u) ISADMIN(u)"},
			nil,
		},
		{
			"no keywords",
			map[string]string{"main.go": "package main"},
			nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths := writeFiles(t, tc.files)
			got := accessControlDetector{}.Detect(paths)

			var gotWant []acWant
			for _, e := range got {
				assert.Equal(t, "access_control", e.Category)
				gotWant = append(gotWant, acWant{
					File:       filepath.Base(e.File),
					Line:       e.Line,
					Desc:       e.Description,
					Confidence: e.Confidence,
				})
			}
			assert.ElementsMatch(t, tc.want, gotWant)
		})
	}
}

func TestAccessControlDetector_NoFiles(t *testing.T) {
	assert.Empty(t, accessControlDetector{}.Detect(nil))
}

func TestAccessControlDetector_UnreadableFile(t *testing.T) {
	// right extension, but the file doesn't exist -> ReadFile errors -> skipped
	got := accessControlDetector{}.Detect([]string{"does/not/exist/main.go"})
	assert.Empty(t, got)
}

func TestAccessControlDetector_NameAndCategory(t *testing.T) {
	d := accessControlDetector{}
	assert.Equal(t, "access control", d.Category())
	assert.NotEmpty(t, d.Name())
}