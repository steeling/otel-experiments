#!/usr/bin/env bash
# Deploy complete Azure OTel stack with ClickHouse integration

set -euo pipefail

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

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
    echo -e "${GREEN}[✓]${NC} $1"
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

banner "Azure OTel - Complete Deployment"

echo ""
echo "This will deploy:"
echo "  1. ClickHouse (storage backend for metrics, logs, traces)"
echo "  2. Pyroscope (storage backend for profiles)"
echo "  3. OpenTelemetry Collector Gateway (with ClickHouse exporter)"
echo "  4. Alloy DaemonSet (node-local collection + eBPF profiling)"
echo "  5. Alloy StatefulSet (cluster-wide receivers + pprof scraping)"
echo "  6. Grafana (visualization with pre-configured dashboards)"
echo "  7. Demo Application (metrics + traces + profiles)"
echo ""

# Check if kubectl is available
if ! command -v kubectl &> /dev/null; then
    error "kubectl not found. Please install kubectl."
    exit 1
fi

# Check cluster connectivity
if ! kubectl cluster-info &> /dev/null; then
    error "Cannot connect to Kubernetes cluster"
    exit 1
fi

success "Connected to Kubernetes cluster"

# ==========================================
# Step 1: Create Namespaces
# ==========================================
step "Step 1/6: Creating namespaces..."

kubectl create namespace monitoring --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace clickhouse --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace demo --dry-run=client -o yaml | kubectl apply -f -

success "Namespaces created"
echo ""

# ==========================================
# Step 2: Deploy ClickHouse
# ==========================================
step "Step 2/6: Deploying ClickHouse..."

kubectl apply -f "$PROJECT_ROOT/setup/clickhouse/01-clickhouse.yaml"

info "Waiting for ClickHouse to be ready (this may take 1-2 minutes)..."
kubectl wait --for=condition=ready pod -n clickhouse -l app=clickhouse --timeout=300s || {
    warn "ClickHouse pod not ready yet, continuing anyway..."
}

# Wait for ClickHouse to be fully initialized
sleep 10

# Verify database exists
if kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SELECT 1" &> /dev/null; then
    success "ClickHouse is ready"
else
    warn "ClickHouse may not be fully ready yet"
fi

echo ""

# ==========================================
# Step 3: Deploy Pyroscope
# ==========================================
step "Step 3/7: Deploying Pyroscope..."

kubectl apply -f "$SCRIPT_DIR/pyroscope/01-pyroscope.yaml"

info "Waiting for Pyroscope to be ready..."
kubectl wait --for=condition=ready pod -n monitoring -l app=pyroscope --timeout=180s || {
    warn "Pyroscope pod not ready yet, continuing anyway..."
}

success "Pyroscope deployed"
echo ""

# ==========================================
# Step 4: Deploy OTel Gateway
# ==========================================
step "Step 4/7: Deploying OpenTelemetry Collector Gateway..."

kubectl apply -f "$SCRIPT_DIR/otel-gateway/01-otel-gateway.yaml"

info "Waiting for OTel Gateway to be ready..."
kubectl wait --for=condition=available deployment -n monitoring otel-gateway --timeout=120s

success "OTel Gateway deployed"
echo ""

# ==========================================
# Step 5: Deploy Alloy DaemonSet
# ==========================================
step "Step 5/7: Deploying Alloy DaemonSet..."

kubectl apply -f "$SCRIPT_DIR/alloy/01-daemonset-alloy.yaml"

info "Waiting for Alloy DaemonSet to be ready..."
sleep 10

DESIRED=$(kubectl get daemonset -n monitoring alloy-daemonset -o jsonpath='{.status.desiredNumberScheduled}')
READY=$(kubectl get daemonset -n monitoring alloy-daemonset -o jsonpath='{.status.numberReady}')

if [ "$READY" -ge "$((DESIRED / 2))" ]; then
    success "Alloy DaemonSet deployed ($READY/$DESIRED pods ready)"
else
    warn "Alloy DaemonSet has only $READY/$DESIRED pods ready"
fi

echo ""

# ==========================================
# Step 6: Deploy Alloy StatefulSet
# ==========================================
step "Step 6/8: Deploying Alloy StatefulSet..."

kubectl apply -f "$SCRIPT_DIR/alloy/02-statefulset-alloy.yaml"

info "Waiting for Alloy StatefulSet to be ready..."
kubectl wait --for=condition=ready pod -n monitoring -l app=alloy-statefulset --timeout=120s || {
    warn "Alloy StatefulSet pods not all ready yet"
}

