# Subsonic Go - Bootstrap and Import Guide

This guide describes how to initialize a fresh Subsonic Go server from scratch
using the bootstrap/import tooling.

## Overview

The bootstrap process performs three main steps:

1. **Database Migration** - Creates the PostgreSQL schema
2. **Bootstrap** - Inserts default data (admin user, media folders, transcodings)
3. **Scan** - Scans media library and imports metadata into the database

## Quick Start

### One-Command Bootstrap

```bash
# Set required environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_NAME=subsonic
export DB_USER=subsonic
export DB_PASSWORD=your_password
export MEDIA_PATHS=/music,/videos

# Run full bootstrap and scan
./import run
```

This single command:
- Connects to PostgreSQL
- Runs database migrations
- Creates the default admin user
- Registers media folders
- Scans the media library
- Makes the server ready for use

### Default Credentials

After bootstrap completes, you can log in with:

| Field   | Value  |
|---------|--------|
| Username | admin |
| Password | admin |

**IMPORTANT**: Change the admin password immediately after first login!

## Environment Variables

### Required

| Variable | Description | Example |
|----------|-------------|---------|
| `DB_PASSWORD` | PostgreSQL password | `secret123` |
| `MEDIA_PATHS` | Comma-separated media paths | `/music,/videos` |

### Optional (with defaults)

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_NAME` | `subsonic` | Database name |
| `DB_USER` | `subsonic` | Database user |

## CLI Commands

### Full Bootstrap + Scan (Default)

```bash
./import run
# or simply
./import
```

Runs both bootstrap and scan phases.

### Bootstrap Only

```bash
./import --bootstrap
```

Creates database schema and default data without scanning media.

### Scan Only

```bash
./import --scan
```

Scans media library assuming bootstrap is already complete.

### Check Status

```bash
./import --status
```

Shows whether a scan is currently running.

### Force Restart

```bash
./import --force scan
```

Cancels any running scan and starts fresh.

### Skip Migrations

```bash
./import --skip-migrate
```

Skips the migration step (useful when migrations were already applied).

## Restart Safety

The import tool is **restart-safe**. If interrupted during scanning:

1. **No data corruption** - Each file is processed in a transaction with idempotent upserts
2. **Resumable** - Re-running the same command continues from where it left off
3. **Progress tracking** - The `scan_jobs` table tracks scan progress
4. **Non-present marking** - Only happens at the end of a successful scan

### What Happens on Resume

When you re-run `./import scan` after an interruption:

1. The tool finds any incomplete scan jobs with status `running`
2. It starts scanning from the beginning (safe because of idempotent upserts)
3. Already-processed files are skipped if unchanged (based on mtime)
4. At completion, files not seen in this scan are marked as not present

### Interrupting a Scan

To safely interrupt:

```bash
# Send SIGINT (Ctrl+C)
# The scan will stop cleanly after the current file

# Or send SIGTERM
kill -TERM <pid>
```

## Docker Compose Integration

### In docker-compose.yml

```yaml
services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_DB: subsonic
      POSTGRES_USER: subsonic
      POSTGRES_PASSWORD: subsonic
    volumes:
      - postgres_data:/var/lib/postgresql/data

  bootstrap:
    build:
      context: .
      target: builder
    command: ["./import", "run"]
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_NAME: subsonic
      DB_USER: subsonic
      DB_PASSWORD: subsonic
      MEDIA_PATHS: /music
    volumes:
      - music_data:/music:ro
    depends_on:
      - postgres

  core-app:
    build: .
    ports:
      - "8080:8080"
    environment:
      DB_HOST: postgres
      DB_PASSWORD: subsonic
      MEDIA_PATHS: /music
    volumes:
      - music_data:/music:ro
    depends_on:
      bootstrap:
        condition: service_completed_successfully

volumes:
  postgres_data:
  music_data:
```

### Running with Docker Compose

```bash
# First-time setup
docker compose up bootstrap

# Start services after bootstrap
docker compose up -d core-app media-service worker

# Full stack (includes bootstrap as dependency)
docker compose up -d
```

## Bootstrap Data

### Admin User

The bootstrap creates a default admin user with all roles:

- Username: `admin`
- Password: `admin`
- Roles: admin, download, upload, playlist, cover_art, comment, podcast, stream, settings, jukebox, share

### Media Folders

Each path in `MEDIA_PATHS` is registered as a media folder with:

- `path`: The absolute path
- `name`: Derived from the directory name
- `is_enabled`: `true`

### Transcodings

Default transcoding profiles are inserted:

| Name | Source | Target |
|------|--------|--------|
| mp3 audio | any | mp3 |
| flv/h264 video | any | flv |

### Avatars

Default system avatars are created (placeholder entries).

## Verification

### Check Database State

```bash
# Connect to PostgreSQL
psql -h localhost -U subsonic -d subsonic

# Check admin user exists
SELECT username FROM users WHERE username = 'admin';

# Check media folders
SELECT id, name, path FROM media_folders;

# Check scan jobs
SELECT id, status, files_scanned, created_at FROM scan_jobs ORDER BY created_at DESC LIMIT 5;

# Check media file count
SELECT COUNT(*) FROM media_files WHERE is_present = true;
```

### Check Service Health

```bash
# Core app health
curl http://localhost:8080/health

# Media service health
curl http://localhost:8081/health

# Worker health
curl http://localhost:8082/health
```

## Troubleshooting

### "no media paths configured"

Set `MEDIA_PATHS` environment variable:
```bash
export MEDIA_PATHS=/path/to/music
```

### "media path does not exist"

Ensure the path exists and is accessible:
```bash
ls -la /path/to/music
```

For Docker, ensure the volume is mounted correctly:
```yaml
volumes:
  - /host/music:/music:ro
```

### "database connection failed"

Check PostgreSQL is running and credentials are correct:
```bash
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME
```

### "permission denied"

Ensure the process has read access to media paths:
```bash
# Check permissions
ls -la /path/to/music

# Fix permissions if needed
chmod -R a+rX /path/to/music
```

### Scan is slow

For large libraries:
- Ensure PostgreSQL has sufficient resources
- Consider using SSD storage for PostgreSQL data
- The first scan is always slower than incremental scans

## Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   import CLI    │────▶│    PostgreSQL   │◀────│    services     │
│  (bootstrap +   │     │  (schema +      │     │ (core-app,      │
│   scan tool)    │     │   media data)   │     │  media-service, │
└─────────────────┘     └─────────────────┘     │  worker)        │
                        ┌─────────────────┐     └─────────────────┘
                        │  media_paths    │
                        │  (mounted vol)  │
                        └─────────────────┘
```

The import tool:
- Writes directly to PostgreSQL
- Scans media_paths on the filesystem
- Does NOT depend on other services running

The services:
- Read from PostgreSQL for metadata
- Read from media_paths for actual media files
- Can start after bootstrap completes

## Next Steps

After successful bootstrap:

1. **Start services**: `docker compose up -d` or run services directly
2. **Change admin password**: Log in and update immediately
3. **Configure users**: Create additional users as needed
4. **Set up playlists**: Import or create playlists
5. **Configure transcodings**: Adjust transcoding profiles for your needs
