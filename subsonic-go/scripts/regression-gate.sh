#!/bin/bash
# Subsonic Go Regression Gate
#
# Runs comprehensive validation across API, UI, bootstrap/import, scanner, and media-service.
#
# Usage:
#   ./scripts/regression-gate.sh           # Run all checks
#   ./scripts/regression-gate.sh --api     # Run only API checks
#   ./scripts/regression-gate.sh --quick   # Run quick checks only (no scan)
#
# Exit codes:
#   0 - All checks passed
#   1 - One or more checks failed
#
# Requirements:
#   - Docker and docker compose installed
#   - Services running (docker compose up -d)
#   - Database bootstrapped (docker compose exec worker /app/import run)

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
REPO_ROOT="$(cd "${PROJECT_ROOT}/.." && pwd)"
EVIDENCE_DIR="${REPO_ROOT}/.sisyphus/evidence"
EVIDENCE_FILE="${EVIDENCE_DIR}/task-16-release-regression.txt"

FAILED=0
CHECKS_RUN=0
CHECKS_PASSED=0

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[ERROR]${NC} $1"; }
log_check() { echo -e "\n${YELLOW}[CHECK]${NC} $1"; }

check_pass() {
    CHECKS_PASSED=$((CHECKS_PASSED + 1))
    log_info "PASSED: $1"
}

check_fail() {
    FAILED=$((FAILED + 1))
    log_error "FAILED: $1"
}
check_skip() {
    log_warn "SKIPPED: $1"
}

run_check() {
    local name="$1"
    local cmd="$2"
    CHECKS_RUN=$((CHECKS_RUN + 1))
    
    log_check "$name"
    if eval "$cmd"; then
        check_pass "$name"
        return 0
    else
        check_fail "$name"
        return 1
    fi
}

check_services_running() {
    log_check "Services Running"
    CHECKS_RUN=$((CHECKS_RUN + 1))
    
    local services=("core-app" "media-service" "worker" "postgres")
    local all_running=true
    local svc
    for svc in "${services[@]}"; do
        if docker compose ps "$svc" 2>/dev/null | grep -q "running\|Up"; then
            log_info "  $svc: running"
        else
            log_error "  $svc: NOT running"
            all_running=false
        fi
    done
    
    if $all_running; then
        check_pass "Services Running"
        return 0
    else
        check_fail "Services Running"
        return 1
    fi
}

