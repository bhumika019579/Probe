package detector

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func authDesc(lib string) string {
	return authLibraries[lib] + ` ("` + lib + `") found in dependencies`
}

func TestAuthDetector_Detect(t *testing.T) {
	tests := []struct {
		name      string
		files     map[string]string
		wantDescs []string
	}{
		{
			"bcrypt in go.mod",
			map[string]string{"go.mod": "require golang.org/x/crypto/bcrypt"},
			[]string{`Password hashing library ("bcrypt") found in dependencies`},
		},
		{
			"no auth libs",
			map[string]string{"go.mod": "require github.com/gin-gonic/gin"},
			nil,
		},
		{
			"uppercase PyJWT is lowercased",
			map[string]string{"package.json": `{"dependencies": {"PyJWT": "1.0"}}`},
			[]string{authDesc("pyjwt")},
		},
		{
			"wrong filename skipped",
			map[string]string{"app.go": "import bcrypt"},
			nil,
		},
		{
			"oauth2 also matches oauth",
			map[string]string{"go.mod": "require golang.org/x/oauth2 v0.1.0"},
			[]string{authDesc("golang.org/x/oauth2"), authDesc("oauth")},
		},
		{
			"two libs in one file",
			map[string]string{"go.mod": "require (\n\tgithub.com/golang-jwt/jwt v3.2.0\n\tgolang.org/x/crypto/bcrypt v0.1.0\n)"},
			[]string{authDesc("golang-jwt"), authDesc("bcrypt")},
		},
		{
			"two dependency files",
			map[string]string{
				"go.mod":       "require golang.org/x/crypto/bcrypt",
				"package.json": `{"passport": "1.0"}`,
			},
			[]string{authDesc("bcrypt"), authDesc("passport")},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			paths := writeFiles(t, tc.files)
			got := authDetector{}.Detect(paths)

			var gotDescs []string
			for _, e := range got {
				assert.Equal(t, "high", e.Confidence)
				assert.Equal(t, "authentication", e.Category)
				gotDescs = append(gotDescs, e.Description)
			}
			assert.ElementsMatch(t, tc.wantDescs, gotDescs)
		})
	}
}

func TestAuthDetector_NoFiles(t *testing.T) {
	assert.Empty(t, authDetector{}.Detect(nil))
}

func TestAuthDetector_UnreadableFile(t *testing.T) {
	// right filename, but the file doesn't exist -> ReadFile errors -> skipped
	got := authDetector{}.Detect([]string{"does/not/exist/go.mod"})
	assert.Empty(t, got)
}

func TestAuthDetector_NameAndCategory(t *testing.T) {
	d := authDetector{}
	assert.Equal(t, "authentication", d.Category())
	assert.NotEmpty(t, d.Name())
}