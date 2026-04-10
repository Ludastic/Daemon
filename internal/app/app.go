package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"workstation-agent/internal/api"
	"workstation-agent/internal/config"
	"workstation-agent/internal/inventory"
	"workstation-agent/internal/model"
	"workstation-agent/internal/playbooks"
	"workstation-agent/internal/reconcile"
	"workstation-agent/internal/registration"
	"workstation-agent/internal/runner"
	"workstation-agent/internal/state"
)

func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	if err := os.MkdirAll(cfg.Agent.StateDir, 0o755); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}
	if err := os.MkdirAll(cfg.Agent.PlaybookCacheDir, 0o755); err != nil {
		return fmt.Errorf("create playbook cache dir: %w", err)
	}

	store := state.NewStore(cfg.Agent.StateDir)
	st, err := store.Load()
	if err != nil {
		return err
	}

	if st.Registration.AgentID == "" {
		st.Registration.AgentID = cfg.Agent.AgentID
	}
	if st.Registration.AgentID == "" {
		st.Registration.AgentID = newAgentID()
	}
	if err := store.Save(st); err != nil {
		return err
	}

	client, err := api.New(cfg, tokenFromState(cfg, st))
	if err != nil {
		return err
	}

	registrationRetry := time.Duration(cfg.Server.PollIntervalSeconds) * time.Second
	for {
		if err := ensureRegistered(ctx, client, cfg, &st, store, logger); err != nil {
			logger.Warn("registration attempt failed", "error", err)
			timer := time.NewTimer(registrationRetry)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil
			case <-timer.C:
				continue
			}
		}
		break
	}

	cache := playbooks.NewCache(cfg.Agent.PlaybookCacheDir)
	ansible := runner.New(cfg.Agent.AnsibleBinary, cfg.Agent.StateDir)
	pollInterval := time.Duration(cfg.Server.PollIntervalSeconds) * time.Second

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		if err := cycle(ctx, client, store, &st, cache, ansible, logger, &pollInterval); err != nil {
			logger.Warn("agent cycle failed", "error", err)
		}

		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}

func cycle(
	ctx context.Context,
	client *api.Client,
	store *state.Store,
	st *model.ExecutionState,
	cache *playbooks.Cache,
	ansible *runner.Runner,
	logger *slog.Logger,
	pollInterval *time.Duration,
) error {
	if len(st.PendingEvents) > 0 && st.PendingRunID != "" {
		if _, err := client.ReportExecutionEvents(ctx, st.PendingRunID, model.ExecutionEventsRequest{
			ReportedAt: time.Now().UTC(),
			Items:      st.PendingEvents,
		}); err != nil {
			return fmt.Errorf("flush pending execution events: %w", err)
		}
		st.PendingRunID = ""
		st.PendingEvents = nil
		if err := store.Save(*st); err != nil {
			return fmt.Errorf("persist cleared pending events: %w", err)
		}
	}

	hb, err := client.Heartbeat(ctx, model.HeartbeatRequest{
		AgentVersion: registration.AgentVersion(),
		Status:       "online",
	})
	if err != nil {
		return fmt.Errorf("heartbeat: %w", err)
	}
	if hb.PollIntervalSeconds > 0 {
		*pollInterval = time.Duration(hb.PollIntervalSeconds) * time.Second
	}

	if _, err := client.UpdateInventory(ctx, inventory.Collect(ctx)); err != nil {
		logger.Warn("inventory upload failed", "error", err)
	}

	desired, statusCode, err := client.DesiredState(ctx, st.DesiredStateChecksum)
	if err != nil {
		return fmt.Errorf("fetch desired state: %w", err)
	}
	if statusCode == 304 {
		logger.Debug("desired state unchanged")
		return nil
	}
	if desired.HostID != "" {
		st.HostID = desired.HostID
	}

	actions := reconcile.Plan(desired, *st)
	if len(actions) == 0 {
		st.DesiredStateRevision = desired.Revision
		st.DesiredStateChecksum = desired.Checksum
		return store.Save(*st)
	}

	run, err := client.CreateExecutionRun(ctx, model.ExecutionRunCreateRequest{
		StateRevision: desired.Revision,
		StartedAt:     time.Now().UTC(),
	})
	if err != nil {
		return fmt.Errorf("create execution run: %w", err)
	}

	events := make([]model.ExecutionEventItem, 0, len(actions))
	for _, action := range actions {
		resource := action.Resource
		startedAt := time.Now().UTC()

		logger.Info("applying resource",
			"resource_id", resource.ResourceID,
			"artifact_id", resource.Artifact.ArtifactID,
			"reason", action.Reason,
		)

		playbookPath, err := cache.Ensure(ctx, client, resource.Artifact)
		if err != nil {
			message := truncate(err.Error(), 2048)
			events = append(events, failedEvent(resource, startedAt, message))
			recordResourceState(st, resource, action.VariablesHash, "failed", message, time.Now().UTC())
			_ = store.Save(*st)
			if resource.OnFailure != "continue" {
				break
			}
			continue
		}

		result, err := ansible.Run(ctx, playbookPath, resource.ResourceID, resource.Variables, resource.TimeoutSeconds)
		if err != nil {
			message := truncate(err.Error()+"; output="+result.Output, 2048)
			events = append(events, failedEvent(resource, startedAt, message))
			recordResourceState(st, resource, action.VariablesHash, "failed", message, time.Now().UTC())
			_ = store.Save(*st)
			if resource.OnFailure != "continue" {
				break
			}
			continue
		}

		finishedAt := time.Now().UTC()
		events = append(events, model.ExecutionEventItem{
			ResourceID: resource.ResourceID,
			ArtifactID: resource.Artifact.ArtifactID,
			Status:     "success",
			StartedAt:  &startedAt,
			FinishedAt: &finishedAt,
			Message:    truncate(result.Output, 2048),
		})
		recordResourceState(st, resource, action.VariablesHash, "success", truncate(result.Output, 2048), finishedAt)
		_ = store.Save(*st)
	}

	st.DesiredStateRevision = desired.Revision
	st.DesiredStateChecksum = desired.Checksum
	if err := store.Save(*st); err != nil {
		logger.Warn("failed to persist final state", "error", err)
	}

	if len(events) > 0 {
		request := model.ExecutionEventsRequest{
			ReportedAt: time.Now().UTC(),
			Items:      events,
		}
		if _, err := client.ReportExecutionEvents(ctx, run.RunID, request); err != nil {
			st.PendingRunID = run.RunID
			st.PendingEvents = events
			_ = store.Save(*st)
			return fmt.Errorf("report execution events: %w", err)
		}
		st.PendingRunID = ""
		st.PendingEvents = nil
		_ = store.Save(*st)
	}

	return nil
}

