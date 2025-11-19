package types

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Collector defines the desired state of a Collector
type Collector struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   CollectorSpec   `json:"spec,omitempty"`
	Status CollectorStatus `json:"status,omitempty"`
}

// CollectorSpec defines the specification for a Collector
type CollectorSpec struct {
	// Mode determines the deployment type: daemonset, statefulset, both, or deployment
	Mode string `json:"mode,omitempty"`

	// DaemonSet configuration
	DaemonSet *DaemonSetConfig `json:"daemonset,omitempty"`

	// StatefulSet configuration
	StatefulSet *StatefulSetConfig `json:"statefulset,omitempty"`

	// Deployment configuration
	Deployment *DeploymentConfig `json:"deployment,omitempty"`

	// Image configuration
	Image *ImageConfig `json:"image,omitempty"`

	// Receivers configuration
	Receivers *ReceiversConfig `json:"receivers,omitempty"`

	// Processors configuration
	Processors *ProcessorsConfig `json:"processors,omitempty"`

	// Exporters configuration
	Exporters []ExporterConfig `json:"exporters,omitempty"`

	// StorageRefs references to Storage resources
	StorageRefs []StorageRef `json:"storageRefs,omitempty"`

	// RawAlloyConfig allows specifying raw Alloy config (escape hatch)
	RawAlloyConfig string `json:"rawAlloyConfig,omitempty"`
}

// DaemonSetConfig defines DaemonSet-specific configuration
type DaemonSetConfig struct {
	Enabled     bool                  `json:"enabled,omitempty"`
	HostNetwork bool                  `json:"hostNetwork,omitempty"`
	HostPID     bool                  `json:"hostPID,omitempty"`
	Resources   *ResourceRequirements `json:"resources,omitempty"`
	VolumeMounts []VolumeMount        `json:"volumeMounts,omitempty"`
	Volumes      []Volume             `json:"volumes,omitempty"`
}

// StatefulSetConfig defines StatefulSet-specific configuration
type StatefulSetConfig struct {
	Enabled      bool                  `json:"enabled,omitempty"`
	Replicas     int32                 `json:"replicas,omitempty"`
	Resources    *ResourceRequirements `json:"resources,omitempty"`
	VolumeMounts []VolumeMount         `json:"volumeMounts,omitempty"`
	Volumes      []Volume              `json:"volumes,omitempty"`
}

// DeploymentConfig defines Deployment-specific configuration
type DeploymentConfig struct {
	Enabled      bool                  `json:"enabled,omitempty"`
	Replicas     int32                 `json:"replicas,omitempty"`
	Resources    *ResourceRequirements `json:"resources,omitempty"`
	VolumeMounts []VolumeMount         `json:"volumeMounts,omitempty"`
	Volumes      []Volume              `json:"volumes,omitempty"`
}

// ImageConfig defines the container image configuration
type ImageConfig struct {
	Repository string `json:"repository,omitempty"`
	Tag        string `json:"tag,omitempty"`
	PullPolicy string `json:"pullPolicy,omitempty"`
}

// ReceiversConfig defines all receiver configurations
type ReceiversConfig struct {
	OTLP      *OTLPReceiverConfig   `json:"otlp,omitempty"`
	Jaeger    *JaegerReceiverConfig `json:"jaeger,omitempty"`
	Zipkin    *ZipkinReceiverConfig `json:"zipkin,omitempty"`
	PProf     *PProfReceiverConfig  `json:"pprof,omitempty"`
	Pyroscope *PyroscopeReceiverConfig `json:"pyroscope,omitempty"`
}

// OTLPReceiverConfig defines OTLP receiver configuration
type OTLPReceiverConfig struct {
	GRPC *OTLPProtocolConfig `json:"grpc,omitempty"`
	HTTP *OTLPProtocolConfig `json:"http,omitempty"`
}

// OTLPProtocolConfig defines protocol-specific config
type OTLPProtocolConfig struct {
	Enabled  bool   `json:"enabled,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`
}

// JaegerReceiverConfig defines Jaeger receiver configuration
type JaegerReceiverConfig struct {
	GRPC         *OTLPProtocolConfig `json:"grpc,omitempty"`
	ThriftHTTP   *OTLPProtocolConfig `json:"thriftHttp,omitempty"`
	ThriftCompact *OTLPProtocolConfig `json:"thriftCompact,omitempty"`
}

// ZipkinReceiverConfig defines Zipkin receiver configuration
type ZipkinReceiverConfig struct {
	HTTP *OTLPProtocolConfig `json:"http,omitempty"`
}

