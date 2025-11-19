# Azure OTel - Test Plan

This document outlines the complete testing strategy for Azure OTel.

## Prerequisites

- Docker installed and running
- kubectl installed
- k3d installed
- At least 4GB RAM available for cluster

## Test Levels

### 1. Unit Tests (Future)

Test individual components in isolation:

```
tests/unit/
  ├── config/
  │   ├── alloy_generator_test.go
  │   └── validation_test.go
  ├── crds/
  │   ├── collector_test.go
  │   ├── scrapeconfig_test.go
  │   └── storage_test.go
  └── utils/
      └── helpers_test.go
```

### 2. Integration Tests (Current)

Test complete deployment in k3d:

**Test Suite**: `dev/integration-tests.sh`

Tests:
1. Cluster creation
2. Dependency installation (kro, alloy-operator)
3. ClickHouse deployment
4. Collector deployment (DaemonSet + StatefulSet)
5. Demo app deployment
6. Data flow validation
7. API compatibility
8. Resource cleanup

### 3. End-to-End Tests

Test real-world scenarios:

```bash
# Scenario 1: Simple setup
./dev/e2e/test-simple-setup.sh

# Scenario 2: Production setup
./dev/e2e/test-production-setup.sh

# Scenario 3: Multi-backend export
./dev/e2e/test-multi-backend.sh

# Scenario 4: Dynamic config updates
./dev/e2e/test-dynamic-updates.sh
```

### 4. Performance Tests

Test at scale:

```bash
# Test 1: High cardinality metrics
./dev/perf/test-high-cardinality.sh

# Test 2: Many pods (1000+)
./dev/perf/test-many-pods.sh

# Test 3: Log volume
./dev/perf/test-log-volume.sh

# Test 4: Trace sampling
./dev/perf/test-trace-sampling.sh
```

### 5. Chaos Tests (Future)

Test resilience:

```bash
# Kill pods randomly
kubectl delete pod -n monitoring -l app=daemonset-collector --force

# Network delays
# Pod evictions
# Node failures
```

## Test Scenarios

### Scenario 1: Simple Setup (30 seconds)

**Goal**: Verify simplest possible deployment

**Steps**:
1. Deploy minimal Collector (DaemonSet)
2. Add annotation-based metrics scraping
3. Add pod log collection
4. Verify data in ClickHouse

**Expected Results**:
- Collector pods running on all nodes
- Metrics scraped from annotated pods
- Logs collected from all pods
- Data visible in ClickHouse within 30 seconds

**Pass Criteria**:
- ✅ All collector pods healthy
- ✅ At least 10 metrics in ClickHouse
- ✅ At least 10 log entries in ClickHouse

### Scenario 2: Production Setup (2-tier)

**Goal**: Verify complete two-tier architecture

**Steps**:
1. Deploy DaemonSet collector (node-local)
2. Deploy StatefulSet collector (cluster-wide)
3. Add kubelet discovery (DaemonSet)
4. Add ServiceMonitor discovery (StatefulSet)
5. Enable Beyla eBPF profiling
6. Add pprof HTTP profiling
7. Configure tail sampling
8. Verify all signals

**Expected Results**:
- DaemonSet uses kubelet API (zero API server load)
- StatefulSet uses K8s API for ServiceMonitor
- All signals collected: metrics, logs, traces, profiles
- Proper data segregation between tiers

**Pass Criteria**:
- ✅ DaemonSet pods have zero API server connections
- ✅ StatefulSet pods watch ServiceMonitors
- ✅ Metrics in ClickHouse
- ✅ Logs in ClickHouse
- ✅ Traces in ClickHouse (if demo app sends)
- ✅ Profiles in ClickHouse

### Scenario 3: Multi-Backend Export

**Goal**: Verify export to multiple destinations

