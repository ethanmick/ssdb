package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/ethanmick/ssdb/internal/config"
)

// Backend defines the interface for storage backends
type Backend interface {
	// Store saves the backup to the storage backend
	Store(ctx context.Context, filename string, reader io.Reader) error
	// Name returns the name/description of this storage backend
	Name() string
}

// NewBackend creates a storage backend based on configuration
func NewBackend(cfg config.StorageConfig) (Backend, error) {
	switch cfg.Type {
	case "local":
		return NewLocalBackend(cfg.Config)
	case "s3":
		return NewS3Backend(cfg.Config)
	default:
		return nil, fmt.Errorf("unknown storage type: %s", cfg.Type)
	}
}
