package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/ethanmick/ssdb/internal/backup"
	"github.com/ethanmick/ssdb/internal/config"
	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
)

var (
	// Global flags
	cfgFile string
	verbose bool

	// Database flags
	dbHost     string
	dbPort     int
	dbUsername string
	dbPassword string
	dbDatabase string
	dbSSLMode  string

	// Storage flags
	storageType string
	storagePath string
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "ssdb",
	Short: "Super Simple Database Backup",
	Long: `SSDB is a simple and reliable tool for backing up PostgreSQL databases.
It supports multiple storage backends including local filesystem and S3-compatible storage.`,
	RunE: runBackup,
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default is ./ssdb.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	// Database flags
	rootCmd.Flags().StringVar(&dbHost, "db-host", "", "database host")
	rootCmd.Flags().IntVar(&dbPort, "db-port", 5432, "database port")
	rootCmd.Flags().StringVar(&dbUsername, "db-username", "", "database username")
	rootCmd.Flags().StringVar(&dbPassword, "db-password", "", "database password (prefer SSDB_DATABASE_PASSWORD env var)")
	rootCmd.Flags().StringVar(&dbDatabase, "db-database", "", "database name")
	rootCmd.Flags().StringVar(&dbSSLMode, "db-ssl-mode", "disable", "database SSL mode")

	// Storage flags
	rootCmd.Flags().StringVar(&storageType, "storage-type", "local", "storage type (local, s3)")
	rootCmd.Flags().StringVar(&storagePath, "storage-path", "/var/backups/postgres", "storage path (for local storage)")
}

func runBackup(cmd *cobra.Command, args []string) error {
	// Setup logger
	logger := setupLogger()

	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	logger.Info().
		Str("database", cfg.Database.Database).
		Str("host", cfg.Database.Host).
		Int("storage_backends", len(cfg.Storage)).
		Msg("Configuration loaded")

	// Create backup service
	svc, err := backup.NewService(cfg, logger)
	if err != nil {
		return fmt.Errorf("failed to create backup service: %w", err)
	}

	// Run backup with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	if err := svc.Run(ctx); err != nil {
		return fmt.Errorf("backup failed: %w", err)
	}

	return nil
}

func setupLogger() zerolog.Logger {
	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
	}

	level := zerolog.InfoLevel
	if verbose {
		level = zerolog.DebugLevel
	}

	return zerolog.New(output).
		Level(level).
		With().
		Timestamp().
		Logger()
}

func loadConfig() (*config.Config, error) {
	// If config file is provided, use it
	if cfgFile != "" {
		return config.Load(cfgFile)
	}

	// Check if default config file exists
	if _, err := os.Stat("ssdb.yaml"); err == nil {
		return config.Load("ssdb.yaml")
	}
	if _, err := os.Stat("ssdb.yml"); err == nil {
		return config.Load("ssdb.yml")
	}

	// Otherwise, use flags
	if dbHost == "" || dbUsername == "" || dbDatabase == "" {
		return nil, fmt.Errorf("database configuration required: use --config or provide --db-host, --db-username, and --db-database flags")
	}

	return config.LoadFromFlags(
		dbHost,
		dbUsername,
		dbPassword,
		dbDatabase,
		dbSSLMode,
		dbPort,
		[]string{storageType},
		[]string{storagePath},
	)
}
