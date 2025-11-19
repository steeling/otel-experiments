# Azure OTel Platform - Quickstart Demo

## 🎯 Demo Scenario

Show how a user goes from **nothing** to **fully configured observability** in 3 steps.

## 📋 What This Demo Shows

1. ✅ **User creates StorageProvider** → Platform spins up ClickHouse automatically
2. ✅ **User creates AlertingProvider** → Platform configures Grafana
3. ✅ **User creates alerts** → Platform sets up monitoring

## 🚀 Demo Script

### Step 1: Setup Providers (2 minutes)

```bash
# User applies this ONE file
kubectl apply -f 01-setup-providers.yaml
```

**What happens:**
- ✅ Platform provisions managed ClickHouse instance
- ✅ Platform provisions managed Grafana instance
- ✅ Platform configures collectors to send data to ClickHouse
- ✅ Platform configures Grafana datasources

**User sees:**
```bash
kubectl get storageprovider
# NAME                TYPE         MANAGED   STATE          ENDPOINT
# managed-clickhouse  clickhouse   true      provisioning   (pending)

# Wait 30 seconds...

kubectl get storageprovider
# NAME                TYPE         MANAGED   STATE    ENDPOINT
# managed-clickhouse  clickhouse   true      ready    https://clickhouse-abc123.eastus.azure.com:8123

kubectl get alertingprovider
# NAME             TYPE      STATE   ENDPOINT
# managed-grafana  grafana   ready   https://grafana-abc123.eastus.azure.com
```

---

### Step 2: Configure Alerting (1 minute)

```bash
# User applies contact points and routing
kubectl apply -f 02-configure-alerting.yaml
```

**What happens:**
- ✅ Platform creates Slack contact point in Grafana
- ✅ Platform creates PagerDuty contact point in Grafana
- ✅ Platform creates notification routing policy

**User sees:**
```bash
kubectl get contactpoint
# NAME                  TYPE        STATE    BACKEND
# slack-team            slack       active   managed-grafana
# pagerduty-oncall      pagerduty   active   managed-grafana

kubectl get notificationpolicy
# NAME           RECEIVERS   STATE
# critical-sla   2           active
```

---

### Step 3: Create Alerts (1 minute)

```bash
# User creates alert rules
kubectl apply -f 03-create-alerts.yaml
```

**What happens:**
- ✅ Platform creates alert rules in Grafana
- ✅ Platform connects alerts to storage (auto-discovers from default)
- ✅ Platform starts evaluating alerts

**User sees:**
```bash
kubectl get alertrule
# NAME              SEVERITY   STATE      LAST-EVAL
# high-error-rate   critical   ok         2024-01-15T10:30:00Z
# high-latency      warning    ok         2024-01-15T10:30:00Z
# pod-crashes       critical   alerting   2024-01-15T10:30:00Z
```

---

## 🎬 Live Demo Commands

```bash
# 1. Show empty state
kubectl get storageprovider,alertingprovider,alertrule

# 2. Create providers
kubectl apply -f 01-setup-providers.yaml
echo "⏳ Waiting for providers to provision..."
kubectl wait --for=condition=Ready storageprovider/managed-clickhouse --timeout=60s
kubectl wait --for=condition=Ready alertingprovider/managed-grafana --timeout=60s

# 3. Show provisioned infrastructure
kubectl get storageprovider,alertingprovider
kubectl describe storageprovider managed-clickhouse

# 4. Configure alerting
kubectl apply -f 02-configure-alerting.yaml
kubectl get contactpoint,notificationpolicy

# 5. Create alerts
kubectl apply -f 03-create-alerts.yaml
kubectl get alertrule -w  # Watch them go active

# 6. Show final state
kubectl get alertrule -o wide

# 7. Access Grafana UI
kubectl get alertingprovider managed-grafana -o jsonpath='{.status.endpoint}'
# Visit URL, see alerts configured automatically
```

---

## 📊 Expected Results

After running all steps, user should see:

### In Kubernetes:
```bash
$ kubectl get storageprovider,alertingprovider,contactpoint,notificationpolicy,alertrule

NAME                                         TYPE         MANAGED   STATE   ENDPOINT
storageprovider.monitoring.azure.com/managed-clickhouse   clickhouse   true      ready   https://clickhouse-abc123.eastus.azure.com:8123

NAME                                           TYPE     STATE   ENDPOINT
alertingprovider.monitoring.azure.com/managed-grafana     grafana  ready   https://grafana-abc123.eastus.azure.com

NAME                                          TYPE        STATE
contactpoint.monitoring.azure.com/slack-team           slack       active
contactpoint.monitoring.azure.com/pagerduty-oncall     pagerduty   active

NAME                                                 RECEIVERS   STATE
notificationpolicy.monitoring.azure.com/critical-sla          2           active

NAME                                        SEVERITY   STATE      LAST-EVAL
alertrule.monitoring.azure.com/high-error-rate       critical   ok         2024-01-15T10:30:00Z
alertrule.monitoring.azure.com/high-latency          warning    ok         2024-01-15T10:30:00Z
alertrule.monitoring.azure.com/pod-crashes           critical   alerting   2024-01-15T10:30:00Z
```

