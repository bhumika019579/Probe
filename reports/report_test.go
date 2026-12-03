package reports

import (
	"testing"
	"time"

	"github.com/bhumika019579/probe/controls"
	"github.com/bhumika019579/probe/internal/detector"
	"github.com/stretchr/testify/assert"
)

func TestBuild_Summary(t *testing.T) {
	tests := []struct {
		name     string
		statuses []string
		want     Summary
	}{
		{"counts each status", []string{"found", "found", "partial", "gap"}, Summary{Found: 2, Partial: 1, Gap: 1}},
		{"unknown status is not counted", []string{"weird"}, Summary{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var results []controls.ControlResult
			for _, s := range tc.statuses {
				results = append(results, controls.ControlResult{Status: s})
			}

			got := Build("repo", results)

			assert.Equal(t, tc.want, got.Summary)
		})
	}
}

func TestBuild_ControlsAndEvidence(t *testing.T) {
	ev := detector.Evidence{File: "a.go", Line: 3, Description: "found"}
	results := []controls.ControlResult{
		{ControlID: "C1", Domain: "Access", Name: "Authentication", Status: "found",
			Evidence: []detector.Evidence{ev}, Description: "d1"},
		{ControlID: "C2", Domain: "Docs", Name: "Documentation", Status: "gap", Description: "d2"},
	}

	got := Build("repo", results)

	want := []ControlOutput{
		{ControlID: "C1", Domain: "Access", Name: "Authentication", Status: "found",
			Evidence:    []controls.EvidenceItem{{Evidence: ev, EvidenceID: controls.EvidenceID("C1", ev)}},
			Description: "d1"},
		{ControlID: "C2", Domain: "Docs", Name: "Documentation", Status: "gap", Description: "d2"},
	}
	assert.Equal(t, want, got.Controls)
}

func TestBuild_TargetAndTime(t *testing.T) {
	got := Build("./myrepo", nil)

	assert.Equal(t, "./myrepo", got.Target)
	assert.WithinDuration(t, time.Now(), got.ScannedAt, time.Second)
}