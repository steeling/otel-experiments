# Azure OTel API Reference (v1alpha1)

This document describes the Custom Resource Definitions (CRDs) for the Azure OTel project.

## Overview

Azure OTel provides two main CRDs:

1. **Collector** - Defines how to deploy Alloy collectors (DaemonSet, StatefulSet, or both)
2. **ScrapeConfig** - Defines what metrics, logs, or profiles to collect

### Design Principles

- **Separation of Concerns**: Deployment configuration (Collector) is separate from collection configuration (ScrapeConfig)
- **Dynamic Configuration**: ScrapeConfigs reference Collectors, allowing dynamic addition of new scrape targets
- **Progressive Complexity**: Start simple, add complexity as needed
- **Prometheus Compatibility**: Full support for ServiceMonitor/PodMonitor patterns and relabeling
- **Multi-Signal Support**: Unified approach for metrics, logs, traces, and profiles

## API Group

```
monitoring.azure.com/v1alpha1
```

## Custom Resource Definitions

### Collector

The `Collector` resource defines how to deploy Alloy collectors in your cluster.

#### Key Features

- Deploy as DaemonSet, StatefulSet, or both
- Configure receivers for push-based data (OTLP, Jaeger, Zipkin, pprof, Pyroscope)
- Define processors for data transformation and enrichment
- Configure exporters to send data to multiple backends
- Full pipeline control

#### Deployment Modes

| Mode | Use Case | Description |
|------|----------|-------------|
| `daemonset` | Node-local collection | Runs on every node, collects logs, local metrics, eBPF profiles |
| `statefulset` | Cluster-wide collection | Centralized replicas, collects metrics via ServiceMonitor, receives traces |
| `both` | Two-tier setup | Combine both modes for optimal resource usage and API server load |
| `deployment` | Testing/dev | Single replica deployment for testing |

#### Spec Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `mode` | string | Yes | Deployment mode: `daemonset`, `statefulset`, `both`, `deployment` |
| `image` | object | No | Container image configuration |
| `daemonset` | object | No | DaemonSet-specific configuration |
| `statefulset` | object | No | StatefulSet-specific configuration |
| `deployment` | object | No | Deployment-specific configuration |
| `receivers` | object | No | Push-based data receivers configuration |
| `processors` | object | No | Data processing and transformation configuration |
| `exporters` | array | Yes | Export destinations for collected data |
| `pipelines` | object | No | Explicit pipeline routing (optional) |
| `rawAlloyConfig` | string | No | Escape hatch for raw Alloy configuration |

#### Receivers

Supported receiver types:

- **OTLP** (gRPC and HTTP) - Metrics, logs, traces
- **Jaeger** (gRPC, Thrift HTTP, Thrift Compact) - Traces
- **Zipkin** - Traces
- **pprof** - Profiles (Go pprof HTTP endpoint)
- **Pyroscope** - Profiles

#### Processors

Processor types:

- `batch` - Batch data for efficient export
- `k8sattributes` - Add Kubernetes metadata
- `resource` - Add/modify resource attributes
- `filter` - Filter metrics/logs/traces
- `tail_sampling` - Intelligent trace sampling
- Custom processors via configuration

Processors can be defined globally or per-signal (metrics, logs, traces, profiles).

#### Exporters

Supported exporter types:

- `otlphttp` - OTLP over HTTP
- `otlpgrpc` - OTLP over gRPC
- `azuremonitor` - Azure Monitor
- `prometheusremotewrite` - Prometheus Remote Write
- `loki` - Grafana Loki
- `tempo` - Grafana Tempo
- `pyroscope` - Pyroscope/Grafana Pyroscope

Each exporter can specify which signals it handles: `metrics`, `logs`, `traces`, `profiles`.

#### Example: Simple Collector

```yaml
apiVersion: monitoring.azure.com/v1alpha1
kind: Collector
metadata:
  name: simple
spec:
  mode: daemonset
  exporters:
    - name: default
      type: otlphttp
      endpoint: https://otel.example.com:4318
```

#### Example: Production Collector (Both Modes)

