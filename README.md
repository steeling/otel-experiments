# Azure OTel Platform

> **Kubernetes-native observability platform with pluggable backends**

Turn your AKS cluster into a complete observability platform in 5 minutes. Use managed ClickHouse and Grafana, or bring your own Datadog, Prometheus, or any OTLP-compatible backend.

## ✨ Features

- 🔌 **Pluggable Backends** - ClickHouse, Datadog, Prometheus, Splunk, or any OTLP backend
- ⚡ **5-Minute Setup** - From zero to full observability with 3 kubectl commands
- 🎯 **Kubernetes-Native** - Define alerts, storage, and routing as CRDs
- 🔄 **No Lock-in** - Switch backends without changing alert definitions
- 📊 **All Signals** - Metrics, logs, traces, and profiles unified

## 🚀 Quick Start

### 1. Install Platform

```bash
kubectl apply -f https://raw.githubusercontent.com/azure/azure-otel-platform/main/config/install.yaml
```

### 2. Configure Providers

```yaml
# Storage: where telemetry data goes
apiVersion: monitoring.azure.com/v1alpha1
kind: StorageProvider
metadata:
  name: default
  namespace: monitoring
spec:
  type: clickhouse
  managed:
    enabled: true      # Azure provisions everything
    tier: standard
    retention: 30d

---
# Alerting: where alerts are managed
apiVersion: monitoring.azure.com/v1alpha1
kind: AlertingProvider
metadata:
  name: default
  namespace: monitoring
spec:
  type: grafana
  managed:
    enabled: true
```

```bash
kubectl apply -f providers.yaml
```

### 3. Create Alerts

```yaml
apiVersion: monitoring.azure.com/v1alpha1
kind: AlertRule
metadata:
  name: high-error-rate
  namespace: monitoring
spec:
  alert:
    name: "High Error Rate"
    severity: critical
    query: |
      SELECT countIf(StatusCode = 'ERROR') * 100.0 / count()
      FROM otel_traces
      WHERE service = 'payment-service'
    condition:
      type: threshold
      operator: gt
      value: 5.0
    for: 5m
  notificationPolicyRef:
    name: critical-alerts
```

```bash
kubectl apply -f alerts.yaml
```

**Done!** You now have:
- ✅ ClickHouse storing all telemetry
- ✅ Grafana with dashboards and alerting
- ✅ Collectors on every node
- ✅ Alerts evaluating and routing

## 📖 Documentation

### For Users
- **[Quick Start](docs/user-guide/installation.md)** - Get running in 5 minutes
- **[Providers Guide](docs/user-guide/providers.md)** - Choose your backends
- **[API Reference](docs/api-reference.md)** - All CRDs explained

### For Contributors
- **[Architecture](docs/developer-guide/architecture.md)** - How it works
- **[Contributing](CONTRIBUTING.md)** - How to contribute

## 📦 What You Get

### Custom Resources (CRDs)

**Infrastructure:**
- `StorageProvider` - Where data is stored (ClickHouse, Datadog, Mimir, etc.)
- `AlertingProvider` - Where alerts are managed (Grafana, Alertmanager, etc.)
- `Collector` - Collector deployment configuration
- `ScrapeConfig` - Prometheus-style metric scraping

**Alerting:**
- `AlertRule` - Alert definitions
- `ContactPoint` - Notification channels (Slack, PagerDuty, etc.)
- `NotificationPolicy` - Alert routing rules

### Controllers

Platform automatically:
- ✅ Provisions storage (ClickHouse clusters, schemas)
- ✅ Provisions alerting (Grafana instances, datasources)
- ✅ Deploys collectors (DaemonSets, configuration)
- ✅ Syncs alerts to backends (Grafana/Alertmanager/Datadog)
- ✅ Manages lifecycle (health checks, updates)

## 🎯 Use Cases

### Fully Managed (Easiest)
Platform provisions everything automatically.

```yaml
storageProvider:
  type: clickhouse
  managed: {enabled: true}

alertingProvider:
  type: grafana
  managed: {enabled: true}
```

### Bring Your Own (Maximum Flexibility)
Use your existing tools and accounts.

