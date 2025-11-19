# Auto-Instrumentation Guide

Alloy now provides **zero-code observability** through:
1. **Beyla** - Auto-generates traces from HTTP/gRPC traffic
2. **pprof Scraping** - Pulls profiles from Go apps
3. **eBPF Profiling** - Continuous profiling of all processes

## 🚀 Quick Start

### Option 1: Beyla Auto-Instrumentation (Any Language)

Beyla automatically instruments HTTP/gRPC services **without code changes**.

**No configuration needed!** Beyla will auto-discover services on ports: `80, 443, 8080, 8443, 3000, 4000, 5000, 6000, 9090`

Just deploy your app:
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
spec:
  template:
    spec:
      containers:
      - name: app
        image: my-app:latest
        ports:
        - containerPort: 8080  # Beyla will auto-instrument this
```

**Traces will automatically appear** in Grafana!

### Option 2: pprof Scraping (Go Apps)

If your Go app exposes pprof endpoints, annotate it for scraping:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-go-app
spec:
  template:
    metadata:
      annotations:
        pprof.io/scrape: "true"       # Enable scraping
        pprof.io/port: "6060"          # pprof port (default: 6060)
        pprof.io/app-name: "my-go-app" # Service name
    spec:
      containers:
      - name: app
        image: my-go-app:latest
        ports:
        - containerPort: 8080  # App port
        - containerPort: 6060  # pprof port
```

**Go code to expose pprof:**
```go
import _ "net/http/pprof"
import "net/http"

func main() {
    // Your app code...

    // Expose pprof on :6060
    go func() {
        http.ListenAndServe(":6060", nil)
    }()
}
```

### Option 3: eBPF Profiling (Already Running!)

eBPF profiling is **already enabled** for all pods - no configuration needed!

## 📊 What You Get

### Beyla Traces
- ✅ HTTP request/response spans
- ✅ Latency measurements
- ✅ Status codes
- ✅ Service-to-service calls
- ✅ Kubernetes metadata

**View in:** Trace Explorer dashboard

### pprof Profiles
- ✅ CPU profiles (where time is spent)
- ✅ Memory profiles (heap allocations)
- ✅ Goroutine profiles
- ✅ Block profiles (blocking operations)
- ✅ Mutex profiles (lock contention)

**View in:** Profiles dashboard or Pyroscope UI

### eBPF Profiles
- ✅ System-wide CPU usage
- ✅ On-CPU flamegraphs
- ✅ All languages (Go, Python, Java, C++, Rust, etc.)

**View in:** Profiles dashboard

## 🔍 Verification

### Check Beyla is Instrumenting

```bash
# Check Alloy logs for Beyla
kubectl logs -n monitoring daemonset/alloy-daemonset | grep beyla

# You should see:
# "discovered service" service="my-app"
```

### Check pprof Scraping

```bash
# Check Alloy logs for pprof scraping
kubectl logs -n monitoring daemonset/alloy-daemonset | grep pprof

# Test pprof endpoint directly
kubectl port-forward deployment/my-go-app 6060:6060
curl http://localhost:6060/debug/pprof/
```

### Check Profiles Arriving

```bash
# Check Pyroscope for apps
kubectl port-forward -n monitoring svc/pyroscope 4040:4040
# Open http://localhost:4040
# You should see your apps in the dropdown
```

## 📝 Complete Example

Here's a complete Go app with all observability enabled:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: demo-app-full
  namespace: default
spec:
  replicas: 2
  selector:
    matchLabels:
      app: demo-app-full
  template:
    metadata:
      labels:
        app: demo-app-full
      annotations:
        # Enable pprof scraping
        pprof.io/scrape: "true"
        pprof.io/port: "6060"
        pprof.io/app-name: "demo-app-full"
    spec:
      containers:
      - name: app
        image: your-go-app:latest
        ports:
        - name: http
          containerPort: 8080  # Beyla auto-instruments
        - name: pprof
          containerPort: 6060  # pprof endpoint
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "500m"
---
apiVersion: v1
kind: Service
metadata:
  name: demo-app-full
spec:
  selector:
    app: demo-app-full
  ports:
  - name: http
    port: 80
    targetPort: 8080
  - name: pprof
    port: 6060
    targetPort: 6060
```

**Go application code:**

```go
package main

import (
    "fmt"
    "log"
    "net/http"
    _ "net/http/pprof"  // Enable pprof
)

func main() {
    // Start pprof server
    go func() {
        log.Println("Starting pprof on :6060")
        log.Fatal(http.ListenAndServe(":6060", nil))
    }()

    // Your application handlers
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello World!")
    })

    http.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
        // Your API logic
        fmt.Fprintf(w, `{"users": []}`)
    })

    // Start main server (Beyla will auto-instrument this)
    log.Println("Starting server on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

## 🎯 Data Flow

```
Your App (port 8080)
    ↓
    ├─→ Beyla (eBPF) → Traces → ClickHouse
    ├─→ pprof (port 6060) → Profiles → Pyroscope
    └─→ eBPF Profiling → Profiles → Pyroscope
```

## 🔧 Troubleshooting

### No traces appearing

```bash
# Check if Beyla discovered your service
kubectl logs -n monitoring daemonset/alloy-daemonset | grep "discovered service"

# Check if service is on a supported port
# Beyla watches: 80, 443, 8080, 8443, 3000, 4000, 5000, 6000, 9090
```

### No profiles from pprof

```bash
# Verify annotation is set
kubectl get pod POD_NAME -o yaml | grep pprof

# Test pprof endpoint
kubectl port-forward POD_NAME 6060:6060
curl http://localhost:6060/debug/pprof/

# Check Alloy discovered it
kubectl logs -n monitoring daemonset/alloy-daemonset | grep "pprof"
```

### Profiles empty in Pyroscope

```bash
# Wait 30 seconds for first scrape
# Check Pyroscope has data
kubectl exec -n monitoring pyroscope-0 -- wget -q -O- http://localhost:4040/api/apps
```

## 📚 Next Steps

1. ✅ Deploy an app - Beyla auto-instruments it
2. ✅ Add pprof annotations for Go apps
3. ✅ View traces in Trace Explorer
4. ✅ View profiles in Profiles dashboard
5. ✅ Correlate traces → profiles → logs

No SDK installation required! 🎉