success "Alloy StatefulSet deployed"
echo ""

# ==========================================
# Step 7: Deploy Grafana
# ==========================================
step "Step 7/8: Deploying Grafana with dashboards..."

kubectl apply -f "$SCRIPT_DIR/grafana/01-grafana.yaml"
kubectl apply -f "$SCRIPT_DIR/grafana/02-dashboards.yaml"
kubectl apply -f "$SCRIPT_DIR/grafana/03-dashboards-traces-profiles.yaml"

info "Waiting for Grafana to be ready..."
kubectl wait --for=condition=available deployment -n monitoring grafana --timeout=180s || {
    warn "Grafana not ready yet"
}

# Wait for plugins to install
sleep 15

success "Grafana deployed with 6 dashboards"
echo ""

# ==========================================
# Step 8: Deploy Demo Application
# ==========================================
step "Step 8/8: Deploying demo application..."

if [ -f "$PROJECT_ROOT/setup/demo/01-demo-app.yaml" ]; then
    kubectl apply -f "$PROJECT_ROOT/setup/demo/01-demo-app.yaml"

    info "Waiting for demo app to be ready..."
    kubectl wait --for=condition=available deployment -n demo demo-app --timeout=120s || {
        warn "Demo app not ready yet"
    }

    success "Demo application deployed"
else
    warn "Demo app manifest not found, skipping"
fi

echo ""

# ==========================================
# Summary
# ==========================================
banner "Deployment Complete!"

echo ""
echo "All components have been deployed!"
echo ""
echo "=================================================="
echo "Verification Steps"
echo "=================================================="
echo ""
echo "1. Check all pods are running:"
echo "   kubectl get pods -A"
echo ""
echo "2. Wait 60 seconds for data to flow:"
echo "   sleep 60"
echo ""
echo "3. Query metrics in ClickHouse:"
echo "   kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query \\"
echo "     'SELECT metric_name, count() FROM otel.otel_metrics_sum GROUP BY metric_name LIMIT 10'"
echo ""
echo "4. Query logs in ClickHouse:"
echo "   kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query \\"
echo "     'SELECT count() FROM otel.otel_logs'"
echo ""
echo "5. Query traces in ClickHouse:"
echo "   kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query \\"
echo "     'SELECT count(DISTINCT TraceId) as traces, count() as spans FROM otel.otel_traces'"
echo ""
echo "6. View profiles in Pyroscope:"
echo "   kubectl port-forward -n monitoring svc/pyroscope 4040:4040"
echo "   Open http://localhost:4040"
echo ""
echo "7. Open Grafana dashboards:"
echo "   kubectl port-forward -n monitoring svc/grafana 3000:3000"
echo "   Open http://localhost:3000 (no login required)"
echo "   Dashboards:"
echo "     • Overview - All signals at a glance"
echo "     • Metrics - RED metrics + resources"
echo "     • Logs - Search and analysis"
echo "     • Traces - Latency and dependencies"
echo "     • Profiles - Flamegraphs and analysis"
echo "     • Kubernetes - Cluster overview"
echo ""
echo "8. View collector logs:"
echo "   kubectl logs -n monitoring -l app=alloy-daemonset -f"
echo ""
echo "9. Port-forward ClickHouse UI:"
echo "   kubectl port-forward -n clickhouse svc/clickhouse 8123:8123"
echo "   Open http://localhost:8123/play"
echo ""
echo "10. Run validation:"
echo "    $PROJECT_ROOT/dev/validate.sh"
echo ""
echo "=================================================="
echo "Architecture Overview"
echo "=================================================="
echo ""
echo "Data Flow:"
echo "  [Pods] → [Alloy DaemonSet] → [OTel Gateway] → [ClickHouse]"
echo "  [Apps] → [Alloy StatefulSet] → [OTel Gateway] → [ClickHouse]"
echo "  [All Containers] → [Alloy DaemonSet eBPF] → [Pyroscope]"
echo "  [pprof Endpoints] → [Alloy StatefulSet] → [Pyroscope]"
echo ""
echo "Components:"
echo "  • Alloy DaemonSet: Metrics, logs + eBPF profiling"
echo "  • Alloy StatefulSet: OTLP/Jaeger/Zipkin + pprof scraping"
echo "  • OTel Gateway: Routes metrics/logs/traces to ClickHouse"
echo "  • ClickHouse: Stores metrics, logs, and traces"
echo "  • Pyroscope: Stores continuous profiling data"
echo ""
