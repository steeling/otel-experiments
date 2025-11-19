#!/usr/bin/env bash
# Install Dependencies: kro and alloy-operator

set -euo pipefail

echo "=================================================="
echo "Installing Azure OTel Dependencies"
echo "=================================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if kubectl is installed
if ! command -v kubectl &> /dev/null; then
    error "kubectl not found. Please install kubectl first."
    exit 1
fi

# Check cluster access
if ! kubectl cluster-info &> /dev/null; then
    error "Cannot access Kubernetes cluster. Please configure kubectl."
    exit 1
fi

info "Kubernetes cluster accessible"

# Create monitoring namespace
info "Creating monitoring namespace..."
kubectl create namespace monitoring --dry-run=client -o yaml | kubectl apply -f -

# Install kro
info "Installing kro (Kubernetes Resource Orchestrator)..."
if kubectl get deployment -n kro-system kro-controller-manager &> /dev/null; then
    warn "kro is already installed"
else
    info "Downloading kro..."
    kubectl apply -f https://github.com/kro-run/kro/releases/latest/download/kro.yaml

    info "Waiting for kro to be ready..."
    kubectl wait --for=condition=available --timeout=300s \
        deployment/kro-controller-manager -n kro-system || {
        error "kro installation timed out"
        exit 1
    }
fi

info "kro installed successfully"

# Install alloy-operator
info "Installing alloy-operator..."
if kubectl get deployment -n alloy-system alloy-operator &> /dev/null; then
    warn "alloy-operator is already installed"
else
    info "Downloading alloy-operator..."
    kubectl apply -f https://github.com/grafana/alloy-operator/releases/latest/download/alloy-operator.yaml

    info "Waiting for alloy-operator to be ready..."
    kubectl wait --for=condition=available --timeout=300s \
        deployment/alloy-operator -n alloy-system || {
        error "alloy-operator installation timed out"
        exit 1
    }
fi

info "alloy-operator installed successfully"

# Verify installations
info "Verifying installations..."
echo ""
echo "kro version:"
kubectl get deployment -n kro-system kro-controller-manager -o jsonpath='{.spec.template.spec.containers[0].image}'
echo ""
echo ""
echo "alloy-operator version:"
kubectl get deployment -n alloy-system alloy-operator -o jsonpath='{.spec.template.spec.containers[0].image}'
echo ""

info "All dependencies installed successfully!"
echo ""
info "Next steps:"
echo "  1. Apply CRDs: kubectl apply -f api/v1alpha1/"
echo "  2. Deploy collectors: kubectl apply -f setup/collectors/"
echo "  3. Deploy demo apps: kubectl apply -f setup/demo/"