// PProfReceiverConfig defines pprof receiver configuration
type PProfReceiverConfig struct {
	HTTP *OTLPProtocolConfig `json:"http,omitempty"`
}

// PyroscopeReceiverConfig defines Pyroscope receiver configuration
type PyroscopeReceiverConfig struct {
	HTTP *OTLPProtocolConfig `json:"http,omitempty"`
}

// ProcessorsConfig defines processor configurations
type ProcessorsConfig struct {
	Global []ProcessorConfig `json:"global,omitempty"`
	Metrics []ProcessorConfig `json:"metrics,omitempty"`
	Logs   []ProcessorConfig `json:"logs,omitempty"`
	Traces []ProcessorConfig `json:"traces,omitempty"`
}

// ProcessorConfig defines a single processor
type ProcessorConfig struct {
	Name   string                 `json:"name"`
	Type   string                 `json:"type"`
	Config map[string]interface{} `json:"config,omitempty"`
}

// ExporterConfig defines an exporter configuration
type ExporterConfig struct {
	Name     string                 `json:"name"`
	Type     string                 `json:"type"`
	Endpoint string                 `json:"endpoint,omitempty"`
	Config   map[string]interface{} `json:"config,omitempty"`
}

// StorageRef references a Storage resource
type StorageRef struct {
	Name string `json:"name"`
}

// ResourceRequirements defines compute resource requirements
type ResourceRequirements struct {
	Requests map[string]string `json:"requests,omitempty"`
	Limits   map[string]string `json:"limits,omitempty"`
}

// VolumeMount defines a volume mount
type VolumeMount struct {
	Name      string `json:"name"`
	MountPath string `json:"mountPath"`
}

// Volume defines a volume
type Volume struct {
	Name     string                 `json:"name"`
	HostPath *HostPathVolumeSource  `json:"hostPath,omitempty"`
	ConfigMap *ConfigMapVolumeSource `json:"configMap,omitempty"`
}

// HostPathVolumeSource defines a host path volume
type HostPathVolumeSource struct {
	Path string `json:"path"`
	Type string `json:"type,omitempty"`
}

// ConfigMapVolumeSource defines a configmap volume
type ConfigMapVolumeSource struct {
	Name string `json:"name"`
}

// CollectorStatus defines the observed state of Collector
type CollectorStatus struct {
	Ready              string `json:"ready,omitempty"`
	Phase              string `json:"phase,omitempty"`
	ObservedGeneration int64  `json:"observedGeneration,omitempty"`
}

// ScrapeConfig defines the desired state of a ScrapeConfig
type ScrapeConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ScrapeConfigSpec   `json:"spec,omitempty"`
	Status ScrapeConfigStatus `json:"status,omitempty"`
}

// ScrapeConfigSpec defines the specification for a ScrapeConfig
type ScrapeConfigSpec struct {
	// CollectorRef references the Collector to use
	CollectorRef CollectorRef `json:"collectorRef"`

	// Type of data to collect: metrics, logs, traces, profiles
	Type string `json:"type"`

	// Metrics-specific configuration
	Metrics *MetricsConfig `json:"metrics,omitempty"`

	// Logs-specific configuration
	Logs *LogsConfig `json:"logs,omitempty"`

	// Traces-specific configuration (push-based, no scraping needed)
	Traces *TracesConfig `json:"traces,omitempty"`

	// Profiles-specific configuration
	Profiles *ProfilesConfig `json:"profiles,omitempty"`
}

// CollectorRef references a Collector
type CollectorRef struct {
	Name string `json:"name"`
	Tier string `json:"tier,omitempty"` // daemonset or statefulset
}

// MetricsConfig defines metrics collection configuration
type MetricsConfig struct {
	// Discovery method: servicemonitor, podmonitor, annotations, kubelet, static, kubernetes
	Discovery string `json:"discovery"`

	// ServiceMonitor configuration
	ServiceMonitor *ServiceMonitorConfig `json:"servicemonitor,omitempty"`

	// PodMonitor configuration
	PodMonitor *PodMonitorConfig `json:"podmonitor,omitempty"`

	// Annotations configuration
	Annotations *AnnotationsConfig `json:"annotations,omitempty"`

	// Kubelet configuration
	Kubelet *KubeletConfig `json:"kubelet,omitempty"`

	// Static targets configuration
	Static *StaticConfig `json:"static,omitempty"`

	// Scrape parameters
	Interval      string `json:"interval,omitempty"`
	Timeout       string `json:"timeout,omitempty"`
	Path          string `json:"path,omitempty"`
	Scheme        string `json:"scheme,omitempty"`

	// Relabeling
	RelabelConfigs       []RelabelConfig `json:"relabelConfigs,omitempty"`
	MetricRelabelConfigs []RelabelConfig `json:"metricRelabelConfigs,omitempty"`
}