func ensureRegistered(
	ctx context.Context,
	client *api.Client,
	cfg config.Config,
	st *model.ExecutionState,
	store *state.Store,
	logger *slog.Logger,
) error {
	if st.Registration.HostID != "" && st.Registration.AgentToken != "" {
		client.SetToken(st.Registration.AgentToken)
		return nil
	}

	if cfg.Auth.RegistrationToken == "" {
		return errors.New("auth.registration_token is required for initial registration")
	}

	resp, err := client.Register(ctx, registration.BuildRequest(ctx, st.Registration.AgentID, cfg.Auth.RegistrationToken))
	if err != nil {
		return fmt.Errorf("register agent: %w", err)
	}

	st.Registration.HostID = resp.HostID
	st.Registration.AgentToken = resp.AgentToken
	st.Registration.RegisteredAt = resp.RegisteredAt
	st.HostID = resp.HostID
	if err := store.Save(*st); err != nil {
		return err
	}

	client.SetToken(resp.AgentToken)
	logger.Info("agent registered", "host_id", resp.HostID)
	return nil
}

func tokenFromState(cfg config.Config, st model.ExecutionState) string {
	if st.Registration.AgentToken != "" {
		return st.Registration.AgentToken
	}
	return cfg.Auth.BearerToken
}

func newAgentID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("agent-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func failedEvent(resource model.DesiredResource, startedAt time.Time, message string) model.ExecutionEventItem {
	finishedAt := time.Now().UTC()
	return model.ExecutionEventItem{
		ResourceID: resource.ResourceID,
		ArtifactID: resource.Artifact.ArtifactID,
		Status:     "failed",
		StartedAt:  &startedAt,
		FinishedAt: &finishedAt,
		Message:    message,
	}
}

func recordResourceState(st *model.ExecutionState, resource model.DesiredResource, variablesHash, status, message string, ts time.Time) {
	if st.Resources == nil {
		st.Resources = map[string]model.ResourceExecutionState{}
	}
	st.Resources[resource.ResourceID] = model.ResourceExecutionState{
		ArtifactID:      resource.Artifact.ArtifactID,
		PlaybookID:      resource.Artifact.PlaybookID,
		PlaybookVersion: resource.Artifact.Version,
		Checksum:        resource.Artifact.Checksum,
		VariablesHash:   variablesHash,
		Status:          status,
		LastRunAt:       ts,
		LastMessage:     message,
	}
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
