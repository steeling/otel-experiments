package providers

import (
	"context"

	monitoringv1alpha1 "github.com/your-org/azure-otel/api/v1alpha1"
)

// Provider represents a pluggable observability provider (Grafana, Alertmanager, custom, etc.)
type Provider interface {
	// Name returns the provider name (e.g., "grafana", "alertmanager")
	Name() string

	// Type returns the provider type
	Type() ProviderType

	// Initialize initializes the provider with configuration
	Initialize(ctx context.Context, config ProviderConfig) error

	// HealthCheck verifies the provider is accessible and healthy
	HealthCheck(ctx context.Context) error

	// Supports checks if the provider supports a specific capability
	Supports(capability Capability) bool

	// GetAlertingProvider returns the alerting provider interface if supported
	GetAlertingProvider() (AlertingProvider, error)

	// GetDashboardProvider returns the dashboard provider interface if supported
	GetDashboardProvider() (DashboardProvider, error)
}

// AlertingProvider defines the interface for alerting operations
type AlertingProvider interface {
	// Alert Rule operations
	CreateAlertRule(ctx context.Context, rule *monitoringv1alpha1.AlertRule) (string, error)
	UpdateAlertRule(ctx context.Context, rule *monitoringv1alpha1.AlertRule) error
	DeleteAlertRule(ctx context.Context, uid string) error
	GetAlertRule(ctx context.Context, uid string) (*AlertRuleStatus, error)
	ListAlertRules(ctx context.Context) ([]AlertRuleStatus, error)

	// Contact Point operations
	CreateContactPoint(ctx context.Context, cp *monitoringv1alpha1.ContactPoint) (string, error)
	UpdateContactPoint(ctx context.Context, cp *monitoringv1alpha1.ContactPoint) error
	DeleteContactPoint(ctx context.Context, uid string) error
	GetContactPoint(ctx context.Context, uid string) (*ContactPointStatus, error)

	// Notification Policy operations
	CreateNotificationPolicy(ctx context.Context, policy *monitoringv1alpha1.NotificationPolicy) (string, error)
	UpdateNotificationPolicy(ctx context.Context, policy *monitoringv1alpha1.NotificationPolicy) error
	DeleteNotificationPolicy(ctx context.Context, uid string) error
	GetNotificationPolicy(ctx context.Context, uid string) (*NotificationPolicyStatus, error)

	// Alert Status operations
	GetAlertStatus(ctx context.Context, ruleUID string) (*AlertStatus, error)
	ListActiveAlerts(ctx context.Context) ([]Alert, error)
	SilenceAlert(ctx context.Context, silence *Silence) (string, error)
}

// DashboardProvider defines the interface for dashboard operations
type DashboardProvider interface {
	// Dashboard operations
	CreateDashboard(ctx context.Context, dashboard *Dashboard) (string, error)
	UpdateDashboard(ctx context.Context, dashboard *Dashboard) error
	DeleteDashboard(ctx context.Context, uid string) error
	GetDashboard(ctx context.Context, uid string) (*Dashboard, error)
	ListDashboards(ctx context.Context) ([]DashboardSummary, error)

	// Datasource operations
	CreateDatasource(ctx context.Context, ds *Datasource) (string, error)
	UpdateDatasource(ctx context.Context, ds *Datasource) error
	DeleteDatasource(ctx context.Context, uid string) error
	GetDatasource(ctx context.Context, uid string) (*Datasource, error)

	// Folder operations
	CreateFolder(ctx context.Context, folder *Folder) (string, error)
	GetFolder(ctx context.Context, uid string) (*Folder, error)
}

// ProviderType represents the type of provider
type ProviderType string

const (
	ProviderTypeGrafana       ProviderType = "grafana"
	ProviderTypeAlertmanager  ProviderType = "alertmanager"
	ProviderTypeCustomWebhook ProviderType = "webhook"
)

// Capability represents a provider capability
type Capability string

const (
	CapabilityAlerting       Capability = "alerting"
	CapabilityDashboards     Capability = "dashboards"
	CapabilityNotifications  Capability = "notifications"
	CapabilityVisualization  Capability = "visualization"
	CapabilitySilences       Capability = "silences"
	CapabilityRouting        Capability = "routing"
	CapabilityTemplating     Capability = "templating"
	CapabilityMultiTenancy   Capability = "multi-tenancy"
)

// ProviderConfig contains provider configuration
type ProviderConfig struct {
	// Type is the provider type
	Type ProviderType

	// Endpoint is the provider API endpoint
	Endpoint string

	// Authentication contains credentials
	Authentication AuthConfig

	// TLS configuration
	TLS *TLSConfig

	// Custom settings specific to provider type
	Settings map[string]string
}

// AuthConfig contains authentication configuration
type AuthConfig struct {
	// Type of authentication (token, basic, etc.)
	Type string

	// Token for bearer token auth
	Token string

	// Username for basic auth
	Username string

	// Password for basic auth
	Password string

	// SecretRef references a Kubernetes secret
	SecretRef *SecretReference
}

// TLSConfig contains TLS configuration
type TLSConfig struct {
	// InsecureSkipVerify skips TLS verification
	InsecureSkipVerify bool

	// CACert is the CA certificate
	CACert string

	// ClientCert is the client certificate
	ClientCert string

	// ClientKey is the client key
	ClientKey string
}

// SecretReference references a Kubernetes secret
type SecretReference struct {
	Name      string
	Namespace string
	Key       string
}

// AlertRuleStatus represents the status of an alert rule
type AlertRuleStatus struct {
	UID             string
	Name            string
	State           string // "ok", "pending", "alerting", "error", "no_data"
	Health          string // "ok", "error"
	LastEvaluation  string
	EvaluationTime  float64
	Error           string
}

// ContactPointStatus represents the status of a contact point
type ContactPointStatus struct {
	UID              string
	Name             string
	Type             string
	LastNotification string
	Health           string
	Error            string
}

// NotificationPolicyStatus represents the status of a notification policy
type NotificationPolicyStatus struct {
	UID    string
	Name   string
	Active bool
	Error  string
}

// AlertStatus represents the current status of an alert
type AlertStatus struct {
	RuleUID     string
	RuleName    string
	State       string
	ActiveSince string
	Annotations map[string]string
	Labels      map[string]string
	Value       string
}

// Alert represents an active alert
type Alert struct {
	UID         string
	RuleUID     string
	RuleName    string
	State       string
	ActiveSince string
	Annotations map[string]string
	Labels      map[string]string
	Value       string
	Receivers   []string
}

// Silence represents an alert silence
type Silence struct {
	UID       string
	Matchers  []Matcher
	StartsAt  string
	EndsAt    string
	CreatedBy string
	Comment   string
}

// Matcher represents a label matcher for silences
type Matcher struct {
	Name    string
	Value   string
	IsRegex bool
	IsEqual bool
}

// Dashboard represents a dashboard
type Dashboard struct {
	UID         string
	Title       string
	Description string
	Tags        []string
	FolderUID   string
	Data        map[string]interface{}
}

// DashboardSummary represents a dashboard summary
type DashboardSummary struct {
	UID         string
	Title       string
	Description string
	Tags        []string
	FolderUID   string
	URL         string
}

// Datasource represents a datasource
type Datasource struct {
	UID      string
	Name     string
	Type     string
	URL      string
	Access   string
	Settings map[string]interface{}
}

// Folder represents a dashboard folder
type Folder struct {
	UID   string
	Title string
}
