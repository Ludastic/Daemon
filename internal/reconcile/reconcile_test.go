package reconcile

import (
	"testing"

	"workstation-agent/internal/model"
)

func TestVariablesHashStable(t *testing.T) {
	a := map[string]any{"b": "2", "a": "1"}
	b := map[string]any{"a": "1", "b": "2"}

	if VariablesHash(a) != VariablesHash(b) {
		t.Fatalf("expected stable hash for equivalent maps")
	}
}

func TestPlanOnlyChangedResources(t *testing.T) {
	desired := model.DesiredState{
		Resources: []model.DesiredResource{
			{
				ResourceID:     "res-1",
				Type:           "ansible_playbook",
				ExecutionOrder: 20,
				Artifact: model.ArtifactRef{
					ArtifactID: "art-1",
					PlaybookID: "pb-1",
					Version:    "1.0.0",
					Checksum:   "sha256:one",
				},
				Variables: map[string]any{"timezone": "UTC"},
			},
			{
				ResourceID:     "res-2",
				Type:           "ansible_playbook",
				ExecutionOrder: 10,
				Artifact: model.ArtifactRef{
					ArtifactID: "art-2",
					PlaybookID: "pb-2",
					Version:    "2.0.0",
					Checksum:   "sha256:two",
				},
				Variables: map[string]any{"lang": "en"},
			},
		},
	}

	state := model.ExecutionState{
		Resources: map[string]model.ResourceExecutionState{
			"res-1": {
				ArtifactID:      "art-1",
				PlaybookID:      "pb-1",
				PlaybookVersion: "1.0.0",
				Checksum:        "sha256:one",
				VariablesHash:   VariablesHash(map[string]any{"timezone": "UTC"}),
				Status:          "success",
			},
		},
	}

	actions := Plan(desired, state)
	if len(actions) != 1 {
		t.Fatalf("expected 1 action, got %d", len(actions))
	}
	if actions[0].Resource.ResourceID != "res-2" {
		t.Fatalf("expected res-2, got %s", actions[0].Resource.ResourceID)
	}
}
