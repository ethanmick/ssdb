package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mitchellh/mapstructure"
)

// LocalBackend stores backups to the local filesystem
type LocalBackend struct {
	basePath string
}

// localConfig is used for parsing local storage configuration
type localConfig struct {
	Path string `mapstructure:"path"`
}

// NewLocalBackend creates a new local storage backend
func NewLocalBackend(cfg map[string]interface{}) (*LocalBackend, error) {
	var localCfg localConfig
	if err := mapstructure.Decode(cfg, &localCfg); err != nil {
		return nil, fmt.Errorf("invalid local storage config: %w", err)
	}

	if localCfg.Path == "" {
		return nil, fmt.Errorf("local storage path is required")
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(localCfg.Path, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	return &LocalBackend{
		basePath: localCfg.Path,
	}, nil
}

// Store saves the backup to local filesystem
func (l *LocalBackend) Store(ctx context.Context, filename string, reader io.Reader) error {
	fullPath := filepath.Join(l.basePath, filename)

	// Create the file
	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", fullPath, err)
	}
	defer file.Close()

	// Copy data from reader to file
	if _, err := io.Copy(file, reader); err != nil {
		return fmt.Errorf("failed to write backup to file: %w", err)
	}

	return nil
}

// Name returns the backend name
func (l *LocalBackend) Name() string {
	return fmt.Sprintf("local:%s", l.basePath)
}
