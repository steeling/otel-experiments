#!/usr/bin/env bash
# Install Azure OTel Configuration Webhook

set -euo pipefail

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}==>${NC} Installing Azure OTel Configuration Webhook..."

# Check if webhook directory exists
if [ ! -d "../webhook" ]; then
    echo "Error: webhook directory not found"
    exit 1
fi

cd ../webhook

# Check if image exists or needs to be built
IMAGE_NAME="azure-otel-webhook:latest"
REGISTRY="${REGISTRY:-localhost:5555}"  # k3d local registry

echo -e "${BLUE}==>${NC} Building webhook Docker image..."
docker build -t "$IMAGE_NAME" . 2>/dev/null || {
    echo "Warning: Docker build failed. Trying with existing image..."
}

# Tag and push to registry if using k3d
if [ "$REGISTRY" = "localhost:5555" ]; then
    echo -e "${BLUE}==>${NC} Pushing to k3d registry..."
    docker tag "$IMAGE_NAME" "$REGISTRY/$IMAGE_NAME"
    docker push "$REGISTRY/$IMAGE_NAME" 2>/dev/null || {
        echo "Warning: Failed to push to k3d registry. Continuing anyway..."
    }
fi

# Generate TLS certificates
echo -e "${BLUE}==>${NC} Generating TLS certificates..."
export NAMESPACE=monitoring
export SERVICE_NAME=azure-otel-webhook
export SECRET_NAME=azure-otel-webhook-tls

# Create temp directory for certificates
TEMP_DIR=$(mktemp -d)
trap "rm -rf $TEMP_DIR" EXIT

# Generate private key
openssl genrsa -out "$TEMP_DIR/tls.key" 2048 2>/dev/null

# Create CSR config
cat > "$TEMP_DIR/csr.conf" <<EOF
[req]
req_extensions = v3_req
distinguished_name = req_distinguished_name

[req_distinguished_name]

[v3_req]
basicConstraints = CA:FALSE
keyUsage = nonRepudiation, digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth
subjectAltName = @alt_names

[alt_names]
DNS.1 = ${SERVICE_NAME}
DNS.2 = ${SERVICE_NAME}.${NAMESPACE}
DNS.3 = ${SERVICE_NAME}.${NAMESPACE}.svc
DNS.4 = ${SERVICE_NAME}.${NAMESPACE}.svc.cluster.local
EOF

# Generate CSR
openssl req -new -key "$TEMP_DIR/tls.key" \
    -out "$TEMP_DIR/tls.csr" \
    -subj "/CN=${SERVICE_NAME}.${NAMESPACE}.svc" \
    -config "$TEMP_DIR/csr.conf" 2>/dev/null

# Generate self-signed certificate
openssl x509 -req \
    -in "$TEMP_DIR/tls.csr" \
    -signkey "$TEMP_DIR/tls.key" \
    -out "$TEMP_DIR/tls.crt" \
    -days 365 \
    -extensions v3_req \
    -extfile "$TEMP_DIR/csr.conf" 2>/dev/null

echo -e "${BLUE}==>${NC} Creating Kubernetes secret..."
kubectl delete secret "$SECRET_NAME" -n "$NAMESPACE" 2>/dev/null || true
kubectl create secret tls "$SECRET_NAME" \
    --cert="$TEMP_DIR/tls.crt" \
    --key="$TEMP_DIR/tls.key" \
    -n "$NAMESPACE"

# Get CA bundle for webhook configuration
CA_BUNDLE=$(base64 < "$TEMP_DIR/tls.crt" | tr -d '\n')

# Update webhook configuration with CA bundle
echo -e "${BLUE}==>${NC} Updating webhook configuration..."
sed "s/\${CA_BUNDLE}/$CA_BUNDLE/g" manifests/04-webhook-config.yaml > "$TEMP_DIR/webhook-config.yaml"

# Update deployment to use k3d registry if applicable
if [ "$REGISTRY" = "localhost:5555" ]; then
    sed "s|image: azure-otel-webhook:latest|image: $REGISTRY/azure-otel-webhook:latest|g" \
        manifests/02-deployment.yaml > "$TEMP_DIR/deployment.yaml"
else
    cp manifests/02-deployment.yaml "$TEMP_DIR/deployment.yaml"
fi

# Deploy RBAC
echo -e "${BLUE}==>${NC} Deploying RBAC..."
kubectl apply -f manifests/01-rbac.yaml

# Deploy webhook
echo -e "${BLUE}==>${NC} Deploying webhook..."
kubectl apply -f "$TEMP_DIR/deployment.yaml"
kubectl apply -f manifests/03-service.yaml

# Wait for webhook to be ready
echo -e "${BLUE}==>${NC} Waiting for webhook to be ready..."
kubectl wait --for=condition=available deployment/azure-otel-webhook \
    -n monitoring --timeout=120s 2>/dev/null || {
    echo "Warning: Webhook deployment not ready yet. Check with: kubectl get pods -n monitoring -l app=azure-otel-webhook"
}

# Deploy webhook configuration (after webhook is ready)
echo -e "${BLUE}==>${NC} Deploying webhook configuration..."
kubectl apply -f "$TEMP_DIR/webhook-config.yaml"

echo -e "${GREEN}✓${NC} Webhook installed successfully!"
echo ""
echo "Verify with:"
echo "  kubectl get pods -n monitoring -l app=azure-otel-webhook"
echo "  kubectl logs -n monitoring -l app=azure-otel-webhook"