### In Grafana UI:
- ✅ 3 alert rules configured
- ✅ 2 contact points configured (Slack, PagerDuty)
- ✅ 1 notification policy with routing
- ✅ Dashboards showing data from ClickHouse
- ✅ Active alerts visible

---

## 🎯 Key Demo Points

### 1. Zero Infrastructure Setup
**User doesn't configure:**
- ❌ ClickHouse deployment
- ❌ Grafana deployment
- ❌ Database schemas
- ❌ Datasource connections
- ❌ Collector configuration

**Platform handles all of this!**

### 2. Simple CRDs
**User only configures:**
- ✅ StorageProvider (1 CRD, ~10 lines)
- ✅ AlertingProvider (1 CRD, ~10 lines)
- ✅ ContactPoints (1 CRD per channel, ~20 lines)
- ✅ NotificationPolicies (1 CRD for routing, ~15 lines)
- ✅ AlertRules (1 CRD per alert, ~30 lines)

### 3. Automatic Provisioning
- **Managed ClickHouse**: Spins up in 30-60 seconds
- **Managed Grafana**: Configures in 20-30 seconds
- **Auto-connection**: Platform wires everything together

### 4. Flexibility
- **Want BYO Datadog?** Change StorageProvider type to `datadog`
- **Want BYO Alertmanager?** Change AlertingProvider type to `alertmanager`
- **No code changes needed!**

---

## 📝 Files in This Demo

- `00-setup-collectors.yaml` - Collector configuration (auto-deployed, optional to customize)
- `01-setup-providers.yaml` - Create managed storage and alerting
- `02-configure-alerting.yaml` - Configure contact points and routing
- `03-create-alerts.yaml` - Create alert rules
- `04-expected-results.yaml` - Shows final state (reference)
- `05-scrape-configs.yaml` - Prometheus-style scraping (optional)
- `README.md` - This file

---

## 🔄 Alternative: BYO Datadog Demo

Want to show **bring-your-own** Datadog instead?

```bash
# Replace step 1 with:
kubectl apply -f alternatives/01-setup-providers-datadog.yaml

# Everything else stays the same!
# Platform translates alerts to Datadog format automatically
```

---

## 💡 Demo Tips

1. **Pre-provision** for faster demo: Run step 1 before demo starts
2. **Use `kubectl wait`** to show automatic provisioning
3. **Show Grafana UI** to prove alerts were actually created
4. **Trigger an alert** by breaking something (optional, for wow factor)
5. **Show Slack notification** when alert fires

---

## 🎪 Wow Moments

### Moment 1: Automatic Provisioning
```bash
# Before
kubectl get storageprovider
# No resources found

# User applies config
kubectl apply -f 01-setup-providers.yaml

# 30 seconds later
kubectl get storageprovider
# managed-clickhouse   ready   https://clickhouse-abc123.eastus.azure.com:8123
```
**💥 "We just spun up ClickHouse for you!"**

### Moment 2: It Just Works
```bash
# User creates alert
kubectl apply -f 03-create-alerts.yaml

# Check Grafana UI - alert is already there!
# No manual configuration needed!
```
**💥 "Platform wired everything together automatically!"**

### Moment 3: Easy to Swap
```bash
# Change ONE line in 01-setup-providers.yaml:
# type: clickhouse → type: datadog

kubectl apply -f 01-setup-providers.yaml

# All alerts now go to Datadog instead!
# No alert changes needed!
```
**💥 "No vendor lock-in!"**

---

## 🚦 Demo Flow (5 minutes total)

**Minute 0-1:** Show problem (manual setup is complex)
**Minute 1-2:** Show solution (apply 01-setup-providers.yaml)
**Minute 2-3:** Show alerting config (apply 02-configure-alerting.yaml)
**Minute 3-4:** Show alerts (apply 03-create-alerts.yaml)
**Minute 4-5:** Show results (Grafana UI, kubectl output)

---

Ready to run? Start with:
```bash
kubectl apply -f 01-setup-providers.yaml
```
