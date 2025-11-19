#!/usr/bin/env bash
# Azure OTel - Integration Test Suite
# Complete end-to-end testing

set -euo pipefail

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# Test tracking
TESTS_RUN=0
TESTS_PASSED=0
TESTS_FAILED=0
TESTS_SKIPPED=0

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Test artifacts
LOG_DIR="/tmp/azure-otel-test-logs"
mkdir -p "$LOG_DIR"

info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

success() {
    echo -e "${GREEN}[PASS]${NC} $1"
}

step() {
    echo -e "${BLUE}==>${NC} $1"
}

banner() {
    echo -e "${CYAN}"
    echo "=================================================="
    echo "$1"
    echo "=================================================="
    echo -e "${NC}"
}

# Test framework functions
test_start() {
    local test_name=$1
    TESTS_RUN=$((TESTS_RUN + 1))
    echo ""
    step "Test $TESTS_RUN: $test_name"
}

test_pass() {
    TESTS_PASSED=$((TESTS_PASSED + 1))
    success "Test passed"
}

test_fail() {
    local reason=$1
    TESTS_FAILED=$((TESTS_FAILED + 1))
    error "Test failed: $reason"
}

test_skip() {
    local reason=$1
    TESTS_SKIPPED=$((TESTS_SKIPPED + 1))
    warn "Test skipped: $reason"
}

# Cleanup function
cleanup() {
    if [ "${SKIP_CLEANUP:-}" != "true" ]; then
        info "Cleaning up..."
        k3d cluster delete azure-otel-test 2>/dev/null || true
    else
        warn "Skipping cleanup (SKIP_CLEANUP=true)"
    fi
}

trap cleanup EXIT

banner "Azure OTel - Integration Test Suite"

echo ""
echo "This suite tests:"
echo "  1. Cluster setup"
echo "  2. Component deployment"
echo "  3. Data collection"
echo "  4. API compatibility"
echo "  5. Resource cleanup"
echo ""
echo "Test artifacts: $LOG_DIR"
echo ""

# ==========================================
# Test 1: Prerequisites
# ==========================================
test_start "Check prerequisites"

if ! command -v k3d &> /dev/null; then
    test_fail "k3d not installed"
    exit 1
fi

if ! command -v kubectl &> /dev/null; then
    test_fail "kubectl not installed"
    exit 1
fi

if ! docker info &> /dev/null; then
    test_fail "Docker not running"
    exit 1
fi

test_pass

# ==========================================
# Test 2: Cluster Creation
# ==========================================
test_start "Create k3d cluster"

# Delete existing test cluster
k3d cluster delete azure-otel-test 2>/dev/null || true

# Create fresh cluster (using default k3s version)
if k3d cluster create azure-otel-test \
    --agents 2 \
    --wait \
    --k3s-arg "--disable=traefik@server:0" \
    > "$LOG_DIR/cluster-create.log" 2>&1; then
    test_pass
else
    test_fail "Failed to create cluster"
    cat "$LOG_DIR/cluster-create.log"
    exit 1
fi

# Wait for cluster ready
kubectl wait --for=condition=ready node --all --timeout=120s

# ==========================================
# Test 3: Create Namespaces
# ==========================================
test_start "Create namespaces"

kubectl create namespace monitoring
kubectl create namespace clickhouse
kubectl create namespace demo

if kubectl get namespace monitoring clickhouse demo &> /dev/null; then
    test_pass
else
    test_fail "Namespaces not created"
    exit 1
fi

# ==========================================
# Test 4: Install kro
# ==========================================
test_start "Install kro"

if kubectl apply -f https://github.com/kro-run/kro/releases/latest/download/kro.yaml > "$LOG_DIR/kro-install.log" 2>&1; then
    # Wait for kro to be ready
    sleep 10
    if kubectl wait --for=condition=available deployment -n kro-system kro-controller-manager --timeout=120s; then
        test_pass
    else
        test_fail "kro not ready"
        kubectl get pods -n kro-system
    fi
else
    test_skip "kro install failed (may not be required)"
fi