// ServiceMonitorConfig defines ServiceMonitor-based discovery
type ServiceMonitorConfig struct {
	Selector          map[string]string `json:"selector,omitempty"`
	NamespaceSelector NamespaceSelector `json:"namespaceSelector,omitempty"`
}

// PodMonitorConfig defines PodMonitor-based discovery
type PodMonitorConfig struct {
	Selector          map[string]string `json:"selector,omitempty"`
	NamespaceSelector NamespaceSelector `json:"namespaceSelector,omitempty"`
}

// AnnotationsConfig defines annotation-based discovery
type AnnotationsConfig struct {
	Namespaces []string `json:"namespaces,omitempty"`
}

// KubeletConfig defines kubelet-based discovery
type KubeletConfig struct {
	Enabled   bool              `json:"enabled,omitempty"`
	Endpoint  string            `json:"endpoint,omitempty"`
	Endpoints []KubeletEndpoint `json:"endpoints,omitempty"`
}

// KubeletEndpoint defines a kubelet endpoint to scrape
type KubeletEndpoint struct {
	Type string `json:"type"` // cadvisor, kubelet, pods, probes, metrics
	Path string `json:"path,omitempty"`
}

// StaticConfig defines static targets
type StaticConfig struct {
	Targets []string `json:"targets"`
}

// NamespaceSelector defines namespace selection
type NamespaceSelector struct {
	Any        bool     `json:"any,omitempty"`
	MatchNames []string `json:"matchNames,omitempty"`
}

// RelabelConfig defines a relabeling rule
type RelabelConfig struct {
	SourceLabels []string `json:"sourceLabels,omitempty"`
	Separator    string   `json:"separator,omitempty"`
	TargetLabel  string   `json:"targetLabel,omitempty"`
	Regex        string   `json:"regex,omitempty"`
	Modulus      uint64   `json:"modulus,omitempty"`
	Replacement  string   `json:"replacement,omitempty"`
	Action       string   `json:"action,omitempty"` // replace, keep, drop, etc.
}

// LogsConfig defines logs collection configuration
type LogsConfig struct {
	Discovery string                 `json:"discovery"` // pods, files, journald
	Config    map[string]interface{} `json:"config,omitempty"`
}

// TracesConfig defines traces configuration (push-based)
type TracesConfig struct {
	// No scraping config needed - traces are pushed to receivers
}

// ProfilesConfig defines profiling configuration
type ProfilesConfig struct {
	Discovery string                 `json:"discovery"` // pprof, ebpf
	Config    map[string]interface{} `json:"config,omitempty"`
}

// ScrapeConfigStatus defines the observed state of ScrapeConfig
type ScrapeConfigStatus struct {
	Applied bool   `json:"applied,omitempty"`
	Message string `json:"message,omitempty"`
}

// Storage defines the desired state of a Storage backend
type Storage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   StorageSpec   `json:"spec,omitempty"`
	Status StorageStatus `json:"status,omitempty"`
}

// StorageSpec defines the specification for a Storage
type StorageSpec struct {
	Type         string                 `json:"type"` // clickhouse, prometheus, tempo, loki, azuremonitor
	ClickHouse   *ClickHouseConfig      `json:"clickhouse,omitempty"`
	Prometheus   *PrometheusConfig      `json:"prometheus,omitempty"`
	AzureMonitor *AzureMonitorConfig    `json:"azuremonitor,omitempty"`
}

// ClickHouseConfig defines ClickHouse storage configuration
type ClickHouseConfig struct {
	Mode     string                 `json:"mode"` // operator, standalone
	Endpoint string                 `json:"endpoint,omitempty"`
	Config   map[string]interface{} `json:"config,omitempty"`
}

// PrometheusConfig defines Prometheus storage configuration
type PrometheusConfig struct {
	RemoteWriteURL string                 `json:"remoteWriteUrl"`
	Config         map[string]interface{} `json:"config,omitempty"`
}

// AzureMonitorConfig defines Azure Monitor configuration
type AzureMonitorConfig struct {
	Endpoint string                 `json:"endpoint"`
	Config   map[string]interface{} `json:"config,omitempty"`
}

// StorageStatus defines the observed state of Storage
type StorageStatus struct {
	Ready    bool   `json:"ready,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`
	Message  string `json:"message,omitempty"`
}
