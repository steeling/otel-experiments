# Grafana Dashboards for Azure OTel

This directory contains a comprehensive set of Grafana dashboards designed to provide full observability across all OpenTelemetry signals: metrics, logs, traces, and profiles.

## Dashboard Overview

### Basic Dashboards (`02-dashboards.yaml`)

1. **Azure OTel - Overview** (`overview.json`)
   - High-level system health overview
   - Request rate and error rate metrics
   - Log error count and total volume
   - Total spans and average latency
   - Recent error logs and slow traces
   - CPU profile flamegraph

2. **Azure OTel - Metrics** (`metrics.json`)
   - HTTP request rate by endpoint
   - Request duration percentiles (P50, P95, P99)
   - Container CPU and memory usage
   - Top metrics by cardinality
   - Error rate by service

3. **Azure OTel - Logs** (`logs.json`)
   - Log volume by severity over time
   - Logs distribution by namespace
   - Error and fatal logs table
   - Full-text log search
   - Top log producers
   - Logs with trace context

### Advanced Dashboards (`03-dashboards-traces-profiles.yaml`)

4. **Azure OTel - Traces** (`traces.json`)
   - Trace rate over time
   - P50 and P99 latency
   - Error rate tracking
   - Traces by service distribution
   - Slowest operations (P95)
   - Error traces with details
   - Trace search by ID
   - Service dependencies node graph

5. **Azure OTel - Profiles** (`profiles.json`)
   - CPU profile flamegraph
   - Memory profile (heap in-use)
   - CPU usage over time
   - Memory allocations timeline
   - Goroutines profile
   - Mutex contention
   - Block profile
   - Profile comparison (diff)
   - Top functions by CPU time
   - Applications with profiles

6. **Azure OTel - Kubernetes** (`kubernetes.json`)
   - Cluster CPU and memory usage
   - Pod count by namespace
   - Container restarts
   - Node count
   - Top pods by CPU and memory

## New Advanced Dashboards

### Query Builder Dashboard (`04-advanced-dashboards.yaml`)

#### **Azure OTel - Query Builder** (`query-builder.json`)

The ultimate interactive dashboard for building custom queries across all signal types.

**Features:**
- **Metrics Query Builder**: Build custom metric queries with:
  - Selectable metric tables (Sum, Gauge, Histogram)
  - Dynamic metric name selection
  - Multiple aggregation functions (sum, avg, min, max, count, percentiles)
  - Filter operations (equals, like, not equals)
  - Group by dimensions (service, pod, namespace, node)
  - Namespace and pod filtering
  - Custom time ranges and intervals
  - Configurable units

- **Logs Query Builder**: Comprehensive log exploration with:
  - Severity level filtering (ERROR, WARN, INFO, DEBUG)
  - Namespace and pod filtering
  - Container-level filtering
  - Full-text search in log body
  - Adjustable result limits (100-5000)
  - Extra field selection (TraceId, SpanId, Attributes)
  - Regex search capability

- **Trace Query Builder**: Advanced trace querying with:
  - Service name filtering
  - Status filtering (errors only, success only)
  - Operation name filtering
  - Duration-based filtering (slow, very slow, fast)
  - Flexible ordering (by time or duration)
  - Extra field inclusion
  - Adjustable limits

- **Profile Query Builder**: Profile exploration with:
  - Multiple profile types (CPU, Memory, Goroutines, Mutex, Block)
  - Label-based filtering
  - Service selection

- **Custom SQL Builder**: Execute arbitrary SQL queries with:
  - Table selection
  - Custom aggregations
  - WHERE clause builder
  - Time field selection
  - Unit customization

**Variables (50+ dynamic controls):**
- Time range selection (5min to 7 days)
- Interval configuration
- Metric-specific filters
- Log-specific filters
- Trace-specific filters
- Profile-specific filters
- Custom query parameters

#### **Azure OTel - Metrics Explorer** (`metrics-explorer.json`)

Deep dive into metric data with advanced analysis capabilities.

**Panels:**
1. **Metric Catalog**: Browse all available metrics with sample counts and metadata
2. **Selected Metric Time Series**: Visualize metric values over time with grouping
3. **Metric Dimensions**: Explore available dimensions (attributes) for selected metric
4. **Dimension Values**: View value distribution for specific dimensions
5. **Resource Attributes**: Analyze resource attribute cardinality
6. **Percentile Distribution**: P50, P95, P99, and max values over time
7. **Top N by Value**: Top services/pods/namespaces by metric value
8. **Metric Rate of Change**: Track metric deltas over time
9. **Cardinality Analysis**: Unique pod, namespace, and service counts

