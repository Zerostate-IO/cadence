# Subsonic Go Release Runbook

This runbook describes the complete procedure for deploying Subsonic Go as a fresh server, pointing it at a media library, and validating the system is ready for production cutover.

## Quick Start

```bash
git clone https://github.com/legend/subsonic.git
cd subsonic/subsonic-go
cp config/local.example.yaml config/local.yaml
docker compose up -d
docker compose logs -f
docker compose exec worker /app/import run
open http://localhost:8080
```

---

## Prerequisites

- Docker 24.0+ and Docker Compose 2.20+
- Media library accessible via filesystem mount (local, NAS, or network storage)
- PostgreSQL 16 (container or external)
- ffmpeg (for transcoding support)
- Go 1.22+ (for local builds)

Verify prerequisites:

```bash
docker --version
docker compose version
ffmpeg -version
go version
```

---

## Step 1: Fresh Server Setup

### System Requirements

| Component | Minimum | Recommended |
|-----------|---------|-------------|
| CPU | 2 cores | 4+ cores |
| RAM | 2 GB | 4+ GB |
| Disk | 10 GB | 50+ GB (for cache) |

### Clone and Configure

```bash
git clone https://github.com/legend/subsonic.git
cd subsonic/subsonic-go
cp config/local.example.yaml config/local.yaml
```

Edit `config/local.yaml` or export equivalent environment variables for the checked-in compose flow:

```bash
export DB_HOST=postgres
export DB_NAME=subsonic
export DB_USER=subsonic
export DB_PASSWORD=your-secure-password
export STORAGE_PROVIDER=local
export MEDIA_PATHS=/music
export SESSION_SECRET=your-32-plus-char-secret
```

---

## Step 2: Library Mounting

### Local/NAS Storage

Configure volume mounts in `docker-compose.override.yml`:

```yaml
services:
  core-app:
    volumes:
      - /path/to/your/music:/music:ro
  media-service:
    volumes:
      - /path/to/your/music:/music:ro
  worker:
    volumes:
      - /path/to/your/music:/music:ro
```

### Multiple Libraries

```yaml
volumes:
  - /media/music:/music:ro
  - /media/videos:/videos:ro
  - /media/podcasts:/podcasts:ro
```

Set environment:

```bash
export MEDIA_PATHS=/music,/videos,/podcasts
```

### S3 Object Storage

For S3-compatible storage (AWS S3, MinIO, Backblaze B2):

```bash
export STORAGE_PROVIDER=s3
export S3_BUCKET=my-media-bucket
export AWS_ACCESS_KEY_ID=your-access-key
export AWS_SECRET_ACCESS_KEY=your-secret-key
```

---

## Step 3: Bootstrap and Import

### Start Infrastructure

```bash
docker compose up -d postgres
docker compose logs -f postgres
# Wait for: "database system is ready to accept connections"
docker compose up -d
```

### Run Bootstrap

```bash
docker compose exec worker /app/import run
```

Bootstrap performs:
1. Database migrations (creates schema)
2. Creates default admin user
3. Registers media folders from MEDIA_PATHS
4. Creates default transcoding profiles
5. Scans media library for metadata
6. Indexes for search

### Default Credentials

| Field | Value |
|-------|-------|
| Username | admin |
| Password | admin |

**CRITICAL**: Change the admin password immediately after first login!

---

## Step 4: Verification

### Service Health Checks

```bash
docker compose ps
curl http://localhost:8080/health
curl http://localhost:8080/ready
docker compose exec -T media-service wget -qO- http://localhost:8081/health
docker compose exec -T worker wget -qO- http://localhost:8082/health
```

Expected response:
```json
{"status":"healthy","service":"core-app"}
```

### API Verification

```bash
curl "http://localhost:8080/rest/ping?v=1.13.0&c=test-client"
curl "http://localhost:8080/rest/getLicense?u=admin&p=admin&v=1.13.0&c=test-client"
curl "http://localhost:8080/rest/getMusicFolders?u=admin&p=admin&v=1.13.0&c=test-client"
```

### UI Verification

```bash
open http://localhost:8080
```

### Media Service Verification

```bash
docker compose exec -T media-service wget -qS \
  --header="X-Subsonic-Username: admin" \
  --header="X-Subsonic-Client: runbook-check" \
  --header="X-Request-ID: runbook-check-coverart" \
  -O /dev/null \
  "http://localhost:8081/internal/coverArt?id=1&size=200"
docker compose exec -T media-service wget -qS \
  --header="X-Subsonic-Username: admin" \
  --header="X-Subsonic-Client: runbook-check" \
  --header="X-Request-ID: runbook-check-stream" \
  --header="Range: bytes=0-1023" \
  -O /dev/null \
  "http://localhost:8081/internal/stream?id=1"
```

---

## Step 5: Regression Gate

Run the full regression suite:

```bash
go test ./...
cd web && npm test
cd ..
bash ./scripts/regression-gate.sh --quick
./scripts/regression-gate.sh
```

Expected: All tests pass with summary showing 0 failures.

---

## Production Deployment Checklist

Before going live:

- [ ] Changed admin password from default
- [ ] Set secure SESSION_SECRET (32+ random characters)
- [ ] Configured HTTPS/TLS termination
- [ ] Set up database backups
- [ ] Configured log aggregation
- [ ] Verified all media paths accessible
- [ ] Tested streaming/playback from client apps
- [ ] Verified search returns expected results
- [ ] Tested playlist creation/management
- [ ] Verified cover art displays correctly

---

## Troubleshooting

### "no media paths configured"

Set MEDIA_PATHS environment variable:
```bash
export MEDIA_PATHS=/path/to/music
docker compose up -d
```

### "media path does not exist"

Verify volume mount:
```bash
docker compose exec core-app ls -la /music
```

### "database connection refused"

Wait for PostgreSQL:
```bash
docker compose logs postgres | grep "ready to accept"
```

### "authentication failed"

Verify user exists:
```bash
docker compose exec postgres psql -U subsonic -d subsonic -c "SELECT username FROM users;"
```