**Steps**:
1. Deploy Collector with multiple exporters
2. Configure Prometheus remote write
3. Configure Loki for logs
4. Configure Tempo for traces
5. Configure ClickHouse for long-term storage
6. Verify data in all backends

**Expected Results**:
- Metrics exported to both Prometheus and ClickHouse
- Logs exported to both Loki and ClickHouse
- Traces exported to both Tempo and ClickHouse
- No duplicate data

**Pass Criteria**:
- ✅ Data in Prometheus
- ✅ Data in Loki
- ✅ Data in Tempo
- ✅ Data in ClickHouse
- ✅ Cardinality matches across backends

### Scenario 4: Dynamic Configuration

**Goal**: Verify ScrapeConfigs can be added/removed dynamically

**Steps**:
1. Deploy Collector
2. Add ScrapeConfig for metrics
3. Verify metrics collected
4. Add second ScrapeConfig for different namespace
5. Verify both configurations active
6. Delete first ScrapeConfig
7. Verify only second configuration active
8. All without restarting collector

**Expected Results**:
- ScrapeConfigs applied without pod restart
- Configuration updates within 30 seconds
- No data loss during updates

**Pass Criteria**:
- ✅ First ScrapeConfig data appears
- ✅ Second ScrapeConfig data appears
- ✅ First ScrapeConfig data stops after deletion
- ✅ Collector pods never restarted

### Scenario 5: Storage CRD

**Goal**: Verify Storage CRD simplifies backend provisioning

**Steps**:
1. Create Storage resource (ClickHouse standalone)
2. Create Collector with storageRef
3. Verify Collector uses Storage endpoint
4. Verify data flows to Storage backend

**Expected Results**:
- Storage provisions ClickHouse
- Collector automatically configured
- Data flows without manual exporter config

**Pass Criteria**:
- ✅ ClickHouse deployed from Storage CRD
- ✅ Tables created automatically
- ✅ Collector exports to ClickHouse
- ✅ Data visible in tables

### Scenario 6: Kubelet Discovery

**Goal**: Verify node-local discovery with zero API calls

**Steps**:
1. Deploy DaemonSet with kubelet discovery
2. Monitor API server requests
3. Verify metrics collected from:
   - kubelet
   - cAdvisor
   - pods on node
4. Verify zero API server watches

**Expected Results**:
- All node-local metrics collected
- No API server load
- Same metrics as API-based discovery

**Pass Criteria**:
- ✅ kubelet metrics present
- ✅ cAdvisor metrics present
- ✅ Pod metrics present
- ✅ Zero API server watches from DaemonSet

## Test Execution

### Quick Test (5 minutes)

```bash
# Run validation only
./dev/validate.sh
```

### Full Integration Test (15 minutes)

```bash
# Run complete integration suite
./dev/integration-tests.sh
```

### Manual Testing

```bash
# 1. Deploy
./quickstart.sh

# 2. Wait for data
sleep 60

# 3. Validate
./dev/validate.sh

# 4. Query data
kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "
SELECT
  metric_name,
  count() as samples,
  min(timestamp) as first_seen,
  max(timestamp) as last_seen
FROM otel.metrics
GROUP BY metric_name
ORDER BY samples DESC
LIMIT 10
"

# 5. Check logs
kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "
SELECT
  namespace,
  pod,
  count() as log_lines
FROM otel.logs
GROUP BY namespace, pod
ORDER BY log_lines DESC
LIMIT 10
"

# 6. Cleanup
k3d cluster delete azure-otel-dev
```

## Automated Testing (CI/CD)

### GitHub Actions Workflow

```yaml
name: Integration Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Install k3d
        run: curl -s https://raw.githubusercontent.com/k3d-io/k3d/main/install.sh | bash

      - name: Run integration tests
        run: ./dev/integration-tests.sh

      - name: Upload logs on failure
        if: failure()
        uses: actions/upload-artifact@v3
        with:
          name: test-logs
          path: /tmp/azure-otel-test-logs/
```