**Key Features:**
- Automatic metric discovery
- Dimension exploration
- Cardinality analysis
- Rate of change tracking
- Multiple aggregation methods
- Flexible grouping and filtering

#### **Azure OTel - Logs Explorer** (`logs-explorer.json`)

Advanced log exploration with pattern detection and correlation.

**Panels:**
1. **Log Stream (Live)**: Real-time log viewer with filtering
2. **Log Volume Over Time**: Stacked bar chart by severity
3. **Log Distribution**: Distribution by namespace/pod/service/severity
4. **Error Pattern Analysis**: Automatic error clustering and pattern detection
5. **Log Context (Trace Correlation)**: Logs with associated trace IDs
6. **Top Log Producers**: Pods generating most logs
7. **Log Rate by Service**: Service-level log rates
8. **Advanced Search Results**: Regex-based search capability
9. **Log Attribute Explorer**: Discover available log attributes
10. **Hourly Error Rate**: Error percentage with threshold alerts

**Key Features:**
- Live log streaming
- Pattern detection for errors
- Trace correlation
- Full-text and regex search
- Severity-based filtering
- Container-level filtering
- Adjustable limits (100-5000 logs)

### Correlation Dashboards (`05-correlation-dashboards.yaml`)

#### **Azure OTel - Trace Analytics** (`trace-analytics.json`)

Comprehensive trace analysis with service dependencies and performance insights.

**Panels:**
1. **Service Map**: Visual node graph of service dependencies with:
   - Request counts
   - Average latency
   - Error rates
   - Minimum request threshold filtering

2. **Request Rate by Service**: Time-series view of service request rates

3. **Latency Heatmap**: Visual heatmap showing latency distribution

4. **Trace Latency Distribution**: P50, P90, P95, P99 percentiles over time

5. **Error Rate by Service**: Service-level error rate tracking

6. **Slowest Operations (P95)**: Table of operations with highest P95 latency
   - P50, P95, P99 latencies
   - Request counts
   - Error rates

7. **Most Frequent Operations**: Top operations by call count

8. **Trace Detail Explorer**: Deep dive into individual traces with:
   - Trace ID, Span ID, Parent Span ID
   - Operation names
   - Duration and status
   - Span attributes
   - Flexible filtering and ordering

9. **Service Dependencies Graph**: Tabular view of caller-callee relationships with:
   - Call counts
   - Average and P95 latencies
   - Error rates

10. **Span Attributes Distribution**: Discover commonly used span attributes

**Key Features:**
- Visual service dependency mapping
- Latency heatmaps
- Comprehensive percentile tracking
- Error rate monitoring
- Attribute discovery
- Flexible trace filtering

#### **Azure OTel - Unified Observability** (`unified-observability.json`)

The crown jewel dashboard that correlates ALL signals for comprehensive observability.

**Panels:**

1. **Service Health Score**: Combined metric based on:
   - Error rate (60% weight)
   - P95 latency (40% weight)
   - Color-coded thresholds (red < 60%, orange 60-80%, yellow 80-95%, green > 95%)

2. **Request Rate**: Real-time requests per second

3. **Active Issues**: Combined count of:
   - Error logs
   - Failed traces

4-7. **Golden Signals**:
   - **Request Rate**: Trace-based request counting
   - **Error Rate**: Percentage of failed requests
   - **Latency**: P50, P95, P99 percentiles
   - **Saturation**: CPU and memory usage

8. **Correlated Events: Errors in Logs → Traces**:
   - JOIN query linking error logs to traces
   - Full context: log message + trace details
   - Trace duration and status
   - Easy drill-down from logs to traces

9. **Profiling Hotspots**: Flamegraph showing CPU/memory bottlenecks for the selected service

10. **Multi-Signal Timeline**:
    - Overlaid view of:
      - Error log counts (red)
      - Failed request counts (orange)
      - Active pod counts (blue)
    - Helps identify correlations between signals

11. **Anomaly Detection - Latency Spikes**:
    - Automatically detects traces with duration > N× baseline
    - Configurable threshold (2x, 3x, 5x, 10x)
    - Shows spike factor for easy identification

