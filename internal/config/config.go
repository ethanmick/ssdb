package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Database DatabaseConfig   `mapstructure:"database"`
	Storage  []StorageConfig  `mapstructure:"storage"`
}

// DatabaseConfig holds PostgreSQL connection details
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	SSLMode  string `mapstructure:"ssl_mode"`
}

// StorageConfig represents a storage destination
type StorageConfig struct {
	Type   string                 `mapstructure:"type"` // "local" or "s3"
	Config map[string]interface{} `mapstructure:"config"`
}

// LocalStorageConfig for local file storage
type LocalStorageConfig struct {
	Path string `mapstructure:"path"`
}

// S3StorageConfig for S3-compatible storage
type S3StorageConfig struct {
	Endpoint        string `mapstructure:"endpoint"`
	Region          string `mapstructure:"region"`
	Bucket          string `mapstructure:"bucket"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	Prefix          string `mapstructure:"prefix"` // Optional prefix for backup files
	UseSSL          bool   `mapstructure:"use_ssl"`
}

// Load reads configuration from file or environment variables
func Load(configFile string) (*Config, error) {
	v := viper.New()

	// Set defaults
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.ssl_mode", "disable")

	// Environment variable support
	v.SetEnvPrefix("SSDB")
	v.AutomaticEnv()

	// If config file is provided, read it
	if configFile != "" {
		v.SetConfigFile(configFile)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate required fields
	if err := validate(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// LoadFromFlags creates config from command-line flags
func LoadFromFlags(host, username, password, database, sslMode string, port int, storageTypes, storagePaths []string) (*Config, error) {
	config := &Config{
		Database: DatabaseConfig{
			Host:     host,
			Port:     port,
			Username: username,
			Password: password,
			Database: database,
			SSLMode:  sslMode,
		},
		Storage: make([]StorageConfig, 0),
	}

	// Build storage configs from flags
	for i, storageType := range storageTypes {
		if i >= len(storagePaths) {
			continue
		}

		switch storageType {
		case "local":
			config.Storage = append(config.Storage, StorageConfig{
				Type: "local",
				Config: map[string]interface{}{
					"path": storagePaths[i],
				},
			})
		}
	}

	if err := validate(config); err != nil {
		return nil, err
	}

	return config, nil
}

// validate checks if required configuration fields are set
func validate(c *Config) error {
	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if c.Database.Username == "" {
		return fmt.Errorf("database username is required")
	}
	if c.Database.Database == "" {
		return fmt.Errorf("database name is required")
	}
	if len(c.Storage) == 0 {
		return fmt.Errorf("at least one storage destination is required")
	}
	return nil
}

// GetPassword returns the database password, checking environment if not set
func (d *DatabaseConfig) GetPassword() string {
	if d.Password != "" {
		return d.Password
	}
	return os.Getenv("SSDB_DATABASE_PASSWORD")
}