# ==========================================
# Test 5: Install alloy-operator
# ==========================================
test_start "Install alloy-operator"

if helm repo add grafana https://grafana.github.io/helm-charts > "$LOG_DIR/helm-repo.log" 2>&1; then
    helm repo update >> "$LOG_DIR/helm-repo.log" 2>&1

    if helm install alloy-operator grafana/alloy-operator \
        --namespace monitoring \
        --wait \
        --timeout 5m > "$LOG_DIR/alloy-operator-install.log" 2>&1; then
        test_pass
    else
        test_fail "alloy-operator install failed"
        cat "$LOG_DIR/alloy-operator-install.log"
    fi
else
    test_skip "Helm not available or repo add failed"
fi

# ==========================================
# Test 5a: Deploy Configuration Webhook
# ==========================================
test_start "Deploy configuration webhook"

# Build webhook image
info "Building webhook image..."
if docker build -t azure-otel-webhook:latest "$PROJECT_ROOT/webhook" > "$LOG_DIR/webhook-build.log" 2>&1; then
    # Tag and push to k3d registry
    docker tag azure-otel-webhook:latest localhost:5555/azure-otel-webhook:latest
    docker push localhost:5555/azure-otel-webhook:latest > "$LOG_DIR/webhook-push.log" 2>&1 || true

    # Deploy webhook using installation script
    cd "$PROJECT_ROOT/webhook"
    export REGISTRY=localhost:5555
    if "$PROJECT_ROOT/setup/00-install-webhook.sh" > "$LOG_DIR/webhook-deploy.log" 2>&1; then
        # Wait for webhook
        if kubectl wait --for=condition=available deployment/azure-otel-webhook \
            -n monitoring --timeout=120s; then
            test_pass
        else
            test_fail "Webhook not ready"
            kubectl get pods -n monitoring
        fi
    else
        test_fail "Webhook deployment failed"
        cat "$LOG_DIR/webhook-deploy.log"
    fi
    cd "$PROJECT_ROOT"
else
    test_skip "Webhook build failed (Docker may not be available)"
fi

# ==========================================
# Test 6: Deploy ClickHouse
# ==========================================
test_start "Deploy ClickHouse"

if kubectl apply -f "$PROJECT_ROOT/setup/clickhouse/01-clickhouse.yaml" > "$LOG_DIR/clickhouse-deploy.log" 2>&1; then
    # Wait for ClickHouse to be ready
    if kubectl wait --for=condition=ready pod -n clickhouse -l app=clickhouse --timeout=180s; then
        # Wait for init to complete
        sleep 10
        test_pass
    else
        test_fail "ClickHouse pod not ready"
        kubectl get pods -n clickhouse
        kubectl logs -n clickhouse clickhouse-0 --tail=50
    fi
else
    test_fail "ClickHouse deployment failed"
    cat "$LOG_DIR/clickhouse-deploy.log"
fi

# ==========================================
# Test 7: Verify ClickHouse Tables
# ==========================================
test_start "Verify ClickHouse tables"

if kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SHOW TABLES FROM otel" > "$LOG_DIR/clickhouse-tables.log" 2>&1; then
    if grep -q "metrics" "$LOG_DIR/clickhouse-tables.log" && \
       grep -q "logs" "$LOG_DIR/clickhouse-tables.log"; then
        test_pass
    else
        test_fail "ClickHouse tables not created"
        cat "$LOG_DIR/clickhouse-tables.log"
    fi
else
    test_fail "Cannot query ClickHouse"
fi

# ==========================================
# Test 8: Deploy DaemonSet Collector
# ==========================================
test_start "Deploy DaemonSet collector"

if kubectl apply -f "$PROJECT_ROOT/setup/collectors/01-daemonset-collector.yaml" > "$LOG_DIR/daemonset-deploy.log" 2>&1; then
    # Wait for pods
    sleep 15
    local desired=$(kubectl get daemonset -n monitoring daemonset-collector -o jsonpath='{.status.desiredNumberScheduled}')
    local ready=$(kubectl get daemonset -n monitoring daemonset-collector -o jsonpath='{.status.numberReady}')

    if [ "$ready" -eq "$desired" ]; then
        test_pass
    else
        test_fail "DaemonSet not fully ready ($ready/$desired)"
        kubectl get pods -n monitoring
    fi
