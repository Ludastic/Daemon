package model

import "time"

type RegisterRequest struct {
	AgentID           string   `json:"agent_id"`
	RegistrationToken string   `json:"registration_token"`
	Hostname          string   `json:"hostname"`
	FQDN              string   `json:"fqdn"`
	OSName            string   `json:"os_name"`
	OSVersion         string   `json:"os_version"`
	KernelVersion     string   `json:"kernel_version"`
	Architecture      string   `json:"architecture"`
	IPAddresses       []string `json:"ip_addresses"`
	AgentVersion      string   `json:"agent_version"`
}

type RegisterResponse struct {
	HostID              string    `json:"host_id"`
	AgentToken          string    `json:"agent_token"`
	PollIntervalSeconds int       `json:"poll_interval_seconds"`
	RegisteredAt        time.Time `json:"registered_at"`
}

type HeartbeatRequest struct {
	AgentVersion string `json:"agent_version"`
	Status       string `json:"status"`
}

type HeartbeatResponse struct {
	ServerTime          time.Time `json:"server_time"`
	PollIntervalSeconds int       `json:"poll_interval_seconds"`
}

type DesiredState struct {
	HostID      string            `json:"host_id"`
	Revision    int64             `json:"revision"`
	Checksum    string            `json:"checksum"`
	GeneratedAt time.Time         `json:"generated_at"`
	Resources   []DesiredResource `json:"resources"`
}

type DesiredResource struct {
	ResourceID     string         `json:"resource_id"`
	Type           string         `json:"type"`
	Name           string         `json:"name"`
	Artifact       ArtifactRef    `json:"artifact"`
	ExecutionOrder int            `json:"execution_order"`
	Variables      map[string]any `json:"variables"`
	TimeoutSeconds *int           `json:"timeout_seconds"`
	OnFailure      string         `json:"on_failure"`
}

type ArtifactRef struct {
	ArtifactID  string `json:"artifact_id"`
	PlaybookID  string `json:"playbook_id"`
	Version     string `json:"version"`
	Checksum    string `json:"checksum"`
	DownloadURL string `json:"download_url"`
}

type ArtifactMetadataResponse struct {
	ArtifactID  string `json:"artifact_id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Checksum    string `json:"checksum"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	DownloadURL string `json:"download_url"`
}

type ExecutionRunCreateRequest struct {
	StateRevision int64     `json:"state_revision"`
	StartedAt     time.Time `json:"started_at"`
}

type ExecutionRunCreateResponse struct {
	RunID    string `json:"run_id"`
	Accepted bool   `json:"accepted"`
}

type ExecutionEventItem struct {
	EventID    string     `json:"event_id,omitempty"`
	ResourceID string     `json:"resource_id"`
	ArtifactID string     `json:"artifact_id"`
	Status     string     `json:"status"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Message    string     `json:"message,omitempty"`
}

type ExecutionEventsRequest struct {
	ReportedAt time.Time            `json:"reported_at"`
	Items      []ExecutionEventItem `json:"items"`
}

type ExecutionEventsResponse struct {
	Accepted       bool `json:"accepted"`
	ProcessedItems int  `json:"processed_items"`
}

type InventoryResponse struct {
	Accepted        bool `json:"accepted"`
	SnapshotVersion int  `json:"snapshot_version"`
}

type RegistrationState struct {
	AgentID      string    `json:"agent_id"`
	HostID       string    `json:"host_id"`
	AgentToken   string    `json:"agent_token"`
	RegisteredAt time.Time `json:"registered_at"`
}

type ResourceExecutionState struct {
	ArtifactID      string    `json:"artifact_id"`
	PlaybookID      string    `json:"playbook_id"`
	PlaybookVersion string    `json:"playbook_version"`
	Checksum        string    `json:"checksum"`
	VariablesHash   string    `json:"variables_hash"`
	Status          string    `json:"status"`
	LastRunAt       time.Time `json:"last_run_at"`
	LastMessage     string    `json:"last_message,omitempty"`
}

type ExecutionState struct {
	SchemaVersion        int                               `json:"schema_version"`
	HostID               string                            `json:"host_id"`
	DesiredStateRevision int64                             `json:"desired_state_revision"`
	DesiredStateChecksum string                            `json:"desired_state_checksum"`
	Registration         RegistrationState                 `json:"registration"`
	PendingRunID         string                            `json:"pending_run_id,omitempty"`
	PendingEvents        []ExecutionEventItem              `json:"pending_events,omitempty"`
	Resources            map[string]ResourceExecutionState `json:"resources"`
}
