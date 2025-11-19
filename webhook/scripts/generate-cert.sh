#!/usr/bin/env bash
# Generate TLS certificates for the webhook

set -euo pipefail

NAMESPACE="${NAMESPACE:-monitoring}"
SERVICE_NAME="${SERVICE_NAME:-azure-otel-webhook}"
SECRET_NAME="${SECRET_NAME:-azure-otel-webhook-tls}"
TEMP_DIR="$(mktemp -d)"

echo "Generating TLS certificates for webhook..."
echo "Namespace: $NAMESPACE"
echo "Service: $SERVICE_NAME"
echo "Secret: $SECRET_NAME"
echo ""

# Generate private key
openssl genrsa -out "$TEMP_DIR/tls.key" 2048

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
    -config "$TEMP_DIR/csr.conf"

# Generate self-signed certificate
openssl x509 -req \
    -in "$TEMP_DIR/tls.csr" \
    -signkey "$TEMP_DIR/tls.key" \
    -out "$TEMP_DIR/tls.crt" \
    -days 365 \
    -extensions v3_req \
    -extfile "$TEMP_DIR/csr.conf"

echo "Certificates generated successfully!"
echo ""

# Check if kubectl is available
if command -v kubectl &> /dev/null; then
    echo "Creating Kubernetes secret..."

    # Delete existing secret if exists
    kubectl delete secret "$SECRET_NAME" -n "$NAMESPACE" 2>/dev/null || true

    # Create secret
    kubectl create secret tls "$SECRET_NAME" \
        --cert="$TEMP_DIR/tls.crt" \
        --key="$TEMP_DIR/tls.key" \
        -n "$NAMESPACE"

    echo "Secret created: $SECRET_NAME"
    echo ""

    # Get CA bundle for webhook configuration
    CA_BUNDLE=$(base64 < "$TEMP_DIR/tls.crt" | tr -d '\n')
    echo "CA Bundle (for webhook configuration):"
    echo "$CA_BUNDLE"
    echo ""

    # Update webhook configuration
    if [ -f "../manifests/04-webhook-config.yaml" ]; then
        echo "Updating webhook configuration with CA bundle..."
        sed "s/\${CA_BUNDLE}/$CA_BUNDLE/g" ../manifests/04-webhook-config.yaml > "$TEMP_DIR/webhook-config.yaml"
        kubectl apply -f "$TEMP_DIR/webhook-config.yaml"
        echo "Webhook configuration updated"
    fi
else
    echo "kubectl not found. Certificates generated in:"
    echo "  Certificate: $TEMP_DIR/tls.crt"
    echo "  Private key: $TEMP_DIR/tls.key"
    echo ""
    echo "Create secret manually:"
    echo "  kubectl create secret tls $SECRET_NAME \\"
    echo "    --cert=$TEMP_DIR/tls.crt \\"
    echo "    --key=$TEMP_DIR/tls.key \\"
    echo "    -n $NAMESPACE"
fi

echo ""
echo "Done!"