```yaml
storageProvider:
  type: datadog
  endpoint: https://api.datadoghq.com

alertingProvider:
  type: datadog
```

### Hybrid (Best of Both)
Mix managed and self-hosted components.

```yaml
storageProvider:
  type: clickhouse
  managed: {enabled: true}  # Azure-managed

alertingProvider:
  type: alertmanager
  endpoint: https://your-alertmanager.com  # Your existing
```

## 🏗️ Architecture

```
┌──────────────────────────────────────────────────┐
│         User Configuration (CRDs)                 │
│  StorageProvider, AlertingProvider, AlertRules   │
└──────────────────────────────────────────────────┘
                      ↓
┌──────────────────────────────────────────────────┐
│       Platform Controllers (You don't touch)      │
│  - Provision storage    - Sync alerts            │
│  - Deploy collectors    - Manage lifecycle       │
└──────────────────────────────────────────────────┘
                      ↓
┌─────────────┬─────────────┬─────────────────────┐
│ Collectors  │  Storage    │  Alerting           │
│ (Alloy)     │ (ClickHouse)│  (Grafana)         │
└─────────────┴─────────────┴─────────────────────┘
                      ↓
┌──────────────────────────────────────────────────┐
│         Your Applications (Instrumented)          │
└──────────────────────────────────────────────────┘
```

## 📊 Supported Backends

**Storage:**
- ClickHouse (managed or BYO)
- Prometheus/Mimir
- Datadog
- Splunk
- Elasticsearch
- Any OTLP-compatible backend

**Alerting:**
- Grafana (managed or BYO)
- Prometheus Alertmanager
- Datadog
- Custom webhooks

## 🌟 Why This Platform?

### vs. Manual Setup
| Task | Manual | Platform |
|------|--------|----------|
| Deploy storage | 30 min | 0 min (auto) |
| Deploy monitoring | 20 min | 0 min (auto) |
| Deploy collectors | 30 min | 0 min (auto) |
| Configure everything | 45 min | 3 min |
| **Total** | **2+ hours** | **5 minutes** |

### vs. SaaS Only
- ✅ No vendor lock-in - switch backends anytime
- ✅ Data sovereignty - keep data in your cluster
- ✅ Cost control - managed or BYO based on budget
- ✅ Flexibility - mix cloud and self-hosted

### vs. Other Operators
- ✅ Multi-backend - not tied to single stack
- ✅ Simplified CRDs - write alerts once, work everywhere
- ✅ Azure-optimized - built for AKS, works anywhere

## 📂 Project Structure

```
azure-otel-platform/
├── api/v1alpha1/          # CRD definitions
├── controllers/           # Controller implementations
├── pkg/                   # Shared libraries
│   └── backends/         # Backend abstractions
├── config/               # Platform installation
│   ├── crd/             # CRD manifests
│   ├── manager/         # Controller deployment
│   └── install.yaml     # Single-file install
├── examples/            # USER EXAMPLES ⭐
│   ├── quickstart/      # 5-minute setup
│   ├── providers/       # Backend options
│   └── alerts/          # Alert templates
├── docs/                # Documentation
│   ├── user-guide/      # For users
│   └── developer-guide/ # For contributors
└── deploy/              # Legacy (being phased out)
```

**Key Directories:**
- **`examples/`** - Start here! User-facing examples
- **`docs/`** - Comprehensive documentation
- **`api/`** - CRD definitions (reference)
- **`controllers/`** - Platform code (you don't touch)

## 📚 Examples

See [`examples/`](examples/) directory:

- **[quickstart/](examples/quickstart/)** - 5-minute complete setup
- **[providers/](examples/providers/)** - Storage and alerting options
- **[alerts/](examples/alerts/)** - Pre-built alert templates

## 🤝 Contributing

Contributions welcome! See [CONTRIBUTING.md](CONTRIBUTING.md).

## 📜 License

MIT License - see [LICENSE](LICENSE).

## 🔗 Links

- [Documentation](docs/)
- [API Reference](docs/api-reference.md)
- [Examples](examples/)
- [Issue Tracker](https://github.com/azure/azure-otel-platform/issues)
