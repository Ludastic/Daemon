package registration

import (
	"context"

	"workstation-agent/internal/inventory"
	"workstation-agent/internal/model"
)

const agentVersion = "0.1.0"

func AgentVersion() string {
	return agentVersion
}

func BuildRequest(ctx context.Context, agentID, registrationToken string) model.RegisterRequest {
	data := inventory.Collect(ctx)

	return model.RegisterRequest{
		AgentID:           agentID,
		RegistrationToken: registrationToken,
		Hostname:          stringValue(data["hostname"]),
		FQDN:              stringValue(data["fqdn"]),
		OSName:            stringValue(data["os_name"]),
		OSVersion:         stringValue(data["os_version"]),
		KernelVersion:     stringValue(data["kernel_version"]),
		Architecture:      stringValue(data["architecture"]),
		IPAddresses:       stringSliceValue(data["ip_addresses"]),
		AgentVersion:      agentVersion,
	}
}

func stringValue(v any) string {
	s, _ := v.(string)
	return s
}

func stringSliceValue(v any) []string {
	items, _ := v.([]string)
	return items
}
