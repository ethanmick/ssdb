package storage

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/mitchellh/mapstructure"
)

// S3Backend stores backups to S3-compatible storage
type S3Backend struct {
	client *s3.Client
	bucket string
	prefix string
}

// s3Config is used for parsing S3 storage configuration
type s3Config struct {
	Endpoint        string `mapstructure:"endpoint"`
	Region          string `mapstructure:"region"`
	Bucket          string `mapstructure:"bucket"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	Prefix          string `mapstructure:"prefix"`
	UseSSL          bool   `mapstructure:"use_ssl"`
}

// NewS3Backend creates a new S3 storage backend
func NewS3Backend(cfg map[string]interface{}) (*S3Backend, error) {
	var s3Cfg s3Config
	if err := mapstructure.Decode(cfg, &s3Cfg); err != nil {
		return nil, fmt.Errorf("invalid S3 storage config: %w", err)
	}

	if s3Cfg.Bucket == "" {
		return nil, fmt.Errorf("S3 bucket is required")
	}
	if s3Cfg.Region == "" {
		s3Cfg.Region = "us-east-1" // Default region
	}

	// Create AWS config
	var opts []func(*config.LoadOptions) error

	// Set region
	opts = append(opts, config.WithRegion(s3Cfg.Region))

	// Set credentials if provided
	if s3Cfg.AccessKeyID != "" && s3Cfg.SecretAccessKey != "" {
		opts = append(opts, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				s3Cfg.AccessKeyID,
				s3Cfg.SecretAccessKey,
				"",
			),
		))
	}

	awsCfg, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Create S3 client with custom endpoint if provided
	var clientOpts []func(*s3.Options)
	if s3Cfg.Endpoint != "" {
		clientOpts = append(clientOpts, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(s3Cfg.Endpoint)
			o.UsePathStyle = true // Required for most S3-compatible services
		})
	}

	client := s3.NewFromConfig(awsCfg, clientOpts...)

	return &S3Backend{
		client: client,
		bucket: s3Cfg.Bucket,
		prefix: s3Cfg.Prefix,
	}, nil
}

// Store saves the backup to S3
func (s *S3Backend) Store(ctx context.Context, filename string, reader io.Reader) error {
	// Add prefix if configured
	key := filename
	if s.prefix != "" {
		key = filepath.Join(s.prefix, filename)
	}

	// Upload to S3
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
		Body:   reader,
	})
	if err != nil {
		return fmt.Errorf("failed to upload to S3: %w", err)
	}

	return nil
}

// Name returns the backend name
func (s *S3Backend) Name() string {
	if s.prefix != "" {
		return fmt.Sprintf("s3://%s/%s", s.bucket, s.prefix)
	}
	return fmt.Sprintf("s3://%s", s.bucket)
}
