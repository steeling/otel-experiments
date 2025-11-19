#!/bin/bash

# Deploy Grafana Dashboards for Azure OTel
# This script deploys all dashboard ConfigMaps and updates Grafana

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NAMESPACE="monitoring"

echo "============================================"
echo "Deploying Grafana Dashboards"
echo "============================================"

# Check if namespace exists
if ! kubectl get namespace $NAMESPACE &> /dev/null; then
    echo "Creating namespace: $NAMESPACE"
    kubectl create namespace $NAMESPACE
fi

# Deploy Grafana and datasources
echo ""
echo "[1/5] Deploying Grafana and datasources..."
kubectl apply -f "$SCRIPT_DIR/01-grafana.yaml"

# Deploy basic dashboards
echo ""
echo "[2/5] Deploying basic dashboards (Overview, Metrics, Logs)..."
kubectl apply -f "$SCRIPT_DIR/02-dashboards.yaml"

# Deploy advanced dashboards
echo ""
echo "[3/5] Deploying advanced dashboards (Traces, Profiles, Kubernetes)..."
kubectl apply -f "$SCRIPT_DIR/03-dashboards-traces-profiles.yaml"

# Deploy query builder dashboards
echo ""
echo "[4/5] Deploying query builder dashboards (Query Builder, Metrics Explorer, Logs Explorer)..."
kubectl apply -f "$SCRIPT_DIR/04-advanced-dashboards.yaml"

# Deploy correlation dashboards
echo ""
echo "[5/5] Deploying correlation dashboards (Trace Analytics, Unified Observability)..."
kubectl apply -f "$SCRIPT_DIR/05-correlation-dashboards.yaml"

# Wait for Grafana to be ready
echo ""
echo "Waiting for Grafana to be ready..."
kubectl wait --for=condition=ready pod -l app=grafana -n $NAMESPACE --timeout=300s

# Restart Grafana to pick up new dashboards
echo ""
echo "Restarting Grafana to load new dashboards..."
kubectl rollout restart deployment/grafana -n $NAMESPACE
kubectl rollout status deployment/grafana -n $NAMESPACE --timeout=300s

echo ""
echo "============================================"
echo "✅ Deployment Complete!"
echo "============================================"
echo ""
echo "Dashboard Summary:"
echo "  📊 Basic Dashboards (3):"
echo "    - Overview"
echo "    - Metrics"
echo "    - Logs"
echo ""
echo "  🚀 Advanced Dashboards (3):"
echo "    - Traces"
echo "    - Profiles"
echo "    - Kubernetes"
echo ""
echo "  🔍 Query Builder Dashboards (3):"
echo "    - Query Builder"
echo "    - Metrics Explorer"
echo "    - Logs Explorer"
echo ""
echo "  🔗 Correlation Dashboards (2):"
echo "    - Trace Analytics"
echo "    - Unified Observability"
echo ""
echo "Total: 11 dashboards deployed"
echo ""
echo "============================================"
echo "Access Grafana:"
echo "============================================"
echo ""
echo "Run the following command to access Grafana:"
echo "  kubectl port-forward -n $NAMESPACE svc/grafana 3000:3000"
echo ""
echo "Then open: http://localhost:3000"
echo ""
echo "Default credentials:"
echo "  Username: admin"
echo "  Password: admin (or check your Grafana secret)"
echo ""
echo "============================================"
echo "Quick Start Guide:"
echo "============================================"
echo ""
echo "1. Start with 'Azure OTel - Overview' for system health"
echo "2. Use 'Azure OTel - Unified Observability' for service deep-dive"
echo "3. Explore data with 'Azure OTel - Query Builder'"
echo "4. Debug issues with 'Azure OTel - Logs Explorer' and 'Azure OTel - Trace Analytics'"
echo ""
echo "For full documentation, see: deploy/grafana/README.md"
echo ""
