#!/usr/bin/env bash
# Azure OTel - Deployment Validation Script
# Tests and validates the complete deployment

set -euo pipefail

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

PASS=0
FAIL=0
WARN=0

info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
    WARN=$((WARN + 1))
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
    FAIL=$((FAIL + 1))
}

success() {
    echo -e "${GREEN}[PASS]${NC} $1"
    PASS=$((PASS + 1))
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

check_command() {
    if command -v "$1" &> /dev/null; then
        success "$1 is installed"
        return 0
    else
        error "$1 is not installed"
        return 1
    fi
}

check_namespace() {
    local ns=$1
    if kubectl get namespace "$ns" &> /dev/null; then
        success "Namespace $ns exists"
        return 0
    else
        error "Namespace $ns does not exist"
        return 1
    fi
}

check_pods_ready() {
    local ns=$1
    local selector=$2
    local expected=$3

    local ready=$(kubectl get pods -n "$ns" -l "$selector" --field-selector=status.phase=Running --no-headers 2>/dev/null | wc -l | tr -d ' ')

    if [ "$ready" -ge "$expected" ]; then
        success "At least $expected pods ready in $ns with selector $selector (found $ready)"
        return 0
    else
        error "Expected at least $expected pods ready in $ns with selector $selector, found $ready"
        return 1
    fi
}

check_service_exists() {
    local ns=$1
    local name=$2

    if kubectl get service -n "$ns" "$name" &> /dev/null; then
        success "Service $name exists in namespace $ns"
        return 0
    else
        error "Service $name does not exist in namespace $ns"
        return 1
    fi
}

check_clickhouse_data() {
    local table=$1

    info "Checking data in ClickHouse table: $table"

    # Try to query ClickHouse
    local count=$(kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SELECT count() FROM otel.$table" 2>/dev/null || echo "0")

    if [ "$count" != "0" ] && [ "$count" -gt 0 ] 2>/dev/null; then
        success "ClickHouse table otel.$table has $count rows"
        return 0
    else
        warn "ClickHouse table otel.$table has no data yet (this is normal if just deployed)"
        return 1
    fi
}

test_clickhouse_connectivity() {
    info "Testing ClickHouse connectivity"

    if kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SELECT 1" &> /dev/null; then
        success "ClickHouse is accessible and responding"
        return 0
    else
        error "Cannot connect to ClickHouse"
        return 1
    fi
}

test_otlp_endpoint() {
    local ns=$1
    local service=$2
    local port=$3

    info "Testing OTLP endpoint $service:$port in namespace $ns"

    # Run a test pod to check connectivity
    if kubectl run -it --rm debug-otlp-test --image=curlimages/curl --restart=Never -- \
        curl -v -m 5 "http://${service}.${ns}.svc.cluster.local:${port}/v1/traces" 2>&1 | grep -q "200\|404"; then
        success "OTLP endpoint $service:$port is accessible"
        return 0
    else
        warn "OTLP endpoint $service:$port may not be accessible (this is normal for receivers)"
        return 1
    fi
}

banner "Azure OTel - Deployment Validation"

echo ""
echo "This script validates your Azure OTel deployment by checking:"
echo "  1. Required tools are installed"
echo "  2. Namespaces exist"
echo "  3. Pods are running"
echo "  4. Services are accessible"
echo "  5. Data is flowing to ClickHouse"
echo ""
echo "Starting validation..."
echo ""

# ==========================================
# Step 1: Check Prerequisites
# ==========================================
step "Step 1/7: Checking prerequisites..."

check_command kubectl
check_command k3d || warn "k3d not installed (only needed for local dev)"

# Check cluster connectivity
if kubectl cluster-info &> /dev/null; then
    success "kubectl can connect to cluster"
else
    error "kubectl cannot connect to cluster"
    exit 1
fi

echo ""

# ==========================================
# Step 2: Check Namespaces
# ==========================================
step "Step 2/7: Checking namespaces..."

check_namespace monitoring
check_namespace clickhouse
check_namespace demo

echo ""

# ==========================================
# Step 3: Check Core Components
# ==========================================
step "Step 3/7: Checking core components..."

# Check kro
if kubectl get crd resourcegraphdefinitions.kro.run &> /dev/null; then
    success "kro CRD is installed"
else
    warn "kro CRD not found (advanced features may not work)"
fi

# Check alloy-operator
if kubectl get deployment -n monitoring alloy-operator-controller-manager &> /dev/null; then
    success "alloy-operator is deployed"
    check_pods_ready monitoring "app.kubernetes.io/name=alloy-operator" 1
else
    warn "alloy-operator not found"
fi

echo ""

# ==========================================
# Step 4: Check Collectors
# ==========================================
step "Step 4/7: Checking collectors..."

# Check DaemonSet collector
if kubectl get daemonset -n monitoring daemonset-collector &> /dev/null; then
    success "DaemonSet collector exists"
    local desired=$(kubectl get daemonset -n monitoring daemonset-collector -o jsonpath='{.status.desiredNumberScheduled}')
    local ready=$(kubectl get daemonset -n monitoring daemonset-collector -o jsonpath='{.status.numberReady}')
    if [ "$ready" -ge "$((desired / 2))" ]; then
        success "DaemonSet collector has $ready/$desired pods ready"
    else
        error "DaemonSet collector has only $ready/$desired pods ready"
    fi
else
    warn "DaemonSet collector not found"
fi

# Check StatefulSet collector
if kubectl get statefulset -n monitoring statefulset-collector &> /dev/null; then
    success "StatefulSet collector exists"
    check_pods_ready monitoring "app=statefulset-collector" 1
    check_service_exists monitoring statefulset-collector
else
    warn "StatefulSet collector not found (optional)"
fi

echo ""

# ==========================================
# Step 5: Check ClickHouse
# ==========================================
step "Step 5/7: Checking ClickHouse..."

if kubectl get statefulset -n clickhouse clickhouse &> /dev/null; then
    success "ClickHouse StatefulSet exists"
    check_pods_ready clickhouse "app=clickhouse" 1
    check_service_exists clickhouse clickhouse
    test_clickhouse_connectivity

    # Wait a moment for tables to be created
    sleep 2

    # Check tables
    info "Checking ClickHouse tables..."
    if kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SHOW TABLES FROM otel" &> /dev/null; then
        local tables=$(kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SHOW TABLES FROM otel" 2>/dev/null)
        if echo "$tables" | grep -q "metrics"; then
            success "ClickHouse table otel.metrics exists"
        else
            warn "ClickHouse table otel.metrics not found"
        fi
        if echo "$tables" | grep -q "logs"; then
            success "ClickHouse table otel.logs exists"
        else
            warn "ClickHouse table otel.logs not found"
        fi
    fi
else
    error "ClickHouse not deployed"
fi

echo ""

# ==========================================
# Step 6: Check Demo Application
# ==========================================
step "Step 6/7: Checking demo application..."

if kubectl get deployment -n demo demo-app &> /dev/null; then
    success "Demo app deployment exists"
    check_pods_ready demo "app=demo-app" 1
    check_service_exists demo demo-app
else
    warn "Demo app not found (optional)"
fi

if kubectl get deployment -n demo load-generator &> /dev/null; then
    success "Load generator deployment exists"
    check_pods_ready demo "app=load-generator" 1
else
    warn "Load generator not found (optional)"
fi

echo ""

# ==========================================
# Step 7: Check Data Flow
# ==========================================
step "Step 7/7: Checking data flow..."

info "Waiting 10 seconds for data to flow..."
sleep 10

check_clickhouse_data "metrics" || true
check_clickhouse_data "logs" || true

# Check collector logs for errors
info "Checking collector logs for errors..."
if kubectl logs -n monitoring -l app=daemonset-collector --tail=100 2>/dev/null | grep -i "error" > /dev/null; then
    warn "Found errors in DaemonSet collector logs"
    echo "Recent errors:"
    kubectl logs -n monitoring -l app=daemonset-collector --tail=20 2>/dev/null | grep -i "error" || true
else
    success "No errors found in DaemonSet collector logs"
fi

echo ""

# ==========================================
# Summary
# ==========================================
banner "Validation Summary"

echo ""
echo "Results:"
echo -e "  ${GREEN}✓ Passed:${NC} $PASS"
echo -e "  ${YELLOW}⚠ Warnings:${NC} $WARN"
echo -e "  ${RED}✗ Failed:${NC} $FAIL"
echo ""

if [ $FAIL -eq 0 ]; then
    echo -e "${GREEN}🎉 All critical checks passed!${NC}"
    EXIT_CODE=0
elif [ $FAIL -le 2 ]; then
    echo -e "${YELLOW}⚠️  Some checks failed but deployment may still work${NC}"
    EXIT_CODE=0
else
    echo -e "${RED}❌ Multiple critical checks failed${NC}"
    EXIT_CODE=1
fi

echo ""
echo "=================================================="
echo "Quick Commands"
echo "=================================================="
echo ""
echo "# View collector logs:"
echo "kubectl logs -n monitoring -l app=daemonset-collector -f"
echo ""
echo "# Query ClickHouse metrics:"
echo "kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query 'SELECT count() FROM otel.metrics'"
echo ""
echo "# Query ClickHouse logs:"
echo "kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query 'SELECT count() FROM otel.logs'"
echo ""
echo "# Check all pods:"
echo "kubectl get pods -A"
echo ""
echo "# Port-forward ClickHouse:"
echo "kubectl port-forward -n clickhouse svc/clickhouse 8123:8123"
echo ""

exit $EXIT_CODE
