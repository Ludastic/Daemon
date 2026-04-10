package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type Result struct {
	Output string
}

type Runner struct {
	binary   string
	stateDir string
}

func New(binary, stateDir string) *Runner {
	return &Runner{binary: binary, stateDir: stateDir}
}

func (r *Runner) Run(ctx context.Context, playbookPath, resourceID string, variables map[string]any, timeoutSeconds *int) (Result, error) {
	runCtx := ctx
	cancel := func() {}
	if timeoutSeconds != nil && *timeoutSeconds > 0 {
		runCtx, cancel = context.WithTimeout(ctx, time.Duration(*timeoutSeconds)*time.Second)
	}
	defer cancel()

	tmpDir := filepath.Join(r.stateDir, "tmp")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create tmp dir: %w", err)
	}

	varsPath := filepath.Join(tmpDir, resourceID+"-vars.json")
	payload, err := json.Marshal(variables)
	if err != nil {
		return Result{}, fmt.Errorf("marshal variables: %w", err)
	}
	if err := os.WriteFile(varsPath, payload, 0o600); err != nil {
		return Result{}, fmt.Errorf("write vars file: %w", err)
	}
	defer os.Remove(varsPath)

	cmd := exec.CommandContext(runCtx, r.binary,
		"-i", "localhost,",
		"-c", "local",
		"--extra-vars", "@"+varsPath,
		playbookPath,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			return Result{Output: string(output)}, fmt.Errorf("ansible timeout exceeded")
		}
		return Result{Output: string(output)}, fmt.Errorf("ansible failed: %w", err)
	}

	return Result{Output: string(output)}, nil
}
