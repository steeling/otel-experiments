# CRDs Summary

## All Custom Resource Definitions

### 🔧 Infrastructure Layer

#### **StorageProvider** (NEW)
**File:** `api/v1alpha1/storageprovider.yaml`

Defines where telemetry data is stored.

**Examples:**
```yaml
# Managed ClickHouse
type: clickhouse
managed:
  enabled: true
  tier: standard
  retention: 30d

# BYO Datadog
type: datadog
endpoint: https://api.datadoghq.com
```

**Supported Types:**
- clickhouse
- mimir
- prometheus
- tempo
- loki
- pyroscope
- datadog
- splunk
- elasticsearch
- custom

---

#### **AlertingProvider** (NEW - renamed from Backend)
**File:** `api/v1alpha1/alertingprovider.yaml` (was backend.yaml)

Defines where alerts are managed.

**Examples:**
```yaml
# Managed Grafana
type: grafana
managed:
  enabled: true
  tier: standard

# BYO Alertmanager
type: alertmanager
endpoint: https://alertmanager.internal:9093
```

**Supported Types:**
- grafana
- alertmanager
- webhook

---

#### **Collector** (EXISTS)
**File:** `api/v1alpha1/collector.yaml`

Defines how to deploy Alloy collectors.

**Examples:**
```yaml
# DaemonSet on every node
mode: daemonset
receivers:
  otlp:
    grpc:
      enabled: true
exporters:
  - name: clickhouse
    type: otlphttp
```

**Modes:**
- daemonset (node-level collection)
- statefulset (centralized collection)
- deployment (for testing)
- both (daemonset + statefulset)

---

#### **ScrapeConfig** (EXISTS)
**File:** `api/v1alpha1/scrapeconfig.yaml`

Defines what to scrape (Prometheus-style).

**Examples:**
```yaml
# Scrape pods with annotations
type: metrics
discovery: annotations
annotations:
  annotationSelector:
    prometheus.io/scrape: "true"

# Scrape services (ServiceMonitor)
discovery: servicemonitor
serviceMonitor:
  selector:
    matchLabels:
      scrape: "true"
```

**Discovery Types:**
- servicemonitor
- podmonitor
- annotations
- static
- kubernetes
- kubelet

---

### 🚨 Alerting Layer

#### **AlertRule** (EXISTS - updated)
**File:** `api/v1alpha1/alertrule.yaml`

Defines alert conditions.

**Example:**
```yaml
alert:
  name: "High Error Rate"
  severity: critical
  datasource:
    type: clickhouse
  query: "SELECT ..."
  condition:
    type: threshold
    operator: gt
    value: 5.0
  for: 5m

# References
storageProviderRef:
  name: managed-clickhouse  # Optional - uses default
alertingProviderRef:
  name: managed-grafana  # Optional - uses default
notificationPolicyRef:
  name: critical-sla
```

---

#### **ContactPoint** (EXISTS - updated)
**File:** `api/v1alpha1/contactpoint.yaml`

Defines notification channels.

**Example:**
```yaml
type: slack
slack:
  webhookURLSecret:
    name: slack-webhooks
    key: team-channel
  channel: "#alerts"
  title: "{{ .CommonAnnotations.summary }}"

# Reference
alertingProviderRef:
  name: managed-grafana  # Optional - uses default
```

**Supported Types:**
- slack
- pagerduty
- email
- webhook
- teams
- discord
- opsgenie

---

#### **NotificationPolicy** (EXISTS - updated)
**File:** `api/v1alpha1/notificationpolicy.yaml`

Defines alert routing.

**Example:**
```yaml
groupBy:
  - service
  - severity
matchers:
  - label: severity
    operator: =
    value: critical
receivers:
  - contactPointRef:
      name: slack-team
  - contactPointRef:
      name: pagerduty-oncall

# Reference
alertingProviderRef:
  name: managed-grafana  # Optional - uses default
```

---

### 📊 Legacy/Deprecated (if any)