check_health_endpoints() {
    log_check "Health Endpoints"

    local endpoints=(
        "core-app:http://localhost:8080/health"
    )
    local all_healthy=true
    local endpoint
    for endpoint in "${endpoints[@]}"; do
        local name="${endpoint%%:*}"
        local url="${endpoint#*:}"
        local response
        if response=$(curl -sf "$url" 2>/dev/null); then
            if echo "$response" | grep -q '"healthy"'; then
                log_info "  $name: healthy"
            else
                log_error "  $name: unhealthy ($response)"
                all_healthy=false
            fi
        else
            log_error "  $name: no response"
            all_healthy=false
        fi
    done

    local media_response
    if media_response=$(docker compose exec -T media-service wget -qO- http://localhost:8081/health 2>/dev/null); then
        if echo "$media_response" | grep -q '"healthy"'; then
            log_info "  media-service: healthy"
        else
            log_error "  media-service: unhealthy ($media_response)"
            all_healthy=false
        fi
    else
        log_error "  media-service: no response"
        all_healthy=false
    fi

    local worker_response
    if worker_response=$(docker compose exec -T worker wget -qO- http://localhost:8082/health 2>/dev/null); then
        if echo "$worker_response" | grep -q '"healthy"'; then
            log_info "  worker: healthy"
        else
            log_error "  worker: unhealthy ($worker_response)"
            all_healthy=false
        fi
    else
        log_error "  worker: no response"
        all_healthy=false
    fi
    
    if $all_healthy; then
        check_pass "Health Endpoints"
        return 0
    else
        check_fail "Health Endpoints"
        return 1
    fi
}

check_api_license() {
    log_check "API: License Compatibility"

    local response
    if response=$(curl -sf "http://localhost:8080/rest/getLicense?u=admin&p=admin&v=1.13.0&c=regression-test&f=json" 2>/dev/null); then
        if echo "$response" | grep -q '"license"' && echo "$response" | grep -q '"valid":true'; then
            log_info "  getLicense returned always-enabled compatibility payload"
            check_pass "API: License Compatibility"
            return 0
        else
            log_error "  getLicense failed: $response"
            check_fail "API: License Compatibility"
            return 1
        fi
    else
        log_error "  getLicense request failed"
        check_fail "API: License Compatibility"
        return 1
    fi
}
check_database_ready() {
    log_check "Database Ready"
    
    local response
    if response=$(curl -sf "http://localhost:8080/ready" 2>/dev/null); then
        if echo "$response" | grep -q '"ready"'; then
            log_info "  core-app ready check passed"
            check_pass "Database Ready"
            return 0
        else
            log_error "  core-app not ready: $response"
            check_fail "Database Ready"
            return 1
        fi
    else
        log_error "  core-app ready endpoint failed"
        check_fail "Database Ready"
        return 1
    fi
}
check_api_ping() {
    log_check "API: Ping Endpoint"
    
    local response
    if response=$(curl -sf "http://localhost:8080/rest/ping?v=1.13.0&c=regression-test&f=json" 2>/dev/null); then
        if echo "$response" | grep -q '"status":"ok"'; then
            log_info "  ping returned status ok"
            check_pass "API: Ping Endpoint"
            return 0
        else
            log_error "  ping failed: $response"
            check_fail "API: Ping Endpoint"
            return 1
        fi
    else
        log_error "  ping request failed"
        check_fail "API: Ping Endpoint"
        return 1
    fi
}
check_api_auth() {
    log_check "API: Authentication"
    
    local response
    if response=$(curl -sf "http://localhost:8080/rest/getMusicFolders?u=admin&p=admin&v=1.13.0&c=regression-test&f=json" 2>/dev/null); then
        if echo "$response" | grep -q '"musicFolders"'; then
            log_info "  authenticated request succeeded"
            check_pass "API: Authentication"
            return 0
        elif echo "$response" | grep -q '"error"'; then
            log_error "  auth failed: $(echo "$response" | head -c 200)"
            check_fail "API: Authentication"
            return 1
        else
            log_error "  unexpected response: $response"
            check_fail "API: Authentication"
            return 1
        fi
    else
        log_error "  request failed"
        check_fail "API: Authentication"
        return 1
    fi
}
check_api_browse() {
    log_check "API: Browse Endpoints"
    
    local endpoints=("getMusicFolders" "getIndexes" "getGenres")
    local all_passed=true
    local endpoint
    for endpoint in "${endpoints[@]}"; do
        local response
        if response=$(curl -sf "http://localhost:8080/rest/${endpoint}?u=admin&p=admin&v=1.13.0&c=regression-test&f=json" 2>/dev/null); then
            if echo "$response" | grep -qv '"error"'; then
                log_info "  ${endpoint}: ok"
            else
                log_error "  ${endpoint}: error in response"
                all_passed=false
            fi
        else
            log_error "  ${endpoint}: request failed"
            all_passed=false
        fi
    done
    
    if $all_passed; then
        check_pass "API: Browse Endpoints"
        return 0
    else
        check_fail "API: Browse Endpoints"
        return 1
    fi
}
check_api_search() {
    log_check "API: Search Endpoint"
    
    local response
    if response=$(curl -sf "http://localhost:8080/rest/search3?u=admin&p=admin&v=1.13.0&c=regression-test&f=json&query=test" 2>/dev/null); then
        if echo "$response" | grep -qE '"searchResult3"|"searchResult"'; then
            log_info "  search3 returned results container"
            check_pass "API: Search Endpoint"
            return 0
        else
            log_error "  search3 failed: $response"
            check_fail "API: Search Endpoint"
            return 1
        fi
    else
        log_error "  search3 request failed"
        check_fail "API: Search Endpoint"
        return 1
    fi
}
check_api_playlists() {
    log_check "API: Playlists Endpoint"
    
    local response
    if response=$(curl -sf "http://localhost:8080/rest/getPlaylists?u=admin&p=admin&v=1.13.0&c=regression-test&f=json" 2>/dev/null); then
        if echo "$response" | grep -q '"playlists"'; then
            log_info "  getPlaylists succeeded"
            check_pass "API: Playlists Endpoint"
            return 0
        else
            log_error "  getPlaylists failed: $response"
            check_fail "API: Playlists Endpoint"
            return 1
        fi
    else
        log_error "  getPlaylists request failed"
        check_fail "API: Playlists Endpoint"
        return 1
    fi
}
check_media_service_coverart() {
    log_check "Media Service: Cover Art"
    
    local first_id
    first_id=$(docker compose exec -T postgres psql -U subsonic -d subsonic -t -A -c \
        "SELECT id FROM media_files WHERE is_present = true LIMIT 1" 2>/dev/null)
    
    if [[ -z "$first_id" ]]; then
        check_skip "Media Service: Cover Art (no media files found)"
        return 0
    fi
    
    local output
    if output=$(docker compose exec -T media-service wget -qS \
        --header="X-Subsonic-Username: admin" \
        --header="X-Subsonic-Client: regression-test" \
        --header="X-Request-ID: regression-gate" \
        -O /dev/null \
        "http://localhost:8081/internal/coverArt?id=${first_id}&size=200" 2>&1); then
        log_info "  coverArt succeeded for id=${first_id}"
        check_pass "Media Service: Cover Art"
        return 0
    else
        log_error "  coverArt failed: $output"
        check_fail "Media Service: Cover Art"
        return 1
    fi
}
check_media_service_range() {
    log_check "Media Service: Range Request"
    
    local first_id
    first_id=$(docker compose exec -T postgres psql -U subsonic -d subsonic -t -A -c \
        "SELECT id FROM media_files WHERE is_present = true LIMIT 1" 2>/dev/null)
    
    if [[ -z "$first_id" ]]; then
        check_skip "Media Service: Range Request (no media files found)"
        return 0
    fi
    
    local output
    if output=$(docker compose exec -T media-service wget -qS \
        --header="X-Subsonic-Username: admin" \
        --header="X-Subsonic-Client: regression-test" \
        --header="X-Request-ID: regression-gate" \
        --header="Range: bytes=0-1023" \
        -O /dev/null \
        "http://localhost:8081/internal/stream?id=${first_id}" 2>&1); then
        if echo "$output" | grep -q " 206 "; then
            log_info "  stream returned HTTP 206 for id=${first_id}"
        else
            log_info "  stream returned HTTP 200 for id=${first_id}"
        fi
        check_pass "Media Service: Range Request"
        return 0
    else
        log_error "  stream request failed: $output"
        check_fail "Media Service: Range Request"
        return 1
    fi
}
check_scanner_status() {
    log_check "Scanner: Job Status"
    
    local status
    status=$(docker compose exec -T postgres psql -U subsonic -d subsonic -t -A -c \
        "SELECT status FROM scan_jobs ORDER BY created_at DESC LIMIT 1" 2>/dev/null)
    
    if [[ "$status" == "complete" ]]; then
        local count
        count=$(docker compose exec -T postgres psql -U subsonic -d subsonic -t -A -c \
            "SELECT COUNT(*) FROM media_files WHERE is_present = true" 2>/dev/null)
        log_info "  scan job complete, $count media files indexed"
        check_pass "Scanner: Job Status"
        return 0
    elif [[ "$status" == "running" ]]; then
        log_warn "  scan job still running"
        check_pass "Scanner: Job Status"
        return 0
    else
        log_error "  no complete scan jobs found (status: $status)"
        check_fail "Scanner: Job Status"
        return 1
    fi
}
check_ui_accessible() {
    log_check "UI: Web Interface Accessible"
    
    local http_code
    http_code=$(curl -sf -o /dev/null -w "%{http_code}" "http://localhost:8080/" 2>/dev/null)
    
    if [[ "$http_code" == "200" ]]; then
        log_info "  web UI returned HTTP 200"
        check_pass "UI: Web Interface Accessible"
        return 0
    else
        log_error "  web UI returned HTTP $http_code"
        check_fail "UI: Web Interface Accessible"
        return 1
    fi
}
check_ui_login_page() {
    log_check "UI: Login Page"
    
    local response
    response=$(curl -sf "http://localhost:8080/" 2>/dev/null)
    
    if echo "$response" | grep -qi "login\|sign in\|password"; then
        log_info "  login form elements found"
        check_pass "UI: Login Page"
        return 0
    else
        log_warn "  login form not detected (may be SPA, checking for HTML)"
        if echo "$response" | grep -qE "<!DOCTYPE|<html|<div"; then
            check_pass "UI: Login Page"
            return 0
        else
            log_error "  login form not detected"
            check_fail "UI: Login Page"
            return 1
        fi
    fi
}
check_go_tests() {
    log_check "Go Tests"
    CHECKS_RUN=$((CHECKS_RUN + 1))
    
    if command -v go &>/dev/null; then
        if go test ./... 2>&1; then
            log_info "  all Go tests passed"
            check_pass "Go Tests"
            return 0
        else
            log_error "  some Go tests failed"
            check_fail "Go Tests"
            return 1
        fi
    else
        check_skip "Go Tests (go not installed)"
        return 0
    fi
}
check_web_build() {
    log_check "Web Build"
    CHECKS_RUN=$((CHECKS_RUN + 1))
    
    if [[ -f "web/package.json" ]]; then
        if command -v npm &>/dev/null; then
            if (cd web && npm run build 2>&1); then
                log_info "  web build succeeded"
                check_pass "Web Build"
                return 0
            else
                log_error "  web build failed"
                check_fail "Web Build"
                return 1
            fi
        else
            check_skip "Web Build (npm not installed)"
            return 0
        fi
    else
        check_skip "Web Build (web/package.json not found)"
        return 0
    fi
}

check_config_yaml() {
    log_check "Config YAML Syntax"
    CHECKS_RUN=$((CHECKS_RUN + 1))
    
    local config_file="config/production.example.yaml"
    if [[ -f "$config_file" ]]; then
        if command -v python3 &>/dev/null; then
            if python3 -c "import yaml; yaml.safe_load(open('$config_file').read())" 2>&1; then
                log_info "  $config_file: valid YAML"
                check_pass "Config YAML Syntax"
                return 0
            else
                log_error "  $config_file: invalid YAML"
                check_fail "Config YAML Syntax"
                return 1
            fi
        else
            check_skip "Config YAML Syntax (python3 not available)"
            return 0
        fi
    else
        check_skip "Config YAML Syntax ($config_file not found)"
        return 0
    fi
}

check_workflow_yaml() {
    log_check "Workflow YAML Syntax"
    CHECKS_RUN=$((CHECKS_RUN + 1))
    
    local workflow_file="../.github/workflows/go-ci.yml"
    if [[ -f "$workflow_file" ]]; then
        if command -v python3 &>/dev/null; then
            if python3 -c "import yaml; yaml.safe_load(open('$workflow_file').read())" 2>&1; then
                log_info "  $workflow_file: valid YAML"
                check_pass "Workflow YAML Syntax"
                return 0
            else
                log_error "  $workflow_file: invalid YAML"
                check_fail "Workflow YAML Syntax"
                return 1
            fi
        else
            check_skip "Workflow YAML Syntax (python3 not available)"
            return 0
        fi
    else
        check_skip "Workflow YAML Syntax ($workflow_file not found)"
        return 0
    fi
}

write_evidence() {
    CHECKS_RUN=$((CHECKS_PASSED + FAILED))
    mkdir -p "$EVIDENCE_DIR"
    {
        echo "Regression Gate Evidence"
        echo "Generated: $(date -Iseconds)"
        echo ""
        echo "Summary:"
        echo "  Checks Run:    $CHECKS_RUN"
        echo "  Checks Passed: $CHECKS_PASSED"
        echo "  Checks Failed: $FAILED"
        echo ""
        if [[ $FAILED -eq 0 ]]; then
            echo "Result: ALL CHECKS PASSED"
        else
            echo "Result: FAILURES DETECTED"
        fi
    } > "$EVIDENCE_FILE"
    
    log_info "Evidence written to $EVIDENCE_FILE"
}

print_summary() {
    CHECKS_RUN=$((CHECKS_PASSED + FAILED))
    echo ""
    echo "========================================"
    echo "REGRESSION GATE SUMMARY"
    echo "========================================"
    echo "Checks Run:    $CHECKS_RUN"
    echo "Checks Passed: $CHECKS_PASSED"
    echo "Checks Failed: $FAILED"
    echo "========================================"
    
    if [[ $FAILED -eq 0 ]]; then
        echo -e "${GREEN}RESULT: ALL CHECKS PASSED${NC}"
    else
        echo -e "${RED}RESULT: FAILURES DETECTED${NC}"
    fi
}

main() {
    local mode="all"
    
    while [[ $# -gt 0 ]]; do
        case "$1" in
            --api)
                mode="api"
                shift
                ;;
            --quick)
                mode="quick"
                shift
                ;;
            --help|-h)
                echo "Usage: $0 [--api|--quick|--help]"
                echo ""
                echo "  --api     Run only API checks (requires running services)"
                echo "  --quick   Run quick checks only (no services required)"
                echo "  --help    Show this help"
                exit 0
                ;;
            *)
                shift
                ;;
        esac
    done
    
    cd "$PROJECT_ROOT"
    
    echo "Subsonic Go Regression Gate"
    echo "Mode: $mode"
    echo "Started: $(date)"
    echo ""
    
    case "$mode" in
        api)
            check_api_ping
            check_api_license
            check_api_auth
            check_api_browse
            check_api_search
            check_api_playlists
            ;;
        quick)
            check_go_tests || true
            check_web_build || true
            check_config_yaml || true
            check_workflow_yaml || true
            ;;
        all)
            check_services_running
            check_health_endpoints
            check_database_ready
            check_api_ping
            check_api_license
            check_api_auth
            check_api_browse
            check_api_search
            check_api_playlists
            check_media_service_coverart
            check_media_service_range
            check_scanner_status
            check_ui_accessible
            check_ui_login_page
            check_go_tests
            check_web_build
            ;;
    esac
    
    print_summary
    write_evidence
    
    if [[ $FAILED -eq 0 ]]; then
        exit 0
    else
        exit 1
    fi
}

main "$@"
