package backup

import (
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/ethanmick/ssdb/internal/config"
	"github.com/ethanmick/ssdb/internal/storage"
	"github.com/rs/zerolog"
)

// Service handles database backup operations
type Service struct {
	config  *config.Config
	logger  zerolog.Logger
	storage []storage.Backend
}

// NewService creates a new backup service
func NewService(cfg *config.Config, logger zerolog.Logger) (*Service, error) {
	// Initialize storage backends
	backends := make([]storage.Backend, 0, len(cfg.Storage))
	for _, storageCfg := range cfg.Storage {
		backend, err := storage.NewBackend(storageCfg)
		if err != nil {
			return nil, fmt.Errorf("failed to create storage backend: %w", err)
		}
		backends = append(backends, backend)
	}

	return &Service{
		config:  cfg,
		logger:  logger,
		storage: backends,
	}, nil
}

// Run executes the backup process
func (s *Service) Run(ctx context.Context) error {
	s.logger.Info().Msg("Starting database backup")

	// Generate backup filename with timestamp
	timestamp := time.Now().UTC().Format("20060102-150405")
	filename := fmt.Sprintf("%s-%s.sql.gz", s.config.Database.Database, timestamp)

	s.logger.Info().
		Str("database", s.config.Database.Database).
		Str("filename", filename).
		Msg("Creating backup")

	// Create pg_dump backup
	tmpPath, err := s.createBackup(ctx)
	if err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}
	defer os.Remove(tmpPath) // Clean up temp file when done

	// Store to all configured backends
	for _, backend := range s.storage {
		s.logger.Info().
			Str("backend", backend.Name()).
			Msg("Uploading backup")

		// Open the backup file for this backend
		file, err := os.Open(tmpPath)
		if err != nil {
			s.logger.Error().
				Err(err).
				Str("backend", backend.Name()).
				Msg("Failed to open backup file")
			return fmt.Errorf("failed to open backup file: %w", err)
		}

		// Store the backup
		err = backend.Store(ctx, filename, file)
		file.Close()

		if err != nil {
			s.logger.Error().
				Err(err).
				Str("backend", backend.Name()).
				Msg("Failed to store backup")
			return fmt.Errorf("failed to store backup to %s: %w", backend.Name(), err)
		}

		s.logger.Info().
			Str("backend", backend.Name()).
			Msg("Backup uploaded successfully")
	}

	s.logger.Info().Msg("Backup completed successfully")
	return nil
}

// createBackup runs pg_dump and returns the path to a compressed backup file
func (s *Service) createBackup(ctx context.Context) (string, error) {
	// Create temporary file for the backup
	tmpFile, err := os.CreateTemp("", "ssdb-backup-*.sql.gz")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary file: %w", err)
	}
	tmpPath := tmpFile.Name()

	// Create gzip writer
	gzWriter := gzip.NewWriter(tmpFile)

	// Build pg_dump command
	password := s.config.Database.GetPassword()

	cmd := exec.CommandContext(ctx, "pg_dump",
		"--host="+s.config.Database.Host,
		fmt.Sprintf("--port=%d", s.config.Database.Port),
		"--username="+s.config.Database.Username,
		"--dbname="+s.config.Database.Database,
		"--no-password",
		"--clean",           // Include DROP statements
		"--create",          // Include CREATE DATABASE statement
		"--if-exists",       // Use IF EXISTS when dropping
		"--format=plain",    // Plain SQL format
	)

	// Set password via environment variable
	if password != "" {
		cmd.Env = append(os.Environ(), "PGPASSWORD="+password)
	}

	// Connect stdout to gzip writer
	cmd.Stdout = gzWriter
	cmd.Stderr = os.Stderr

	// Run pg_dump
	s.logger.Debug().
		Str("host", s.config.Database.Host).
		Int("port", s.config.Database.Port).
		Str("database", s.config.Database.Database).
		Msg("Executing pg_dump")

	if err := cmd.Run(); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return "", fmt.Errorf("pg_dump failed: %w", err)
	}

	// Close gzip writer to flush
	if err := gzWriter.Close(); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return "", fmt.Errorf("failed to close gzip writer: %w", err)
	}

	// Close the file
	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("failed to close temp file: %w", err)
	}

	return tmpPath, nil
}