```yaml
apiVersion: monitoring.azure.com/v1alpha1
kind: Collector
metadata:
  name: production
spec:
  mode: both

  daemonset:
    enabled: true
    hostNetwork: true  # for eBPF profiling
    hostPID: true
    resources:
      requests:
        cpu: 100m
        memory: 128Mi

  statefulset:
    enabled: true
    replicas: 2
    resources:
      requests:
        cpu: 200m
        memory: 256Mi

  receivers:
    otlp:
      grpc:
        enabled: true
      http:
        enabled: true

  processors:
    global:
      - name: batch
        type: batch
      - name: k8sattributes
        type: k8sattributes

  exporters:
    - name: primary
      type: otlphttp
      endpoint: https://otel.example.com:4318
      signals: [metrics, logs, traces, profiles]
```

---

### ScrapeConfig

The `ScrapeConfig` resource defines what to scrape (metrics, logs, or profiles) and references a Collector.

#### Key Features

- References a Collector (dynamic configuration)
- Optional tier targeting (daemonset vs statefulset)
- Unified interface for metrics, logs, and profiles
- Full Prometheus relabeling support
- Multiple discovery modes per signal type

#### Spec Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `collectorRef` | object | Yes | Reference to the Collector that should handle this config |
| `type` | string | Yes | Signal type: `metrics`, `logs`, `profiles` |
| `metrics` | object | Conditional | Metrics scraping configuration (required if type=metrics) |
| `logs` | object | Conditional | Logs collection configuration (required if type=logs) |
| `profiles` | object | Conditional | Profiles scraping configuration (required if type=profiles) |

#### Collector Reference

```yaml
collectorRef:
  name: production          # Collector name
  tier: statefulset         # Optional: daemonset | statefulset | any (default)
```

The `tier` field allows you to target which collector tier should handle the scrape config when using `mode: both`.

#### Metrics Discovery Modes

| Mode | Use Case | Description |
|------|----------|-------------|
| `servicemonitor` | Prometheus Operator compatibility | Full ServiceMonitor spec support |
| `podmonitor` | Pod-level metrics | Full PodMonitor spec support |
| `annotations` | Simple annotation-based | Scrape pods with `prometheus.io/scrape=true` |
| `static` | Fixed targets | Static list of endpoints |
| `kubernetes` | K8s API discovery | Custom Kubernetes resource discovery |

#### Logs Discovery Modes

| Mode | Use Case | Description |
|------|----------|-------------|
| `pods` | Container logs | Collect stdout/stderr from pods |
| `files` | Host logs | Collect logs from host filesystem (DaemonSet) |
| `journald` | System logs | Collect systemd journal logs |

#### Profiles Discovery Modes

| Mode | Use Case | Description |
|------|----------|-------------|
| `http` | Go pprof endpoints | Scrape pprof HTTP endpoints |
| `beyla` | eBPF profiling | Automatic profiling via eBPF (Grafana Beyla) |
| `annotations` | Annotation-based | Scrape pods with `pprof.io/scrape=true` |
| `static` | Fixed targets | Static list of profile endpoints |

#### Relabeling

All scrape modes support full Prometheus relabeling:

- `relabelConfigs` - Applied before scraping (target relabeling)
- `metricRelabelConfigs` - Applied after scraping (metric relabeling, metrics only)

Supported relabel actions:

- `replace` - Replace label value
- `keep` - Keep only matching targets
- `drop` - Drop matching targets
- `hashmod` - Hash label value modulo N
- `labelmap` - Map labels matching regex
- `labeldrop` - Drop labels matching regex
- `labelkeep` - Keep only labels matching regex
- `uppercase` - Convert to uppercase
- `lowercase` - Convert to lowercase

#### Example: Metrics with ServiceMonitor

```yaml
apiVersion: monitoring.azure.com/v1alpha1
kind: ScrapeConfig
metadata:
  name: app-metrics
spec:
  collectorRef:
    name: production
    tier: statefulset

  type: metrics
  metrics:
    discovery: servicemonitor
    interval: 30s
    serviceMonitor:
      selector:
        matchLabels:
          scrape: "true"
      endpoints:
        - port: metrics
          relabelConfigs:
            - sourceLabels: [__meta_kubernetes_service_name]
              targetLabel: service
```