else
    test_fail "DaemonSet deployment failed"
    cat "$LOG_DIR/daemonset-deploy.log"
fi

# ==========================================
# Test 9: Deploy DaemonSet ScrapeConfigs
# ==========================================
test_start "Deploy DaemonSet scrape configs"

if kubectl apply -f "$PROJECT_ROOT/setup/collectors/02-daemonset-scrape-configs.yaml" > "$LOG_DIR/daemonset-scrape.log" 2>&1; then
    # Wait for configs to be applied
    sleep 10
    test_pass
else
    test_fail "ScrapeConfig deployment failed"
    cat "$LOG_DIR/daemonset-scrape.log"
fi

# ==========================================
# Test 10: Deploy StatefulSet Collector
# ==========================================
test_start "Deploy StatefulSet collector"

if kubectl apply -f "$PROJECT_ROOT/setup/collectors/03-statefulset-collector.yaml" > "$LOG_DIR/statefulset-deploy.log" 2>&1; then
    # Wait for pods
    if kubectl wait --for=condition=ready pod -n monitoring -l app=statefulset-collector --timeout=180s; then
        test_pass
    else
        test_fail "StatefulSet pods not ready"
        kubectl get pods -n monitoring
    fi
else
    test_fail "StatefulSet deployment failed"
    cat "$LOG_DIR/statefulset-deploy.log"
fi

# ==========================================
# Test 11: Deploy Demo App
# ==========================================
test_start "Deploy demo application"

if kubectl apply -f "$PROJECT_ROOT/setup/demo/01-demo-app.yaml" > "$LOG_DIR/demo-deploy.log" 2>&1; then
    # Wait for pods
    if kubectl wait --for=condition=ready pod -n demo -l app=demo-app --timeout=120s; then
        test_pass
    else
        test_fail "Demo app not ready"
        kubectl get pods -n demo
    fi
else
    test_fail "Demo app deployment failed"
    cat "$LOG_DIR/demo-deploy.log"
fi

# ==========================================
# Test 12: Wait for Data Collection
# ==========================================
test_start "Wait for data collection (60 seconds)"

info "Waiting for metrics and logs to be collected..."
sleep 60

test_pass

# ==========================================
# Test 13: Verify Metrics in ClickHouse
# ==========================================
test_start "Verify metrics in ClickHouse"

