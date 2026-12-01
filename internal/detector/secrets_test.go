package detector

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSecretsDetector_Detect(t *testing.T) {
	tests := []struct {
		name           string
		files          map[string]string
		wantCount      int
		wantLine       int
		wantConfidence string
	}{
		{"aws key", map[string]string{"config.go": `key := "AKIAIOSFODNN7EXAMPLE"`}, 1, 1, "low"},
		{"stripe key", map[string]string{"pay.go": `k := "sk_live_abcdefghij1234567890"`}, 1, 1, "low"},
		{"generic api key", map[string]string{"app.py": `api_key = "abcd1234efgh5678"`}, 1, 1, "low"},
		{"secret on line 3", map[string]string{"app.go": "a\nb\nsecret = \"abcd1234efgh5678\""}, 1, 3, "low"},
		{"clean file", map[string]string{"main.go": "package main"}, 0, 0, ""},
		{"key too short", map[string]string{"app.go": `token = "short"`}, 0, 0, ""},
		{"no extension skipped", map[string]string{"Makefile": `token = "abcd1234efgh5678"`}, 0, 0, ""},
		{"env example", map[string]string{".env.example": "API_KEY="}, 1, 0, "high"},
		{"env not in git", map[string]string{".env": "API_KEY=abc"}, 0, 0, ""},
	}
	for _,tc:= range tests{
		t.Run(tc.name,func(t *testing.T) {
			paths:=writeFiles(t,tc.files)
			got:=SecretsDetector{}.Detect(paths)
			assert.Len(t,got,tc.wantCount)
			if tc.wantCount>0{
				assert.Equal(t,tc.wantLine,got[0].Line)
				assert.Equal(t,tc.wantConfidence,got[0].Confidence)
			}
		})
	}
}
	func TestSecretsDetector_NoFiles(t *testing.T) {
	assert.Empty(t, SecretsDetector{}.Detect(nil))
}

func TestSecretsDetector_NameAndCategory(t *testing.T) {
	d := SecretsDetector{}
	assert.Equal(t, "secrets", d.Category())
	assert.NotEmpty(t, d.Name())
}