12. **Error Pattern Clustering**:
    - Groups similar errors automatically
    - Shows occurrence counts
    - First/last seen timestamps
    - Associated trace counts
    - Affected pods

**Key Features:**
- Service health scoring
- Golden signals monitoring (RED + Saturation)
- Cross-signal correlation (logs ↔ traces)
- Profile integration
- Anomaly detection
- Error pattern clustering
- Multi-signal timeline visualization
- Advanced SQL JOINs for correlation

## Deployment

### Deploy All Dashboards

```bash
cd deploy/grafana
kubectl apply -f 01-grafana.yaml
kubectl apply -f 02-dashboards.yaml
kubectl apply -f 03-dashboards-traces-profiles.yaml
kubectl apply -f 04-advanced-dashboards.yaml
kubectl apply -f 05-correlation-dashboards.yaml
```

### Access Grafana

```bash
kubectl port-forward -n monitoring svc/grafana 3000:3000
```

Then open http://localhost:3000 in your browser.

## Dashboard Organization

### By Use Case

**Getting Started:**
1. Azure OTel - Overview (high-level system health)
2. Azure OTel - Unified Observability (service-level deep dive)

**Debugging Issues:**
1. Azure OTel - Unified Observability (correlate all signals)
2. Azure OTel - Logs Explorer (find error patterns)
3. Azure OTel - Trace Analytics (identify slow operations)
4. Azure OTel - Profiles (find CPU/memory hotspots)

**Exploring Data:**
1. Azure OTel - Query Builder (custom queries)
2. Azure OTel - Metrics Explorer (metric discovery)
3. Azure OTel - Logs Explorer (log search)
4. Azure OTel - Trace Analytics (trace analysis)

**Monitoring Production:**
1. Azure OTel - Overview (overall health)
2. Azure OTel - Unified Observability (service health)
3. Azure OTel - Kubernetes (cluster resources)

### By Signal Type

**Metrics:**
- Azure OTel - Metrics
- Azure OTel - Metrics Explorer
- Azure OTel - Query Builder (Metrics section)

**Logs:**
- Azure OTel - Logs
- Azure OTel - Logs Explorer
- Azure OTel - Query Builder (Logs section)

**Traces:**
- Azure OTel - Traces
- Azure OTel - Trace Analytics
- Azure OTel - Query Builder (Trace section)

**Profiles:**
- Azure OTel - Profiles
- Azure OTel - Query Builder (Profile section)

**Multi-Signal:**
- Azure OTel - Overview
- Azure OTel - Unified Observability

## Variables and Templating

All dashboards support extensive templating:

### Common Variables
- **Time Range**: 5min, 15min, 1h, 6h, 24h, 7d
- **Interval**: 10s, 30s, 1min, 5min, 15min, 1h
- **Service Name**: Auto-populated from traces
- **Namespace**: monitoring, default, kube-system, all
- **Pod Filter**: Pattern-based filtering

### Query Builder Variables (50+)
- Metric table selection
- Metric name (auto-discovered)
- Aggregation functions
- Filter operators
- Group by dimensions
- Severity levels
- Search patterns
- Limits and thresholds
- Profile types
- Custom SQL parameters

## Query Techniques

### Correlation Queries

**Join Logs with Traces:**
```sql
SELECT l.*, t.*
FROM otel.otel_logs l
LEFT JOIN otel.otel_traces t
  ON l.TraceId = t.TraceId AND l.SpanId = t.SpanId
WHERE l.SeverityText = 'ERROR'
```

**Find Traces for Error Logs:**
```sql
SELECT TraceId, SpanId, Body
FROM otel.otel_logs
WHERE SeverityText IN ('ERROR', 'FATAL')
  AND TraceId != ''
```

### Anomaly Detection

**Latency Spikes:**
```sql
WITH baseline AS (
  SELECT avg(Duration) as avg_duration
  FROM otel.otel_traces
  WHERE Timestamp >= now() - INTERVAL 1 HOUR
)
SELECT * FROM otel.otel_traces
WHERE Duration > (SELECT avg_duration * 3 FROM baseline)
```

**Error Bursts:**
```sql
SELECT toStartOfMinute(Timestamp) as time, count() as errors
FROM otel.otel_logs
WHERE SeverityText = 'ERROR'
  AND time >= now() - INTERVAL 1 HOUR
GROUP BY time
HAVING errors > 100
```

### Cardinality Analysis

