package controls

import (
	"testing"

	"github.com/bhumika019579/probe/internal/detector"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapEvidence_Status(t *testing.T) {
	someEvidence := []detector.Evidence{{File: "a.go", Description: "found"}}

	tests := []struct {
		name            string
		controlDetector string
		evidence        map[string][]detector.Evidence
		want            string
	}{
		{"evidence found", "auth", map[string][]detector.Evidence{"auth": someEvidence}, "found"},
		{"no evidence", "auth", map[string][]detector.Evidence{}, "gap"},
		{"evidence belongs to another detector", "auth", map[string][]detector.Evidence{"docs": someEvidence}, "gap"},
		{"hardening with evidence is partial", "hardening", map[string][]detector.Evidence{"hardening": someEvidence}, "partial"},
		{"hardening without evidence is a gap", "hardening", map[string][]detector.Evidence{}, "gap"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MapEvidence(tc.evidence, []Control{{ID: "C1", Detector: tc.controlDetector}})

			require.Len(t, got, 1)
			assert.Equal(t, tc.want, got[0].Status)
		})
	}
}

func TestMapEvidence_CopiesFieldsInOrder(t *testing.T) {
	ev := []detector.Evidence{{File: "a.go", Description: "found"}}
	defs := []Control{
		{ID: "C1", Domain: "Access", Name: "Authentication", Detector: "auth", Description: "d1"},
		{ID: "C2", Domain: "Docs", Name: "Documentation", Detector: "docs", Description: "d2"},
	}

	got := MapEvidence(map[string][]detector.Evidence{"auth": ev}, defs)

	want := []ControlResult{
		{ControlID: "C1", Domain: "Access", Name: "Authentication", Status: "found", Evidence: ev, Description: "d1"},
		{ControlID: "C2", Domain: "Docs", Name: "Documentation", Status: "gap", Description: "d2"},
	}
	assert.Equal(t, want, got)
}

func TestEvidenceID(t *testing.T) {
	e := detector.Evidence{File: "a.go", Line: 3, Description: "found"}
	id := EvidenceID("C1", e)

	assert.Len(t, id, 12)
	assert.Equal(t, id, EvidenceID("C1", e), "same input must give the same id")

	// changing any one of the four hashed values must change the id
	assert.NotEqual(t, id, EvidenceID("C2", e))

	other := e
	other.File = "b.go"
	assert.NotEqual(t, id, EvidenceID("C1", other))

	other = e
	other.Line = 4
	assert.NotEqual(t, id, EvidenceID("C1", other))

	other = e
	other.Description = "different"
	assert.NotEqual(t, id, EvidenceID("C1", other))
}