#### **Storage** (OLD - migrate to StorageProvider)
May exist in older versions. Replaced by StorageProvider.

#### **Backend** (OLD - renamed to AlertingProvider)
Renamed for clarity. Use AlertingProvider instead.

---

## CRD Dependencies

```
StorageProvider (where data goes)
    ↓
Collector (collects data) ─→ sends to → StorageProvider
    ↑
ScrapeConfig (what to scrape)

AlertingProvider (where alerts go)
    ↓
ContactPoint (notification channels) ─→ created in → AlertingProvider
    ↓
NotificationPolicy (routing) ─→ created in → AlertingProvider
    ↓
AlertRule (alert definitions) ─→ evaluates against → StorageProvider
                               ─→ sends alerts to → AlertingProvider
```

---

## User Configuration Order

### Minimal Setup (Fully Managed)
```bash
1. StorageProvider (managed clickhouse)
2. AlertingProvider (managed grafana)
3. AlertRule (auto-uses defaults)
```

### Full Setup
```bash
1. StorageProvider
2. AlertingProvider
3. Collector (optional - auto-deployed)
4. ScrapeConfig (optional - if scraping metrics)
5. ContactPoint
6. NotificationPolicy
7. AlertRule
```

---

## What Platform Auto-Creates

When you create a **StorageProvider** with `managed: enabled`:
- ✅ ClickHouse deployment
- ✅ Database schemas
- ✅ Collector auto-configured to send data
- ✅ Secrets for authentication

When you create an **AlertingProvider** with `managed: enabled`:
- ✅ Grafana deployment
- ✅ API keys for controllers
- ✅ Datasource pointing to StorageProvider
- ✅ Alert folders

When you create a **Collector**:
- ✅ DaemonSet/Deployment
- ✅ Services for OTLP endpoints
- ✅ ConfigMap with Alloy config
- ✅ ServiceAccount with permissions

---

## Quick Reference

| CRD | Purpose | Required | Example Count |
|-----|---------|----------|---------------|
| StorageProvider | Where data is stored | ✅ Yes (1+) | 1-3 |
| AlertingProvider | Where alerts are managed | ✅ Yes (1+) | 1-2 |
| Collector | How to collect data | ⚠️ Auto | 1-2 |
| ScrapeConfig | What metrics to scrape | ❌ Optional | 0-10 |
| ContactPoint | Notification channels | ❌ Optional | 0-10 |
| NotificationPolicy | Alert routing | ❌ Optional | 0-5 |
| AlertRule | Alert definitions | ❌ Optional | 0-100+ |

---

## Example: Minimal Production Setup

```yaml
# 1 StorageProvider
# 1 AlertingProvider
# 1 Collector (auto-created)
# 2 ContactPoints
# 1 NotificationPolicy
# 5 AlertRules

Total: ~10 CRDs for complete observability
```

---

## Missing CRDs? (Future Enhancements)

### Potential Future CRDs:

**DashboardProvider** (future)
- Pluggable visualization (Grafana, Kibana, etc.)
- For now: Just deploy Grafana

**Silence** (future)
- Mute alerts temporarily
- For now: Use Grafana/Alertmanager UI

**ServiceLevel** (future)
- Define SLIs/SLOs/SLAs
- Auto-generate alerts from SLOs

**Application** (future)
- Group related resources
- Simplified multi-service management

---

## Files Location

```
api/v1alpha1/
├── storageprovider.yaml      # NEW
├── alertingprovider.yaml     # NEW (renamed from backend.yaml)
├── collector.yaml            # EXISTS
├── scrapeconfig.yaml         # EXISTS
├── alertrule.yaml            # EXISTS (updated with providerRef)
├── contactpoint.yaml         # EXISTS (updated with providerRef)
└── notificationpolicy.yaml   # EXISTS (updated with providerRef)
```

---

## See Also

- `examples/quickstart-demo/` - Complete demo setup
- `PLUGGABLE-BACKENDS-GUIDE.md` - Provider architecture
- `examples/pluggable-backends/` - Provider examples
