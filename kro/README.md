# kro ResourceGraphDefinitions

This directory contains kro ResourceGraphDefinitions that transform our Azure OTel CRDs into actual Kubernetes resources.

## Overview

kro (Kubernetes Resource Orchestrator) allows us to define CRDs declaratively without writing Go operators. We use CEL (Common Expression Language) to transform our high-level CRDs into:

1. **Alloy CR** - Managed by alloy-operator
2. **ConfigMaps** - Contains generated Alloy River configuration
3. **RBAC resources** - ServiceAccount, ClusterRole, ClusterRoleBinding
4. **Services** - For StatefulSet collectors

## Architecture

```
Collector CRD (user creates)
  ↓ (kro transforms via CEL)
  ├─→ ServiceAccount
  ├─→ ClusterRole
  ├─→ ClusterRoleBinding
  ├─→ ConfigMap (with Alloy config)
  ├─→ Alloy CR (DaemonSet/StatefulSet)
  └─→ Service (if StatefulSet)
    ↓ (alloy-operator deploys)
    └─→ DaemonSet/StatefulSet/Deployment (actual pods)
```

## Current Implementation Status

⚠️ **Note**: The ResourceGraphDefinitions in this directory are **reference implementations** showing the intended architecture.

### Why Reference Only?

The main challenge is **Alloy configuration generation**. Our CRDs use a structured format (YAML with typed fields), but Alloy requires River configuration language (HCL-like syntax). Converting between these requires:

1. **Complex CEL expressions** - Too complex for simple field mapping
2. **Configuration templating** - River syntax is not JSON/YAML
3. **Multi-resource coordination** - ScrapeConfigs need to update Collector ConfigMaps

### Practical Approaches

**Option 1: Custom Webhook (Recommended)**
Create a ValidatingAdmissionWebhook that:
- Validates Collector/ScrapeConfig CRDs
- Generates Alloy River config from structured fields
- Updates ConfigMaps
- Triggers Alloy reloads

**Option 2: Controller (Traditional)**
Write a minimal Go controller that:
- Watches Collector and ScrapeConfig resources
- Generates Alloy config
- Creates/updates Alloy CRs
- Manages RBAC

**Option 3: Operator SDK (Full-featured)**
Use Operator SDK to build a complete operator with:
- Full lifecycle management
- Status reporting
- Advanced validation

### What We Can Do With kro

kro is excellent for:
- Creating RBAC resources (we do this)
- Managing Services and ConfigMaps (we do this)
- Conditional resource creation (includeWhen)
- Status aggregation

kro limitations:
- Complex string templating (River config)
- Multi-CRD coordination (Collector + ScrapeConfig)
- Dynamic config updates

## Files

- `collector-rgd.yaml` - ResourceGraphDefinition for Collector CRD
  - Creates RBAC, ConfigMap, Alloy CR
  - **TODO**: Implement River config generation in webhook

- `scrapeconfig-handler.yaml` - (Future) Handles ScrapeConfig resources
  - Updates Collector ConfigMaps with new scrape targets
  - **TODO**: Requires webhook or controller

- `storage-provisioner.yaml` - (Future) Handles Storage CRD
  - Creates ClickHouse clusters
  - Manages storage backends
  - **TODO**: Integrate with operators

## Next Steps

1. **Implement Configuration Webhook**
   ```
   collector-webhook/
     ├── main.go           # Webhook server
     ├── config/
     │   ├── generator.go  # Alloy config generator
     │   └── templates/    # River templates
     └── Dockerfile
   ```

2. **Deploy Webhook**
   ```bash
   kubectl apply -f webhook/manifests/
   ```

3. **Test End-to-End**
   ```bash
   kubectl apply -f api/v1alpha1/collector.yaml
   # Webhook generates config
   # kro creates resources
   # alloy-operator deploys
   ```

## Testing Locally

Since the full kro integration requires the webhook, we can test with static configs:

```bash
# Apply CRDs manually
kubectl apply -f api/v1alpha1/

# Create Collector
kubectl apply -f examples/01-simple-setup.yaml

# Check generated resources
kubectl get alloy -n monitoring
kubectl get configmap -n monitoring
kubectl get pods -n monitoring
```

## References

- [kro Documentation](https://kro.run/)
- [Alloy Operator](https://github.com/grafana/alloy-operator)
- [Alloy River Config](https://grafana.com/docs/alloy/latest/reference/)
- [CEL Specification](https://github.com/google/cel-spec)
