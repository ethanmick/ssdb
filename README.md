# SSDB - Super Simple Database Backup

A simple, reliable command-line tool for backing up PostgreSQL databases. Designed to be run via cron on production systems.

## Features

- 🗄️ **PostgreSQL Support**: Full database backup using `pg_dump` (schema + data)
- 🗜️ **Automatic Compression**: Backups are gzip-compressed to save space
- 📦 **Multiple Storage Backends**: Store backups locally and/or in S3-compatible storage
- ⚙️ **Flexible Configuration**: Use config files, command-line flags, or environment variables
- 📝 **Structured Logging**: JSON-structured logs for easy monitoring
- 🔒 **Secure**: Passwords via environment variables, no secrets in config files

## Installation

### Prerequisites

- Go 1.21 or later
- PostgreSQL client tools (`pg_dump` must be available in PATH)

### From Source

```bash
git clone https://github.com/ethanmick/ssdb.git
cd ssdb
make install
```

Or build locally:

```bash
make build
# Binary will be created as ./ssdb
```

## Quick Start

### Using Command-Line Flags

```bash
# Backup to local directory
ssdb --db-host=localhost \
     --db-username=postgres \
     --db-database=myapp \
     --storage-type=local \
     --storage-path=/var/backups/postgres

# Set password via environment variable (recommended)
export SSDB_DATABASE_PASSWORD=your_password
ssdb --db-host=localhost --db-username=postgres --db-database=myapp
```

### Using Configuration File

Create `ssdb.yaml`:

```yaml
database:
  host: localhost
  port: 5432
  username: postgres
  database: myapp_production
  ssl_mode: disable

storage:
  - type: local
    config:
      path: /var/backups/postgres
```

Run the backup:

```bash
export SSDB_DATABASE_PASSWORD=your_password
ssdb --config ssdb.yaml
```

## Configuration

### Configuration File

SSDB looks for configuration files in the following order:
1. File specified with `--config` flag
2. `./ssdb.yaml`
3. `./ssdb.yml`

See [ssdb.example.yaml](ssdb.example.yaml) for a complete configuration example.

### Environment Variables

All configuration options can be set via environment variables with the `SSDB_` prefix:

```bash
SSDB_DATABASE_HOST=localhost
SSDB_DATABASE_PORT=5432
SSDB_DATABASE_USERNAME=postgres
SSDB_DATABASE_PASSWORD=secret
SSDB_DATABASE_DATABASE=myapp
SSDB_DATABASE_SSL_MODE=disable
```

### Command-Line Flags

```
Flags:
  -c, --config string           config file (default is ./ssdb.yaml)
      --db-host string          database host
      --db-port int             database port (default 5432)
      --db-username string      database username
      --db-password string      database password (prefer SSDB_DATABASE_PASSWORD env var)
      --db-database string      database name
      --db-ssl-mode string      database SSL mode (default "disable")
      --storage-type string     storage type (local, s3) (default "local")
      --storage-path string     storage path (for local storage) (default "/var/backups/postgres")
  -v, --verbose                 verbose output
```

## Storage Backends

### Local Storage

Stores backups to the local filesystem.

```yaml
storage:
  - type: local
    config:
      path: /var/backups/postgres
```

### S3-Compatible Storage

Stores backups to AWS S3 or any S3-compatible service (MinIO, DigitalOcean Spaces, etc.)

```yaml
storage:
  - type: s3
    config:
      endpoint: ""  # Leave empty for AWS S3
      region: us-east-1
      bucket: my-database-backups
      access_key_id: YOUR_ACCESS_KEY
      secret_access_key: YOUR_SECRET_KEY
      prefix: backups/postgres  # Optional
      use_ssl: true
```

For AWS S3, you can also use standard AWS credentials (IAM roles, ~/.aws/credentials, etc.) by omitting the access keys.

### Multiple Storage Backends

You can configure multiple storage destinations. Backups will be sent to all configured backends:

```yaml
storage:
  # Local backup
  - type: local
    config:
      path: /var/backups/postgres

  # AWS S3 backup
  - type: s3
    config:
      region: us-east-1
      bucket: prod-db-backups
      prefix: postgres
      use_ssl: true
```

## Cron Setup

SSDB is designed to be run via cron. Here are some example crontab entries:

```bash
# Daily backup at 2 AM
0 2 * * * /usr/local/bin/ssdb --config /etc/ssdb/ssdb.yaml >> /var/log/ssdb.log 2>&1

# Backup every 6 hours
0 */6 * * * /usr/local/bin/ssdb --config /etc/ssdb/ssdb.yaml >> /var/log/ssdb.log 2>&1

# Weekly backup on Sunday at 3 AM
0 3 * * 0 /usr/local/bin/ssdb --config /etc/ssdb/ssdb.yaml >> /var/log/ssdb.log 2>&1
```

### Systemd Timer (Alternative to Cron)

Create `/etc/systemd/system/ssdb.service`:

```ini
[Unit]
Description=PostgreSQL Database Backup
After=network.target

[Service]
Type=oneshot
User=postgres
EnvironmentFile=/etc/ssdb/ssdb.env
ExecStart=/usr/local/bin/ssdb --config /etc/ssdb/ssdb.yaml
```

Create `/etc/systemd/system/ssdb.timer`:

```ini
[Unit]
Description=Run SSDB backup daily
Requires=ssdb.service

[Timer]
OnCalendar=daily
Persistent=true

[Install]
WantedBy=timers.target
```

Enable and start the timer:

```bash
sudo systemctl enable ssdb.timer
sudo systemctl start ssdb.timer
```

## Backup File Format

Backups are stored with the following filename format:

```
{database_name}-{timestamp}.sql.gz
```

Example: `myapp-20250115-143000.sql.gz`

The backup includes:
- Complete database schema (tables, indexes, constraints, etc.)
- All data
- DROP statements (with IF EXISTS) for clean restoration
- CREATE DATABASE statement

## Restoring Backups

To restore a backup:

```bash
# For gzipped backups
gunzip -c myapp-20250115-143000.sql.gz | psql -U postgres

# Or in one command
zcat myapp-20250115-143000.sql.gz | psql -U postgres
```

## Security Best Practices

1. **Never put passwords in configuration files**
   - Use environment variables instead: `SSDB_DATABASE_PASSWORD`

2. **Restrict file permissions**
   ```bash
   chmod 600 ssdb.yaml
   chmod 600 /etc/ssdb/ssdb.env
   ```

3. **Use IAM roles for S3** (when running on AWS)
   - Omit S3 credentials from config to use IAM role automatically

4. **Encrypt backups at rest**
   - Use S3 bucket encryption
   - Or encrypt local backup directory

## Development

```bash
# Install dependencies
make deps

# Build
make build

# Run tests
make test

# Install to $GOPATH/bin
make install
```

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.
