#!/usr/bin/env bash
# Azure OTel - One-Command Quickstart
# Creates k3d cluster and deploys everything

set -euo pipefail

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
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

banner() {
    echo -e "${CYAN}"
    echo "=================================================="
    echo "$1"
    echo "=================================================="
    echo -e "${NC}"
}

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

banner "Azure OTel - Quickstart"

echo "This script will:"
echo "  1. Create a k3d cluster with local registry"
echo "  2. Install kro and alloy-operator"
echo "  3. Deploy configuration webhook"
echo "  4. Deploy ClickHouse"
echo "  5. Deploy collectors (DaemonSet + StatefulSet)"
echo "  6. Deploy demo application"
echo ""
echo "Time required: ~5-10 minutes"
echo ""

read -p "Continue? (y/N) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    info "Cancelled"
    exit 0
fi

# Step 1: k3d cluster
step "Step 1/5: Setting up k3d cluster..."
if ! command -v k3d &> /dev/null; then
    error "k3d is not installed"
    echo ""
    echo "Install k3d:"
    echo "  macOS: brew install k3d"
    echo "  Linux: curl -s https://raw.githubusercontent.com/k3d-io/k3d/main/install.sh | bash"
    echo ""
    exit 1
fi

cd "$SCRIPT_DIR/dev"
./k3d-setup.sh || {
    error "Failed to create k3d cluster"
    exit 1
}
echo ""

# Step 2-5: Install everything
cd "$SCRIPT_DIR/setup"
./install-all.sh || {
    error "Failed to install Azure OTel"
    exit 1
}

banner "🎉 Quickstart Complete!"

echo "Your Azure OTel environment is ready!"
echo ""
echo "=================================================="
echo "Quick Access"
echo "=================================================="
echo ""
echo "# View running pods:"
echo "kubectl get pods -n monitoring"
echo "kubectl get pods -n demo"
echo "kubectl get pods -n clickhouse"
echo ""
echo "# Query ClickHouse:"
echo "kubectl port-forward -n clickhouse svc/clickhouse 8123:8123"
echo "# Then in another terminal:"
echo "curl -G 'http://localhost:8123/' --data-urlencode 'query=SELECT count() FROM otel.metrics'"
echo ""
echo "# Access demo app:"
echo "kubectl port-forward -n demo svc/demo-app 8080:80"
echo "curl http://localhost:8080/"
echo ""
echo "# View collector logs:"
echo "kubectl logs -n monitoring -l app=daemonset-collector -f"
echo ""
echo "# View webhook logs:"
echo "kubectl logs -n monitoring -l app=azure-otel-webhook -f"
echo ""
echo "=================================================="
echo "What to do next"
echo "=================================================="
echo ""
echo "1. Wait 2-3 minutes for data to start flowing"
echo "2. Port-forward to ClickHouse and query data"
echo "3. Explore the demo app"
echo "4. Check out setup/README.md for example queries"
echo ""
echo "Cluster Management:"
echo "  Stop:   k3d cluster stop azure-otel-dev"
echo "  Start:  k3d cluster start azure-otel-dev"
echo "  Delete: k3d cluster delete azure-otel-dev"
echo ""
echo "Documentation:"
echo "  README.md       - Project overview"
echo "  DESIGN.md       - Architecture details"
echo "  setup/README.md - Setup guide with examples"
echo "  dev/README.md   - Development guide"
echo ""