**Metric Cardinality:**
```sql
SELECT MetricName,
       count() as samples,
       count(DISTINCT ResourceAttributes['k8s.pod.name']) as pods
FROM otel.otel_metrics_sum
WHERE TimeUnix >= now() - INTERVAL 1 HOUR
GROUP BY MetricName
ORDER BY pods DESC
```

## Best Practices

### Performance

1. **Use appropriate time ranges**: Start with short ranges (15min-1h) for exploration
2. **Adjust intervals**: Wider time ranges should use larger intervals (5min-1h)
3. **Limit result sets**: Use LIMIT clauses, especially for high-cardinality data
4. **Filter early**: Apply namespace/service filters to reduce query scope

### Workflow

1. **Start with Overview**: Get system-wide health picture
2. **Drill down to service**: Use Unified Observability for specific service
3. **Correlate signals**: Look for patterns across logs, traces, and metrics
4. **Use Query Builder**: For ad-hoc investigation and custom analysis
5. **Check profiles**: If latency issues, examine flamegraphs

### Alerting

While these are exploration dashboards, you can set up alerts based on:

- **Service Health Score** < 80% (Unified Observability)
- **Error Rate** > 5% (Traces, Unified Observability)
- **P95 Latency** > threshold (Trace Analytics)
- **Hourly Error Rate** > 10% (Logs Explorer)
- **Anomaly Detection**: Spikes > 3x baseline (Unified Observability)

## Advanced Features

### Dynamic Query Building

The Query Builder dashboard uses Grafana variables to construct SQL dynamically:

```sql
SELECT toStartOfInterval(TimeUnix, INTERVAL ${interval}) as time,
       ${metric_aggregation}(Value) as value
FROM otel.${metric_table}
WHERE MetricName ${metric_filter_op} '${metric_name}'
  ${namespace_filter}
  ${pod_filter}
  AND time >= now() - INTERVAL ${time_range}
${group_by_clause}
ORDER BY time
```

### Service Health Scoring

The Unified Observability dashboard calculates a composite health score:

```
Health Score = 100 - (Error Rate × 0.6) + (Latency Score × 0.4)

Latency Score:
  - P95 < 100ms: 100 points
  - P95 < 500ms: 80 points
  - P95 < 1000ms: 60 points
  - P95 > 1000ms: 40 points
```

### Pattern Detection

The Logs Explorer automatically clusters errors:

```sql
SELECT substring(Body, 1, 80) as pattern,
       count() as occurrences,
       groupArray(DISTINCT k8s.pod.name) as pods
FROM otel.otel_logs
WHERE SeverityText = 'ERROR'
GROUP BY pattern
ORDER BY occurrences DESC
```

## Troubleshooting

### Dashboard Not Loading

1. Verify ConfigMaps are deployed:
   ```bash
   kubectl get configmap -n monitoring | grep grafana-dashboards
   ```

2. Check Grafana logs:
   ```bash
   kubectl logs -n monitoring deployment/grafana
   ```

3. Restart Grafana:
   ```bash
   kubectl rollout restart -n monitoring deployment/grafana
   ```

### No Data in Dashboards

1. **Check data sources**: Ensure ClickHouse and Pyroscope are running
   ```bash
   kubectl get pods -n clickhouse
   kubectl get pods -n monitoring | grep pyroscope
   ```

2. **Verify data ingestion**: Query ClickHouse directly
   ```bash
   kubectl exec -n clickhouse clickhouse-0 -- clickhouse-client --query "SELECT count() FROM otel.otel_metrics_sum"
   ```

3. **Check time range**: Adjust dashboard time range to match your data retention

### Query Timeouts

1. **Reduce time range**: Use shorter time windows
2. **Increase interval**: Use larger aggregation intervals
3. **Add filters**: Filter by namespace, service, or pod
4. **Optimize ClickHouse**: Ensure proper indexes and table optimization

## Contributing

To add new dashboards:

1. Create JSON dashboard in Grafana UI
2. Export dashboard JSON
3. Add to appropriate ConfigMap file
4. Update this README with dashboard documentation
5. Test deployment

## References

- [Grafana Documentation](https://grafana.com/docs/)
- [ClickHouse SQL Syntax](https://clickhouse.com/docs/en/sql-reference/)
- [Pyroscope Query Language](https://grafana.com/docs/pyroscope/latest/query-data/)
- [OpenTelemetry Semantic Conventions](https://opentelemetry.io/docs/specs/semconv/)