## Test Data Validation

### Metrics Validation

```sql
-- Check metric diversity
SELECT
  metric_name,
  count(DISTINCT resource_attributes['pod']) as unique_pods,
  count() as samples
FROM otel.metrics
WHERE timestamp > now() - INTERVAL 5 MINUTE
GROUP BY metric_name
ORDER BY samples DESC
LIMIT 20;

-- Check metric freshness
SELECT
  metric_name,
  max(timestamp) as last_seen,
  now() - max(timestamp) as age_seconds
FROM otel.metrics
GROUP BY metric_name
HAVING age_seconds > 60
ORDER BY age_seconds DESC;
```

### Logs Validation

```sql
-- Check log volume by namespace
SELECT
  namespace,
  count() as log_lines,
  count(DISTINCT pod) as unique_pods
FROM otel.logs
WHERE timestamp > now() - INTERVAL 5 MINUTE
GROUP BY namespace
ORDER BY log_lines DESC;

-- Check for error logs
SELECT
  namespace,
  pod,
  body,
  timestamp
FROM otel.logs
WHERE body LIKE '%error%' OR body LIKE '%ERROR%'
ORDER BY timestamp DESC
LIMIT 20;
```

### Traces Validation

```sql
-- Check trace volume
SELECT
  count(DISTINCT trace_id) as unique_traces,
  count() as total_spans,
  min(timestamp) as first_span,
  max(timestamp) as last_span
FROM otel.traces
WHERE timestamp > now() - INTERVAL 5 MINUTE;

-- Check trace completeness
SELECT
  trace_id,
  count() as span_count,
  min(timestamp) as start_time,
  max(timestamp) as end_time
FROM otel.traces
GROUP BY trace_id
HAVING span_count < 2
LIMIT 10;
```

## Performance Benchmarks

### Target Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Collector CPU (idle) | < 50m | kubectl top pod |
| Collector Memory (idle) | < 128Mi | kubectl top pod |
| Collector CPU (load) | < 500m | kubectl top pod |
| Collector Memory (load) | < 512Mi | kubectl top pod |
| Data latency | < 30s | Query timestamps |
| API server requests | 0 (DaemonSet) | API audit logs |
| API server requests | < 10/s (StatefulSet) | API audit logs |
| Data loss rate | < 0.1% | Sample counts |

### Load Test Parameters

```bash
# Light load
PODS=10
METRICS_PER_POD=50
LOG_LINES_PER_SEC=10

# Medium load
PODS=100
METRICS_PER_POD=100
LOG_LINES_PER_SEC=100

# Heavy load
PODS=1000
METRICS_PER_POD=200
LOG_LINES_PER_SEC=1000
```

## Known Issues and Workarounds

### Issue 1: ClickHouse Init Delay

**Problem**: ClickHouse tables not created immediately
**Workaround**: Wait 30 seconds after ClickHouse pod is ready
**Fix**: Add initContainer with retry logic

### Issue 2: Collector Config Updates

**Problem**: Config changes require pod restart
**Workaround**: Alloy supports dynamic reload
**Fix**: Implement config reload webhook

### Issue 3: kro ResourceGraphDefinition

**Problem**: Complex config generation needs custom logic
**Workaround**: Use static configs for now
**Fix**: Implement configuration webhook

## Success Criteria

A successful test run must:

1. ✅ All pods reach Running state
2. ✅ All pods pass readiness checks
3. ✅ Metrics data in ClickHouse < 60s
4. ✅ Logs data in ClickHouse < 60s
5. ✅ No ERROR logs in collector pods
6. ✅ Validation script passes (FAIL=0)
7. ✅ Resource usage within targets
8. ✅ Cluster cleanup successful

## Next Steps

1. Implement `integration-tests.sh`
2. Add e2e test scenarios
3. Set up CI/CD pipeline
4. Add performance benchmarking
5. Implement chaos testing
