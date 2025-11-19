#!/usr/bin/env bash
# k3d Local Development Environment Setup for Azure OTel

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

# Configuration
CLUSTER_NAME="${CLUSTER_NAME:-azure-otel-dev}"
K3D_VERSION="${K3D_VERSION:-latest}"
K8S_VERSION="${K8S_VERSION:-v1.28}"
NUM_WORKERS="${NUM_WORKERS:-2}"
REGISTRY_PORT="${REGISTRY_PORT:-5555}"

echo "=================================================="
echo "k3d Cluster Setup for Azure OTel Development"
echo "=================================================="
echo ""
echo "Configuration:"
echo "  Cluster Name: $CLUSTER_NAME"
echo "  Workers: $NUM_WORKERS"
echo "  Kubernetes: $K8S_VERSION"
echo "  Registry Port: $REGISTRY_PORT"
echo ""

# Check if k3d is installed
if ! command -v k3d &> /dev/null; then
    error "k3d is not installed"
    echo ""
    echo "Install k3d:"
    echo "  macOS: brew install k3d"
    echo "  Linux: curl -s https://raw.githubusercontent.com/k3d-io/k3d/main/install.sh | bash"
    echo ""
    exit 1
fi

# Check if docker is running
if ! docker info &> /dev/null; then
    error "Docker is not running. Please start Docker and try again."
    exit 1
fi

info "Docker is running"
info "k3d version: $(k3d version)"

# Delete existing cluster if it exists
if k3d cluster list | grep -q "$CLUSTER_NAME"; then
    warn "Cluster '$CLUSTER_NAME' already exists"
    read -p "Delete and recreate? (y/N) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        info "Deleting existing cluster..."
        k3d cluster delete "$CLUSTER_NAME"
    else
        info "Using existing cluster"
        k3d kubeconfig merge "$CLUSTER_NAME" --kubeconfig-switch-context
        kubectl cluster-info
        exit 0
    fi
fi

# Create k3d registry
step "Creating local Docker registry..."
if ! docker ps | grep -q "k3d-${CLUSTER_NAME}-registry"; then
    k3d registry create "${CLUSTER_NAME}-registry" \
        --port "$REGISTRY_PORT" || true
fi

# Create k3d cluster
step "Creating k3d cluster '$CLUSTER_NAME'..."
k3d cluster create "$CLUSTER_NAME" \
    --image "rancher/k3s:${K8S_VERSION}-k3s1" \
    --agents "$NUM_WORKERS" \
    --registry-use "k3d-${CLUSTER_NAME}-registry:${REGISTRY_PORT}" \
    --port "8080:80@loadbalancer" \
    --port "8443:443@loadbalancer" \
    --port "9090:9090@loadbalancer" \
    --port "3000:3000@loadbalancer" \
    --k3s-arg "--disable=traefik@server:0" \
    --wait

info "Cluster created successfully"

# Set kubectl context
info "Switching kubectl context..."
k3d kubeconfig merge "$CLUSTER_NAME" --kubeconfig-switch-context

# Wait for cluster to be ready
info "Waiting for cluster to be ready..."
kubectl wait --for=condition=ready node --all --timeout=120s

# Show cluster info
step "Cluster Information:"
kubectl cluster-info
echo ""
kubectl get nodes
echo ""

# Create namespaces
step "Creating namespaces..."
kubectl create namespace monitoring --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace demo --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace clickhouse --dry-run=client -o yaml | kubectl apply -f -

info "Namespaces created"
echo ""

# Install local-path-provisioner (for PVCs)
step "Verifying storage provisioner..."
kubectl get storageclass
echo ""

echo "=================================================="
echo "k3d Cluster Ready!"
echo "=================================================="
echo ""
echo "Cluster: $CLUSTER_NAME"
echo "Context: k3d-$CLUSTER_NAME"
echo "Nodes: $(kubectl get nodes --no-headers | wc -l)"
echo ""
echo "Local Registry:"
echo "  localhost:${REGISTRY_PORT}"
echo "  k3d-${CLUSTER_NAME}-registry:${REGISTRY_PORT} (in-cluster)"
echo ""
echo "Port Forwards Available:"
echo "  localhost:8080  -> Ingress HTTP"
echo "  localhost:8443  -> Ingress HTTPS"
echo "  localhost:9090  -> (Available for Prometheus)"
echo "  localhost:3000  -> (Available for Grafana)"
echo ""
echo "Next Steps:"
echo "  1. cd ../setup"
echo "  2. ./install-all.sh"
echo ""
echo "Useful Commands:"
echo "  # Access cluster"
echo "  kubectl cluster-info"
echo ""
echo "  # Delete cluster"
echo "  k3d cluster delete $CLUSTER_NAME"
echo ""
echo "  # Stop cluster"
echo "  k3d cluster stop $CLUSTER_NAME"
echo ""
echo "  # Start cluster"
echo "  k3d cluster start $CLUSTER_NAME"
echo ""
