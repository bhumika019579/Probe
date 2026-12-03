package reports

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToJson(t *testing.T) {
	r := Report{
		Target:   "./myrepo",
		Controls: []ControlOutput{{ControlID: "C1", Status: "found"}},
		Summary:  Summary{Found: 1},
	}

	data, err := ToJson(r)
	require.NoError(t, err)

	var got map[string]any // like JSON.parse in Node
	require.NoError(t, json.Unmarshal(data, &got))

	assert.Equal(t, "./myrepo", got["target"])
	assert.Contains(t, got, "scanned_at")
	assert.Equal(t, float64(1), got["summary"].(map[string]any)["found"])
	assert.Equal(t, "C1", got["controls"].([]any)[0].(map[string]any)["control_id"])
}

func TestWriteJson(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")

	err := WriteJson(Report{Target: "./myrepo"}, path)
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(data, &got))
	assert.Equal(t, "./myrepo", got["target"])
}

func TestWriteJson_BadPath(t *testing.T) {
	// the folder doesn't exist, and os.WriteFile doesn't create folders
	path := filepath.Join(t.TempDir(), "missing-folder", "report.json")

	err := WriteJson(Report{}, path)

	assert.ErrorContains(t, err, "writing json to")
}