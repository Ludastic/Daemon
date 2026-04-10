package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"workstation-agent/internal/config"
	"workstation-agent/internal/model"
)

type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
	token      string
}

func New(cfg config.Config, token string) (*Client, error) {
	baseURL, err := url.Parse(strings.TrimRight(cfg.Server.BaseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}

	return &Client{
		baseURL: baseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.Server.TimeoutSeconds) * time.Second,
		},
	}, nil
}

func (c *Client) SetToken(token string) {
	c.token = token
}

func (c *Client) Register(ctx context.Context, req model.RegisterRequest) (model.RegisterResponse, error) {
	var resp model.RegisterResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/agent/register", req, &resp, http.StatusCreated)
	return resp, err
}

func (c *Client) Heartbeat(ctx context.Context, req model.HeartbeatRequest) (model.HeartbeatResponse, error) {
	var resp model.HeartbeatResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/agent/heartbeat", req, &resp, http.StatusOK)
	return resp, err
}

func (c *Client) DesiredState(ctx context.Context, checksum string) (model.DesiredState, int, error) {
	target := c.baseURL.ResolveReference(&url.URL{Path: "/api/v1/agent/desired-state"})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return model.DesiredState{}, 0, fmt.Errorf("build desired state request: %w", err)
	}
	if checksum != "" {
		req.Header.Set("If-None-Match", checksum)
	}
	c.applyAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return model.DesiredState{}, 0, fmt.Errorf("perform desired state request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		return model.DesiredState{}, resp.StatusCode, nil
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return model.DesiredState{}, resp.StatusCode, fmt.Errorf("desired state failed: %s", strings.TrimSpace(string(body)))
	}

	var desired model.DesiredState
	if err := json.NewDecoder(resp.Body).Decode(&desired); err != nil {
		return model.DesiredState{}, resp.StatusCode, fmt.Errorf("decode desired state: %w", err)
	}
	return desired, resp.StatusCode, nil
}

func (c *Client) GetArtifactMetadata(ctx context.Context, artifactID string) (model.ArtifactMetadataResponse, error) {
	var resp model.ArtifactMetadataResponse
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/agent/artifacts/"+url.PathEscape(artifactID), nil, &resp, http.StatusOK)
	return resp, err
}

func (c *Client) DownloadArtifact(ctx context.Context, downloadURL string) (io.ReadCloser, error) {
	target, err := c.resolveURL(downloadURL)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("build artifact request: %w", err)
	}
	c.applyAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download artifact: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("artifact download failed: %s", strings.TrimSpace(string(body)))
	}
	return resp.Body, nil
}

func (c *Client) UpdateInventory(ctx context.Context, payload map[string]any) (model.InventoryResponse, error) {
	var resp model.InventoryResponse
	err := c.doJSON(ctx, http.MethodPut, "/api/v1/agent/inventory", payload, &resp, http.StatusOK)
	return resp, err
}

func (c *Client) CreateExecutionRun(ctx context.Context, req model.ExecutionRunCreateRequest) (model.ExecutionRunCreateResponse, error) {
	var resp model.ExecutionRunCreateResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/agent/execution-runs", req, &resp, http.StatusCreated)
	return resp, err
}

func (c *Client) ReportExecutionEvents(ctx context.Context, runID string, req model.ExecutionEventsRequest) (model.ExecutionEventsResponse, error) {
	var resp model.ExecutionEventsResponse
	err := c.doJSON(ctx, http.MethodPost, "/api/v1/agent/execution-runs/"+path.Join(runID, "events"), req, &resp, http.StatusAccepted)
	return resp, err
}

func (c *Client) doJSON(ctx context.Context, method, requestPath string, requestBody any, responseBody any, wantStatus int) error {
	target := c.baseURL.ResolveReference(&url.URL{Path: requestPath})

	var body io.Reader
	if requestBody != nil {
		payload, err := json.Marshal(requestBody)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		body = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	c.applyAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != wantStatus {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("%s %s failed with %d: %s", method, requestPath, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if responseBody == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(responseBody); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func (c *Client) applyAuth(req *http.Request) {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
}

func (c *Client) resolveURL(downloadURL string) (string, error) {
	parsed, err := url.Parse(downloadURL)
	if err != nil {
		return "", fmt.Errorf("parse download url: %w", err)
	}
	if parsed.IsAbs() {
		return parsed.String(), nil
	}
	return c.baseURL.ResolveReference(parsed).String(), nil
}
