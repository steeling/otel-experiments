# Setup Comparison

## Fully Managed vs BYO vs Hybrid

### Fully Managed (Easiest)
**File:** `01-setup-providers.yaml`

```yaml
StorageProvider: managed ClickHouse
AlertingProvider: managed Grafana
```

**What you get:**
- ✅ Zero infrastructure setup
- ✅ Automatic provisioning (30-60s)
- ✅ Azure handles scaling, HA, backups
- ✅ Integrated out of the box

**Best for:**
- New projects
- Teams without existing tools
- Quick prototypes
- Minimal ops burden

---

### BYO Datadog (Maximum Flexibility)
**File:** `alternatives/01-setup-providers-datadog.yaml`

```yaml
StorageProvider: your Datadog
AlertingProvider: your Datadog
```

**What you get:**
- ✅ Use existing Datadog account
- ✅ No additional costs for storage
- ✅ Familiar Datadog UI
- ✅ All Datadog features

**Best for:**
- Already using Datadog
- Need Datadog-specific features
- Centralized observability
- Multi-cloud deployments

---

### Hybrid (Best of Both)
**File:** `alternatives/01-setup-providers-hybrid.yaml`

```yaml
StorageProvider: managed ClickHouse
AlertingProvider: your Alertmanager
```

**What you get:**
- ✅ Managed storage (no ops)
- ✅ Keep existing alerting setup
- ✅ Mix and match as needed

**Best for:**
- Existing Prometheus/Alertmanager setup
- Want managed storage without changing alerting
- Gradual migration path
- Cost optimization

---

## Feature Comparison

| Feature | Fully Managed | BYO Datadog | Hybrid |
|---------|--------------|-------------|--------|
| **Setup Time** | 2 minutes | 2 minutes | 2 minutes |
| **Infrastructure Ops** | None | None | Partial (alerts only) |
| **Cost** | Azure pricing | Datadog pricing | Mixed |
| **Customization** | Standard | Full Datadog features | Mix |
| **Lock-in** | None (swap anytime) | Datadog | None |
| **Multi-tenant** | Yes | Yes (Datadog teams) | Yes |
| **HA Built-in** | Yes (premium tier) | Yes | Depends |

---

## Switching Between Setups

**From Managed → Datadog:**
```bash
# 1. Update provider
kubectl apply -f alternatives/01-setup-providers-datadog.yaml

# 2. That's it! All alerts automatically move to Datadog
```

**From Datadog → Managed:**
```bash
# 1. Update provider
kubectl apply -f 01-setup-providers.yaml

# 2. Wait for provisioning (30-60s)

# 3. All alerts automatically recreated in Grafana
```

**Zero downtime, no alert changes needed!**

---

## Cost Comparison (Estimate)

### Fully Managed
```
Storage (ClickHouse):
  Basic: $50/month (7d retention, single replica)
  Standard: $200/month (30d retention, HA)
  Premium: $500/month (90d retention, HA, backups)

Alerting (Grafana):
  Basic: Included
  Standard: Included
  Premium: $100/month (enterprise features)

Total: $200-600/month
```

### BYO Datadog
```
Your existing Datadog costs
+ No additional Azure charges
+ Collectors run in your cluster (free)

Total: $0 additional (use existing Datadog)
```

### Hybrid
```
Storage (ClickHouse): $200-500/month
Alerting: $0 (use existing Alertmanager)

Total: $200-500/month
```

---

## Which Should I Choose?

### Choose Fully Managed if:
- ✅ You want the easiest setup
- ✅ You don't have existing tools
- ✅ You want Azure to handle ops
- ✅ You want cost predictability

### Choose BYO Datadog if:
- ✅ You already pay for Datadog
- ✅ You want Datadog-specific features
- ✅ You have Datadog expertise
- ✅ You want centralized observability

### Choose Hybrid if:
- ✅ You want managed storage
- ✅ You have existing Alertmanager
- ✅ You want to minimize changes
- ✅ You want cost optimization

---

## Demo Tips

**For "Easy Button" Demo:**
→ Use Fully Managed (`01-setup-providers.yaml`)
→ Show automatic provisioning
→ Emphasize zero manual configuration

**For "Flexibility" Demo:**
→ Start with Fully Managed
→ Switch to BYO Datadog mid-demo
→ Show alerts work immediately
→ Emphasize "no lock-in"

**For "Enterprise" Demo:**
→ Use Hybrid setup
→ Show managed storage scaling
→ Show integration with existing Alertmanager
→ Emphasize "works with what you have"
