package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Server ServerConfig `json:"server"`
	Agent  AgentConfig  `json:"agent"`
	Auth   AuthConfig   `json:"auth"`
}

type ServerConfig struct {
	BaseURL             string `json:"base_url"`
	TimeoutSeconds      int    `json:"timeout_seconds"`
	PollIntervalSeconds int    `json:"poll_interval_seconds"`
}

type AgentConfig struct {
	AgentID          string `json:"agent_id"`
	StateDir         string `json:"state_dir"`
	PlaybookCacheDir string `json:"playbook_cache_dir"`
	LogLevel         string `json:"log_level"`
	AnsibleBinary    string `json:"ansible_binary"`
}

type AuthConfig struct {
	RegistrationToken string `json:"registration_token"`
	BearerToken       string `json:"bearer_token"`
}

func Load(path string) (Config, error) {
	cfg := defaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("decode json config: %w", err)
		}
	} else {
		if err := parseSimpleYAML(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("decode yaml config: %w", err)
		}
	}

	if cfg.Agent.StateDir == "" {
		return Config{}, fmt.Errorf("agent.state_dir is required")
	}
	if cfg.Agent.PlaybookCacheDir == "" {
		cfg.Agent.PlaybookCacheDir = filepath.Join(cfg.Agent.StateDir, "playbooks")
	}
	if cfg.Server.BaseURL == "" {
		return Config{}, fmt.Errorf("server.base_url is required")
	}
	if cfg.Server.TimeoutSeconds <= 0 {
		cfg.Server.TimeoutSeconds = 30
	}
	if cfg.Server.PollIntervalSeconds <= 0 {
		cfg.Server.PollIntervalSeconds = 60
	}
	if cfg.Agent.LogLevel == "" {
		cfg.Agent.LogLevel = "info"
	}
	if cfg.Agent.AnsibleBinary == "" {
		cfg.Agent.AnsibleBinary = "ansible-playbook"
	}

	return cfg, nil
}

func defaultConfig() Config {
	return Config{
		Server: ServerConfig{
			TimeoutSeconds:      30,
			PollIntervalSeconds: 60,
		},
		Agent: AgentConfig{
			StateDir:         "/var/lib/workstation-agent",
			PlaybookCacheDir: "/var/lib/workstation-agent/playbooks",
			LogLevel:         "info",
			AnsibleBinary:    "ansible-playbook",
		},
	}
}

func parseSimpleYAML(data []byte, cfg *Config) error {
	lines := strings.Split(string(data), "\n")
	section := ""

	for idx, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if !strings.HasPrefix(line, " ") && strings.HasSuffix(trimmed, ":") {
			section = strings.TrimSuffix(trimmed, ":")
			continue
		}

		if section == "" {
			return fmt.Errorf("line %d: expected section header", idx+1)
		}

		parts := strings.SplitN(strings.TrimSpace(trimmed), ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("line %d: expected key:value", idx+1)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if err := assignValue(cfg, section, key, value); err != nil {
			return fmt.Errorf("line %d: %w", idx+1, err)
		}
	}

	return nil
}

func assignValue(cfg *Config, section, key, value string) error {
	parseInt := func(raw string) (int, error) {
		return strconv.Atoi(raw)
	}

	switch section {
	case "server":
		switch key {
		case "base_url":
			cfg.Server.BaseURL = value
		case "timeout_seconds":
			v, err := parseInt(value)
			if err != nil {
				return err
			}
			cfg.Server.TimeoutSeconds = v
		case "poll_interval_seconds":
			v, err := parseInt(value)
			if err != nil {
				return err
			}
			cfg.Server.PollIntervalSeconds = v
		}
	case "agent":
		switch key {
		case "agent_id":
			cfg.Agent.AgentID = value
		case "state_dir":
			cfg.Agent.StateDir = value
		case "playbook_cache_dir":
			cfg.Agent.PlaybookCacheDir = value
		case "log_level":
			cfg.Agent.LogLevel = value
		case "ansible_binary":
			cfg.Agent.AnsibleBinary = value
		}
	case "auth":
		switch key {
		case "registration_token":
			cfg.Auth.RegistrationToken = value
		case "bearer_token":
			cfg.Auth.BearerToken = value
		}
	}

	return nil
}
