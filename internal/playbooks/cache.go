package playbooks

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"workstation-agent/internal/api"
	"workstation-agent/internal/model"
)

type Cache struct {
	root string
}

func NewCache(root string) *Cache {
	return &Cache{root: root}
}

func (c *Cache) Ensure(ctx context.Context, client *api.Client, artifact model.ArtifactRef) (string, error) {
	resolvedArtifact, err := c.resolveArtifact(ctx, client, artifact)
	if err != nil {
		return "", err
	}

	targetDir := filepath.Join(c.root, resolvedArtifact.ArtifactID, resolvedArtifact.Version)
	if playbookPath, ok := findPlaybook(targetDir); ok {
		return playbookPath, nil
	}

	if err := os.MkdirAll(filepath.Dir(targetDir), 0o755); err != nil {
		return "", fmt.Errorf("create artifact dir: %w", err)
	}

	body, err := client.DownloadArtifact(ctx, resolvedArtifact.DownloadURL)
	if err != nil {
		return "", err
	}
	defer body.Close()

	tmpArchive := filepath.Join(c.root, resolvedArtifact.ArtifactID+"-"+resolvedArtifact.Version+".tar.gz")
	file, err := os.Create(tmpArchive)
	if err != nil {
		return "", fmt.Errorf("create temp archive: %w", err)
	}

	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, hasher), body); err != nil {
		file.Close()
		return "", fmt.Errorf("save artifact: %w", err)
	}
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close temp archive: %w", err)
	}
	defer os.Remove(tmpArchive)

	if err := validateChecksum(hasher.Sum(nil), resolvedArtifact.Checksum); err != nil {
		return "", err
	}

	tmpDir := targetDir + ".tmp"
	_ = os.RemoveAll(tmpDir)
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return "", fmt.Errorf("create temp dir: %w", err)
	}
	if err := extractTarGz(tmpArchive, tmpDir); err != nil {
		return "", err
	}

	_ = os.RemoveAll(targetDir)
	if err := os.Rename(tmpDir, targetDir); err != nil {
		return "", fmt.Errorf("promote artifact dir: %w", err)
	}
	playbookPath, ok := findPlaybook(targetDir)
	if !ok {
		return "", fmt.Errorf("artifact does not contain playbook.yml")
	}
	return playbookPath, nil
}

func (c *Cache) resolveArtifact(ctx context.Context, client *api.Client, artifact model.ArtifactRef) (model.ArtifactRef, error) {
	metadata, err := client.GetArtifactMetadata(ctx, artifact.ArtifactID)
	if err != nil {
		if artifact.DownloadURL != "" && artifact.Version != "" && artifact.Checksum != "" {
			return artifact, nil
		}
		return model.ArtifactRef{}, fmt.Errorf("fetch artifact metadata for %s: %w", artifact.ArtifactID, err)
	}

	if metadata.ArtifactID != "" && metadata.ArtifactID != artifact.ArtifactID {
		return model.ArtifactRef{}, fmt.Errorf("artifact metadata mismatch: expected artifact_id %s got %s", artifact.ArtifactID, metadata.ArtifactID)
	}
	if artifact.Version != "" && metadata.Version != "" && artifact.Version != metadata.Version {
		return model.ArtifactRef{}, fmt.Errorf("artifact metadata mismatch: expected version %s got %s", artifact.Version, metadata.Version)
	}
	if artifact.Checksum != "" && metadata.Checksum != "" && !strings.EqualFold(artifact.Checksum, metadata.Checksum) {
		return model.ArtifactRef{}, fmt.Errorf("artifact metadata mismatch: expected checksum %s got %s", artifact.Checksum, metadata.Checksum)
	}

	resolved := artifact
	if resolved.Version == "" {
		resolved.Version = metadata.Version
	}
	if resolved.Checksum == "" {
		resolved.Checksum = metadata.Checksum
	}
	if resolved.DownloadURL == "" {
		resolved.DownloadURL = metadata.DownloadURL
	}

	if resolved.Version == "" {
		return model.ArtifactRef{}, fmt.Errorf("artifact %s version is empty", artifact.ArtifactID)
	}
	if resolved.DownloadURL == "" {
		return model.ArtifactRef{}, fmt.Errorf("artifact %s download_url is empty", artifact.ArtifactID)
	}

	return resolved, nil
}

func validateChecksum(sum []byte, expected string) error {
	actual := "sha256:" + hex.EncodeToString(sum)
	if expected == "" || strings.EqualFold(expected, actual) {
		return nil
	}
	return fmt.Errorf("artifact checksum mismatch: expected %s got %s", expected, actual)
}

func extractTarGz(archivePath, targetDir string) error {
	file, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer file.Close()

	gzr, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("open gzip stream: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read tar entry: %w", err)
		}

		cleanName := filepath.Clean(header.Name)
		if strings.HasPrefix(cleanName, "..") {
			return fmt.Errorf("archive contains unsafe path: %s", header.Name)
		}

		targetPath := filepath.Join(targetDir, cleanName)
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(targetPath, 0o755); err != nil {
				return fmt.Errorf("create dir %s: %w", targetPath, err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
				return fmt.Errorf("create parent dir %s: %w", targetPath, err)
			}
			out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(header.Mode))
			if err != nil {
				return fmt.Errorf("create file %s: %w", targetPath, err)
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return fmt.Errorf("extract file %s: %w", targetPath, err)
			}
			if err := out.Close(); err != nil {
				return fmt.Errorf("close file %s: %w", targetPath, err)
			}
		}
	}
}

func findPlaybook(root string) (string, bool) {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return "", false
	}

	var found string
	walkErr := filepath.Walk(root, func(current string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if filepath.Base(current) == "playbook.yml" {
			found = current
			return io.EOF
		}
		return nil
	})
	if walkErr != nil && walkErr != io.EOF {
		return "", false
	}
	return found, found != ""
}
