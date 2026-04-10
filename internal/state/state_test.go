package state

import (
	"path/filepath"
	"testing"

	"workstation-agent/internal/model"
)

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)

	input := model.ExecutionState{
		HostID: "host-1",
		Registration: model.RegistrationState{
			AgentID:    "agent-1",
			HostID:     "host-1",
			AgentToken: "token",
		},
		Resources: map[string]model.ResourceExecutionState{
			"res-1": {
				ArtifactID:      "artifact-1",
				PlaybookID:      "playbook-1",
				PlaybookVersion: "1.0.0",
				Checksum:        "sha256:test",
				VariablesHash:   "sha256:vars",
				Status:          "success",
			},
		},
	}

	if err := store.Save(input); err != nil {
		t.Fatalf("save state: %v", err)
	}

	output, err := store.Load()
	if err != nil {
		t.Fatalf("load state: %v", err)
	}

	if output.SchemaVersion != currentSchemaVersion {
		t.Fatalf("unexpected schema version: %d", output.SchemaVersion)
	}
	if output.HostID != input.HostID {
		t.Fatalf("unexpected host id: %s", output.HostID)
	}
	if _, err := filepath.Abs(filepath.Join(dir, "state.json")); err != nil {
		t.Fatalf("state file path invalid: %v", err)
	}
	if output.Resources["res-1"].Checksum != "sha256:test" {
		t.Fatalf("unexpected checksum after round trip")
	}
}
