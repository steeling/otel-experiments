# Pluggable Provider Examples

This directory contains examples of using different alerting providers with the Azure OTel platform.

## Overview

The Azure OTel platform supports multiple alerting providers through a pluggable architecture:
- **Grafana** - Full-featured alerting with Grafana Unified Alerting
- **Alertmanager** - Prometheus Alertmanager for advanced routing
- **Custom Webhooks** - Your own alerting provider

## Quick Start

### 1. Single Provider (Grafana)

Deploy Grafana as the default provider:

```bash
kubectl apply -f 01-grafana-provider.yaml
kubectl apply -f 02-alerts-with-grafana.yaml
```

### 2. Multiple Providers

Use both Grafana and Alertmanager:

```bash
kubectl apply -f 03-multi-provider.yaml
kubectl apply -f 04-alerts-multi-provider.yaml
```

### 3. Production Setup

Full production configuration with high availability:

```bash
kubectl apply -f 05-production-providers.yaml
kubectl apply -f 06-production-alerts.yaml
```

## File Descriptions

- `01-grafana-provider.yaml` - Grafana provider configuration
- `02-alerts-with-grafana.yaml` - Alert rules using Grafana
- `03-multi-provider.yaml` - Grafana + Alertmanager providers
- `04-alerts-multi-provider.yaml` - Alerts using different providers
- `05-production-providers.yaml` - HA production provider setup
- `06-production-alerts.yaml` - Production alert examples

## Choosing a Provider

### Use Grafana When:
- ✅ You want unified dashboards + alerting
- ✅ You need visual alert rule creation
- ✅ You want built-in notification channels
- ✅ You prefer all-in-one solution

### Use Alertmanager When:
- ✅ You already use Prometheus
- ✅ You need advanced alert routing
- ✅ You want mature, battle-tested alerting
- ✅ You need complex silence management

### Use Multiple Providers When:
- ✅ Different teams use different tools
- ✅ You're migrating between systems
- ✅ You need redundancy
- ✅ Different environments need different providers

## Provider Capabilities

| Capability | Grafana | Alertmanager | Webhook |
|------------|---------|--------------|---------|
| Alert Rules | ✅ | ❌* | ✅ |
| Contact Points | ✅ | ✅ | ✅ |
| Routing | ✅ | ✅ | ✅ |
| Silences | ✅ | ✅ | ❌ |
| Dashboards | ✅ | ❌ | ❌ |
| Templates | ✅ | ✅ | ✅ |

*Alertmanager requires Prometheus for rule evaluation

## Next Steps

1. **Configure Storage**: Set up ClickHouse/Pyroscope for data
2. **Deploy Providers**: Apply provider configurations
3. **Create Alerts**: Define alert rules with providerRef
4. **Set up Notifications**: Configure contact points
5. **Test**: Verify alerts are working

See [../../COMPLETE-PLATFORM-GUIDE.md](../../COMPLETE-PLATFORM-GUIDE.md) for full documentation.