#### Example: eBPF Profiling with Beyla

```yaml
apiVersion: monitoring.azure.com/v1alpha1
kind: ScrapeConfig
metadata:
  name: beyla-profiles
spec:
  collectorRef:
    name: production
    tier: daemonset  # Beyla needs host access

  type: profiles
  profiles:
    discovery: beyla
    beyla:
      enabled: true
      selector:
        matchLabels:
          instrument: "true"
      profileTypes:
        - cpu
        - memory
      config:
        languages:
          - go
          - python
          - java
        samplingRate: 100
```

#### Example: Logs Collection

```yaml
apiVersion: monitoring.azure.com/v1alpha1
kind: ScrapeConfig
metadata:
  name: app-logs
spec:
  collectorRef:
    name: production
    tier: daemonset

  type: logs
  logs:
    discovery: pods
    pods:
      namespaceSelector:
        matchNames:
          - production
      relabelConfigs:
        - sourceLabels: [__meta_kubernetes_pod_name]
          targetLabel: pod
        - targetLabel: cluster
          replacement: prod-us-east
      processing:
        json:
          enabled: true
        drop:
          - regex: ".*DEBUG.*"
```

## Status Subresources

Both CRDs expose status information:

### Collector Status

```yaml
status:
  phase: Running  # Pending | Running | Ready | Failed
  conditions:
    - type: AlloyDaemonSetReady
      status: "True"
      message: "DaemonSet running on 3 nodes"
  stats:
    daemonset:
      pods: 3
      ready: 3
    statefulset:
      pods: 2
      ready: 2
```

### ScrapeConfig Status

```yaml
status:
  phase: Active  # Pending | Active | Failed
  conditions:
    - type: Applied
      status: "True"
      message: "Configuration applied successfully"
  targets:
    discovered: 47
    active: 45
    failed: 2
```

## Best Practices

### 1. Two-Tier Deployment

For production, use `mode: both` to optimize resource usage:

- **DaemonSet**: Collect node-local data (logs, local metrics, eBPF profiles)
- **StatefulSet**: Collect cluster-wide data (ServiceMonitor metrics, traces, profiles)

This approach minimizes API server load while maximizing collection coverage.

### 2. Tier Targeting

Use the `tier` field in ScrapeConfig to assign work appropriately:

```yaml
# Annotation-based metrics → DaemonSet (no API calls)
collectorRef:
  tier: daemonset

# ServiceMonitor metrics → StatefulSet (controlled API load)
collectorRef:
  tier: statefulset
```

### 3. Resource Limits

Always set resource requests and limits:

```yaml
daemonset:
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: 500m
      memory: 512Mi
```

### 4. Processors

Use the `batch` processor to reduce export overhead:

```yaml
processors:
  global:
    - name: batch
      type: batch
      config:
        timeout: 10s
        send_batch_size: 1024
```

### 5. Relabeling

Use relabeling to:
- Add cluster/environment labels
- Normalize label names
- Drop unnecessary metrics/logs
- Filter targets

### 6. Multi-Backend

Export to multiple backends for redundancy:

```yaml
exporters:
  - name: primary
    type: otlphttp
    endpoint: https://primary.example.com
  - name: backup
    type: otlphttp
    endpoint: https://backup.example.com
```

## Migration from Prometheus Operator

If you're using Prometheus Operator, you can:

1. Keep your existing ServiceMonitor/PodMonitor CRDs
2. Create ScrapeConfigs with `discovery: servicemonitor` or `discovery: podmonitor`
3. The collector will watch and translate these to Alloy configuration

Or, continue using ServiceMonitor/PodMonitor CRDs directly if the Alloy operator supports them.

## Examples

See the `/examples` directory for complete examples:

- `01-simple-setup.yaml` - Get started in 30 seconds
- `02-production-setup.yaml` - Production two-tier deployment
- `03-multi-backend.yaml` - Export to multiple backends

## Future Enhancements

Planned for future versions:

- Auto-scaling based on targets/load
- Multi-cluster support
- Centralized configuration management
- Integration with cloud storage operators (ClickHouse, etc.)
- Managed storage backends
