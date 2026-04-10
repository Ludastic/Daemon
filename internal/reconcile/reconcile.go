package reconcile

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"

	"workstation-agent/internal/model"
)

type Action struct {
	Resource      model.DesiredResource
	VariablesHash string
	Reason        string
}

func Plan(desired model.DesiredState, current model.ExecutionState) []Action {
	actions := make([]Action, 0, len(desired.Resources))

	for _, resource := range desired.Resources {
		if resource.Type != "ansible_playbook" {
			continue
		}

		varHash := VariablesHash(resource.Variables)
		prev, found := current.Resources[resource.ResourceID]
		if !found {
			actions = append(actions, Action{Resource: resource, VariablesHash: varHash, Reason: "resource_not_applied"})
			continue
		}

		switch {
		case prev.ArtifactID != resource.Artifact.ArtifactID:
			actions = append(actions, Action{Resource: resource, VariablesHash: varHash, Reason: "artifact_changed"})
		case prev.PlaybookVersion != resource.Artifact.Version:
			actions = append(actions, Action{Resource: resource, VariablesHash: varHash, Reason: "version_changed"})
		case prev.Checksum != resource.Artifact.Checksum:
			actions = append(actions, Action{Resource: resource, VariablesHash: varHash, Reason: "checksum_changed"})
		case prev.VariablesHash != varHash:
			actions = append(actions, Action{Resource: resource, VariablesHash: varHash, Reason: "variables_changed"})
		case prev.Status != "success":
			actions = append(actions, Action{Resource: resource, VariablesHash: varHash, Reason: "last_status_not_success"})
		}
	}

	sort.Slice(actions, func(i, j int) bool {
		if actions[i].Resource.ExecutionOrder == actions[j].Resource.ExecutionOrder {
			return actions[i].Resource.ResourceID < actions[j].Resource.ResourceID
		}
		return actions[i].Resource.ExecutionOrder < actions[j].Resource.ExecutionOrder
	})

	return actions
}

func VariablesHash(variables map[string]any) string {
	if variables == nil {
		variables = map[string]any{}
	}
	payload, _ := json.Marshal(variables)
	sum := sha256.Sum256(payload)
	return "sha256:" + hex.EncodeToString(sum[:])
}
