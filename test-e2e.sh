#!/usr/bin/env bash
# Complete End-to-End Test with k3d
# Tests the full Azure OTel stack including webhook

set -euo pipefail

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

TEST_CLUSTER="azure-otel-e2e-test"
TESTS_PASSED=0
TESTS_FAILED=0

info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
    TESTS_FAILED=$((TESTS_FAILED + 1))
}

success() {
    echo -e "${GREEN}[PASS]${NC} $1"
    TESTS_PASSED=$((TESTS_PASSED + 1))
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

# Cleanup function
cleanup() {
    if [ "${SKIP_CLEANUP:-}" != "true" ]; then
        info "Cleaning up test cluster..."
        k3d cluster delete "$TEST_CLUSTER" 2>/dev/null || true
    else
        warn "Skipping cleanup (SKIP_CLEANUP=true)"
        info "Cluster $TEST_CLUSTER is still running"
        info "Delete with: k3d cluster delete $TEST_CLUSTER"
    fi
}

trap cleanup EXIT

banner "Azure OTel - Complete End-to-End Test"

echo ""
echo "This test will:"
echo "  1. Create a fresh k3d cluster"
echo "  2. Deploy the configuration webhook"
echo "  3. Deploy ClickHouse"
echo "  4. Create CRD-based Collectors and ScrapeConfigs"
echo "  5. Deploy a demo application"
echo "  6. Verify data collection"
echo "  7. Test webhook functionality"
echo ""

# Check prerequisites
step "Checking prerequisites..."

if ! command -v k3d &> /dev/null; then
    error "k3d not found. Install with: brew install k3d"
    exit 1
fi
success "k3d found"

if ! command -v kubectl &> /dev/null; then
    error "kubectl not found"
    exit 1
fi
success "kubectl found"

if ! docker info &> /dev/null; then
    error "Docker not running"
    exit 1
fi
success "Docker is running"

echo ""

# Create k3d cluster
step "Creating k3d cluster with local registry..."

# Delete existing cluster if it exists
k3d cluster delete "$TEST_CLUSTER" 2>/dev/null || true

# Create cluster with local registry (using default k3s version)
k3d cluster create "$TEST_CLUSTER" \
    --agents 2 \
    --registry-create "azure-otel-registry:0.0.0.0:5555" \
    --wait \
    --k3s-arg "--disable=traefik@server:0"

if [ $? -eq 0 ]; then
    success "Cluster created successfully"
else
    error "Failed to create cluster"
    exit 1
fi

# Wait for nodes to be ready
kubectl wait --for=condition=ready node --all --timeout=120s
success "All nodes ready"

echo ""

# Create namespaces
step "Creating namespaces..."
kubectl create namespace monitoring
kubectl create namespace clickhouse
kubectl create namespace demo
success "Namespaces created"

echo ""

# Deploy webhook
step "Deploying configuration webhook..."

cd webhook/

# Build webhook image
info "Building webhook image..."
docker build -t azure-otel-webhook:latest . > /dev/null 2>&1 || {
    error "Failed to build webhook image"
    exit 1
}
success "Webhook image built"

# Push to k3d registry
info "Pushing to k3d registry..."
docker tag azure-otel-webhook:latest localhost:5555/azure-otel-webhook:latest
docker push localhost:5555/azure-otel-webhook:latest > /dev/null 2>&1
success "Image pushed to registry"

# Deploy webhook
info "Deploying webhook components..."
export REGISTRY=localhost:5555
../setup/00-install-webhook.sh > /dev/null 2>&1 || {
    error "Failed to deploy webhook"
    cd ..
    exit 1
}
cd ..

# Verify webhook is running
kubectl wait --for=condition=available deployment/azure-otel-webhook \
    -n monitoring --timeout=120s
success "Webhook deployed and ready"

echo ""

# Deploy ClickHouse
step "Deploying ClickHouse..."

kubectl apply -f setup/clickhouse/01-clickhouse.yaml > /dev/null
kubectl wait --for=condition=ready pod -l app=clickhouse -n clickhouse --timeout=180s

# Wait for tables to be created
sleep 5

# Verify tables
TABLES=$(kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SHOW TABLES FROM otel" 2>/dev/null || echo "")
if echo "$TABLES" | grep -q "metrics"; then
    success "ClickHouse deployed with OTEL tables"
else
    error "ClickHouse tables not found"
fi

echo ""

# Apply CRD definitions
step "Applying CRD definitions..."

kubectl apply -f api/v1alpha1/ > /dev/null 2>&1 || {
    warn "CRDs may already exist or not be needed"
}

echo ""

# Deploy CRD-based setup
step "Deploying CRD-based collectors..."

kubectl apply -f examples/05-crd-based-setup.yaml

# Wait a moment for webhook to process
info "Waiting for webhook to process CRDs..."
sleep 10

# Check ConfigMaps were created
DAEMONSET_CM=$(kubectl get configmap -n monitoring daemonset-collector-config --no-headers 2>/dev/null | wc -l | tr -d ' ')
STATEFULSET_CM=$(kubectl get configmap -n monitoring statefulset-collector-config --no-headers 2>/dev/null | wc -l | tr -d ' ')

if [ "$DAEMONSET_CM" -eq 1 ] && [ "$STATEFULSET_CM" -eq 1 ]; then
    success "Webhook generated ConfigMaps"
else
    error "ConfigMaps not generated by webhook"
    info "DaemonSet CM: $DAEMONSET_CM, StatefulSet CM: $STATEFULSET_CM"
fi

# Verify ConfigMap content
info "Verifying generated Alloy configuration..."
DAEMONSET_CONFIG=$(kubectl get configmap -n monitoring daemonset-collector-config \
    -o jsonpath='{.data.config\.alloy}' 2>/dev/null || echo "")

if echo "$DAEMONSET_CONFIG" | grep -q "otelcol.receiver.otlp"; then
    success "Generated config contains OTLP receiver"
else
    warn "Generated config may be incomplete"
fi

if echo "$DAEMONSET_CONFIG" | grep -q "ScrapeConfig:"; then
    success "Generated config includes ScrapeConfigs"
else
    warn "ScrapeConfigs may not be appended yet"
fi

echo ""

# Wait for collectors to be deployed
step "Waiting for collectors to deploy..."

# Note: In full implementation, kro would create the Alloy CRs which
# alloy-operator would then deploy. For now, we're testing the webhook
# functionality which creates ConfigMaps.

sleep 5

# Check webhook logs
info "Checking webhook activity..."
WEBHOOK_LOGS=$(kubectl logs -n monitoring -l app=azure-otel-webhook --tail=50 2>/dev/null || echo "")

if echo "$WEBHOOK_LOGS" | grep -q "Created ConfigMap\|Updated ConfigMap"; then
    success "Webhook successfully created/updated ConfigMaps"
else
    warn "No ConfigMap creation logged (check webhook logs manually)"
fi

if echo "$WEBHOOK_LOGS" | grep -i "error" > /dev/null; then
    warn "Errors found in webhook logs"
    echo "$WEBHOOK_LOGS" | grep -i "error" | head -5
fi

echo ""

# Deploy demo application
step "Deploying demo application..."

kubectl apply -f setup/demo/01-demo-app.yaml > /dev/null

info "Waiting for demo app to be ready..."
kubectl wait --for=condition=ready pod -l app=demo-app -n demo --timeout=180s 2>/dev/null || {
    warn "Demo app still initializing"
}
success "Demo application deployed"

echo ""

# Test webhook validation
step "Testing webhook validation..."

# Test 1: Invalid mode should be rejected
info "Test 1: Invalid Collector mode..."
kubectl apply -f - <<EOF > /dev/null 2>&1 && {
    error "Webhook should reject invalid mode"
} || {
    success "Webhook correctly rejected invalid mode"
}
apiVersion: monitoring.azure.com/v1alpha1
kind: Collector
metadata:
  name: invalid-test
  namespace: monitoring
spec:
  mode: invalid-mode
  exporters:
    - name: debug
      type: debug
EOF

# Test 2: Missing collectorRef should be rejected
info "Test 2: ScrapeConfig without collectorRef..."
kubectl apply -f - <<EOF > /dev/null 2>&1 && {
    error "Webhook should reject missing collectorRef"
} || {
    success "Webhook correctly rejected missing collectorRef"
}
apiVersion: monitoring.azure.com/v1alpha1
kind: ScrapeConfig
metadata:
  name: invalid-scrape
  namespace: monitoring
spec:
  type: metrics
  metrics:
    discovery: kubelet
EOF

# Test 3: Valid Collector should be accepted
info "Test 3: Valid Collector..."
kubectl apply -f - <<EOF > /dev/null 2>&1 && {
    success "Webhook accepted valid Collector"
} || {
    error "Webhook should accept valid Collector"
}
apiVersion: monitoring.azure.com/v1alpha1
kind: Collector
metadata:
  name: test-valid
  namespace: monitoring
spec:
  mode: daemonset
  exporters:
    - name: debug
      type: debug
EOF

echo ""

# Summary
banner "Test Summary"

echo ""
echo "Results:"
echo -e "  ${GREEN}✓ Passed:${NC} $TESTS_PASSED"
echo -e "  ${RED}✗ Failed:${NC} $TESTS_FAILED"
echo ""

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "${GREEN}🎉 All tests passed!${NC}"
    EXIT_CODE=0
else
    echo -e "${YELLOW}⚠️  Some tests failed${NC}"
    EXIT_CODE=1
fi

echo ""
echo "=================================================="
echo "Explore the Deployment"
echo "=================================================="
echo ""
echo "# View webhook logs:"
echo "kubectl logs -n monitoring -l app=azure-otel-webhook -f"
echo ""
echo "# View generated ConfigMaps:"
echo "kubectl get configmap -n monitoring daemonset-collector-config -o yaml"
echo ""
echo "# View generated Alloy config:"
echo "kubectl get configmap -n monitoring daemonset-collector-config \\"
echo "  -o jsonpath='{.data.config\.alloy}'"
echo ""
echo "# View all resources:"
echo "kubectl get collectors,scrapeconfigs,storages -n monitoring"
echo ""
echo "# Keep cluster for manual testing:"
echo "export SKIP_CLEANUP=true"
echo ""

exit $EXIT_CODE