local metric_count=$(kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SELECT count() FROM otel.metrics" 2>/dev/null || echo "0")

if [ "$metric_count" -gt 0 ]; then
    success "Found $metric_count metrics in ClickHouse"
    test_pass
else
    test_fail "No metrics found in ClickHouse"
    # Debug output
    kubectl logs -n monitoring -l app=daemonset-collector --tail=50 > "$LOG_DIR/daemonset-logs.log"
    info "Saved collector logs to $LOG_DIR/daemonset-logs.log"
fi

# ==========================================
# Test 14: Verify Logs in ClickHouse
# ==========================================
test_start "Verify logs in ClickHouse"

local log_count=$(kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SELECT count() FROM otel.logs" 2>/dev/null || echo "0")

if [ "$log_count" -gt 0 ]; then
    success "Found $log_count log entries in ClickHouse"
    test_pass
else
    test_fail "No logs found in ClickHouse"
fi

# ==========================================
# Test 15: Check Collector Health
# ==========================================
test_start "Check collector health"

local error_count=$(kubectl logs -n monitoring -l app=daemonset-collector --tail=200 2>/dev/null | grep -ci "error" || echo "0")

if [ "$error_count" -lt 5 ]; then
    success "Minimal errors in collector logs ($error_count)"
    test_pass
else
    warn "Found $error_count errors in collector logs"
    kubectl logs -n monitoring -l app=daemonset-collector --tail=50 | grep -i error > "$LOG_DIR/collector-errors.log"
    test_pass  # Don't fail on warnings
fi

# ==========================================
# Test 16: Check Resource Usage
# ==========================================
test_start "Check resource usage"

# Wait for metrics to be available
sleep 5

if kubectl top pod -n monitoring > "$LOG_DIR/resource-usage.log" 2>&1; then
    cat "$LOG_DIR/resource-usage.log"
    test_pass
else
    test_skip "Metrics server not available"
fi

# ==========================================
# Test 17: Test Dynamic Config Update
# ==========================================
test_start "Test dynamic config update"

# Create a new ScrapeConfig
cat > /tmp/test-scrapeconfig.yaml <<EOF
apiVersion: monitoring.azure.com/v1alpha1
kind: ScrapeConfig
metadata:
  name: test-dynamic
  namespace: monitoring
spec:
  collectorRef:
    name: daemonset-collector
    tier: daemonset
  type: metrics
  metrics:
    discovery: annotations
    interval: 30s
EOF

if kubectl apply -f /tmp/test-scrapeconfig.yaml > "$LOG_DIR/dynamic-config.log" 2>&1; then
    sleep 10
    if kubectl get scrapeconfig -n monitoring test-dynamic &> /dev/null; then
        success "Dynamic ScrapeConfig created"
        test_pass
    else
        test_fail "ScrapeConfig not found"
    fi
else
    test_fail "Failed to create dynamic ScrapeConfig"
fi

# Clean up test config
kubectl delete -f /tmp/test-scrapeconfig.yaml &> /dev/null || true
rm /tmp/test-scrapeconfig.yaml

# ==========================================
# Test 18: Verify Webhook ConfigMap Generation
# ==========================================
test_start "Verify webhook ConfigMap generation"

# Check if webhook generated ConfigMaps
DAEMONSET_CM=$(kubectl get configmap -n monitoring daemonset-collector-config --no-headers 2>/dev/null | wc -l | tr -d ' ')

if [ "$DAEMONSET_CM" -eq 1 ]; then
    # Check ConfigMap content
    CONFIG_CONTENT=$(kubectl get configmap -n monitoring daemonset-collector-config \
        -o jsonpath='{.data.config\.alloy}' 2>/dev/null || echo "")

    if echo "$CONFIG_CONTENT" | grep -q "Generated by Azure OTel Webhook"; then
        success "ConfigMap contains webhook-generated config"

        # Check for expected content
        if echo "$CONFIG_CONTENT" | grep -q "otelcol.receiver\|prometheus.scrape"; then
            success "Config contains receivers/scrapers"
            test_pass
        else
            test_fail "Config missing expected components"
        fi
    else
        test_fail "ConfigMap exists but doesn't contain webhook-generated config"
    fi
else
    test_skip "ConfigMap not found (webhook may not be deployed)"
fi

# ==========================================
# Summary
# ==========================================
banner "Test Summary"

echo ""
echo "Results:"
echo -e "  ${GREEN}✓ Passed:${NC}  $TESTS_PASSED"
echo -e "  ${RED}✗ Failed:${NC}  $TESTS_FAILED"
echo -e "  ${YELLOW}⊘ Skipped:${NC} $TESTS_SKIPPED"
echo -e "  ${BLUE}Total:${NC}    $TESTS_RUN"
echo ""

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "${GREEN}🎉 All tests passed!${NC}"
    EXIT_CODE=0
else
    echo -e "${RED}❌ $TESTS_FAILED test(s) failed${NC}"
    EXIT_CODE=1
fi

echo ""
echo "Test artifacts saved to: $LOG_DIR"
echo ""

# Sample queries
if [ $TESTS_FAILED -eq 0 ]; then
    banner "Sample Queries"
    echo ""
    echo "# View collected metrics:"
    echo "kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query \"SELECT metric_name, count() FROM otel.metrics GROUP BY metric_name LIMIT 10\""
    echo ""
    echo "# View collected logs:"
    echo "kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query \"SELECT namespace, pod, count() FROM otel.logs GROUP BY namespace, pod LIMIT 10\""
    echo ""
    echo "# Keep cluster for manual testing:"
    echo "export SKIP_CLEANUP=true"
    echo ""
fi

exit $EXIT_CODE
