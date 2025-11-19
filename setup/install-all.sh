#!/usr/bin/env bash
# Master Installation Script for Azure OTel Demo Environment

set -euo pipefail

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

step() {
    echo -e "${BLUE}==>${NC} $1"
}

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "=================================================="
echo "Azure OTel - Complete Demo Installation"
echo "=================================================="
echo ""

# Step 1: Install dependencies
step "Step 1/6: Installing kro and alloy-operator..."
"${SCRIPT_DIR}/00-install-deps.sh"
echo ""

# Step 2: Install webhook
step "Step 2/6: Installing configuration webhook..."
"${SCRIPT_DIR}/00-install-webhook.sh" || {
    warn "Webhook installation failed, continuing without webhook"
    warn "CRD-based deployment will not work without webhook"
}
echo ""

# Step 3: Deploy ClickHouse
step "Step 3/6: Deploying ClickHouse..."
kubectl apply -f "${SCRIPT_DIR}/clickhouse/01-clickhouse.yaml"

info "Waiting for ClickHouse to be ready..."
kubectl wait --for=condition=ready pod -l app=clickhouse -n clickhouse --timeout=300s || {
    error "ClickHouse installation timed out"
    exit 1
}
info "ClickHouse is ready"
echo ""

# Step 4: Deploy collectors
step "Step 4/6: Deploying collectors..."

info "Deploying DaemonSet collector..."
kubectl apply -f "${SCRIPT_DIR}/collectors/01-daemonset-collector.yaml"
kubectl apply -f "${SCRIPT_DIR}/collectors/02-daemonset-scrape-configs.yaml"

info "Deploying StatefulSet collector..."
kubectl apply -f "${SCRIPT_DIR}/collectors/03-statefulset-collector.yaml"
kubectl apply -f "${SCRIPT_DIR}/collectors/04-statefulset-scrape-configs.yaml"

info "Waiting for collectors to be ready..."
sleep 10
kubectl wait --for=condition=ready pod -l app=daemonset-collector -n monitoring --timeout=300s 2>/dev/null || true
kubectl wait --for=condition=ready pod -l app=statefulset-collector -n monitoring --timeout=300s 2>/dev/null || true
info "Collectors deployed"
echo ""

# Step 5: Deploy demo applications
step "Step 5/6: Deploying demo applications..."
kubectl apply -f "${SCRIPT_DIR}/demo/01-demo-app.yaml"

info "Waiting for demo apps to be ready..."
kubectl wait --for=condition=ready pod -l app=demo-app -n demo --timeout=300s || {
    warn "Demo app may still be initializing (Go modules download)"
}
info "Demo applications deployed"
echo ""

# Step 6: Verify installation
step "Step 6/6: Verifying installation..."
echo ""

echo "Namespace: monitoring"
kubectl get pods -n monitoring
echo ""

echo "Namespace: demo"
kubectl get pods -n demo
echo ""

echo "Namespace: clickhouse"
kubectl get pods -n clickhouse
echo ""

info "Installation complete!"
echo ""
echo "=================================================="
echo "Quick Access Commands"
echo "=================================================="
echo ""
echo "# Access ClickHouse:"
echo "kubectl port-forward -n clickhouse svc/clickhouse 8123:8123"
echo "curl -G 'http://localhost:8123/' --data-urlencode 'query=SELECT count() FROM otel.metrics'"
echo ""
echo "# Access demo app:"
echo "kubectl port-forward -n demo svc/demo-app 8080:80"
echo "curl http://localhost:8080/"
echo ""
echo "# View collector logs:"
echo "kubectl logs -n monitoring -l app=daemonset-collector -f"
echo "kubectl logs -n monitoring -l app=statefulset-collector -f"
echo ""
echo "# Query telemetry data:"
echo "See setup/README.md for example ClickHouse queries"
echo ""
echo "=================================================="
echo "Next Steps"
echo "=================================================="
echo ""
echo "1. Wait 2-3 minutes for data to start flowing"
echo "2. Query ClickHouse to see metrics/logs/traces"
echo "3. Check setup/README.md for example queries"
echo "4. Add Grafana for visualization (optional)"
echo ""
