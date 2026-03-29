# Rollback to Legacy Server

This document describes how to revert to the Java legacy Subsonic server if the Go cutover is rejected or required.

## When to Rollback

Rollback to the Java server if:
1. Go services are not functioning correctly
2. Critical issues discovered during initial cutover period
3. Performance significantly worse than expected
4. Major compatibility issues with existing Subsonic clients

## Pre-Rollback Checklist

- [ ] Document the specific reason for rollback
- [ ] Ensure Java server is ready to start
- [ ] Ensure Java database is backed up and accessible
- [ ] Verify Java configuration
- [ ] Communicate with users about planned rollback

## Rollback Procedure

### Step 1: Stop Go Services

```bash
cd subsonic-go
docker compose down
```

Wait for all containers to stop:

```bash
docker compose ps
```

### Step 2: Start Java Server

```bash
cd ../subsonic-main

# Option A: Run with Maven
mvn jetty:run

# Option B: Deploy WAR file
cp target/subsonic.war /path/to/tomcat/webapps/

# Option C: Use existing installation
# Start your existing Java service
```

Wait for Java to start (typically ~30 seconds).

### Step 3: Verify Java Server

```bash
curl "http://localhost:8080/rest/ping?v=1.13.0&c=test"
curl http://localhost:8080/
```

Expected:
- Ping returns `<subsonic-response status="ok">`
- Root returns HTML login page

### Step 4: Update Client Configuration

For Subsonic clients (DSub, Symfonium, etc.):

1. Update server URL in client settings if necessary
2. Test client connection to Java server
3. Verify:
   - Browsing works correctly
   - Playback works correctly
   - Playlists are accessible
   - Search returns expected results

### Step 5: Monitor

For 24-48 hours after rollback:
- Monitor for client complaints or errors
- Check application logs for exceptions
- Verify performance metrics are acceptable

## Data Preservation

The Go implementation uses a separate PostgreSQL database. The legacy Java server uses its own database (HSQLDB or configured external DB).

Since there is no live coexistence requirement:
- Go data is isolated in PostgreSQL
- Legacy Java data remains untouched in its original database
- No data loss occurs during rollback

## Switch Back to Go

If issues are resolved and you want to switch back:

```bash
# Stop Java server
# (kill Maven process or stop Tomcat)

# Start Go services
cd subsonic-go
docker compose up -d

# Monitor for another 24-48 hours
```

## Rollback Decision Matrix

| Scenario | Action | Risk |
|----------|--------|------|
| Go server won't start | Rollback to Java | Low |
| API incompatibility | Investigate first | Medium |
| Performance issues | Investigate first | Medium |
| Database issues | Investigate first | High |
| Critical bugs | Immediate rollback | High |
| User complaints | Rollback to Java | Medium |

## Common Issues

### Clients can't connect after rollback

- Clear DNS/ARP caches
- Verify network connectivity
- Check firewall rules

### Database mismatch errors

- Verify database schema
- Run any pending migrations
- Check database connection settings

### Performance worse after rollback

- Monitor resources
- Investigate Java tuning needs
- Check JVM memory settings

### Media files not found

- Verify media library mounts
- Check file permissions
- Confirm paths in Java configuration
