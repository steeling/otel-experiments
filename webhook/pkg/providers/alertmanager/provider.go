package alertmanager

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	monitoringv1alpha1 "github.com/your-org/azure-otel/api/v1alpha1"
	"github.com/your-org/azure-otel/webhook/pkg/providers"
)

// AlertmanagerProvider implements the Provider interface for Prometheus Alertmanager
type AlertmanagerProvider struct {
	name       string
	config     providers.ProviderConfig
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

// NewAlertmanagerProvider creates a new Alertmanager provider
func NewAlertmanagerProvider(config providers.ProviderConfig) (providers.Provider, error) {
	return &AlertmanagerProvider{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// Name returns the provider name
func (a *AlertmanagerProvider) Name() string {
	return a.name
}

// Type returns the provider type
func (a *AlertmanagerProvider) Type() providers.ProviderType {
	return providers.ProviderTypeAlertmanager
}

// Initialize initializes the Alertmanager provider
func (a *AlertmanagerProvider) Initialize(ctx context.Context, config providers.ProviderConfig) error {
	a.config = config
	a.baseURL = config.Endpoint
	a.apiKey = config.Authentication.Token

	// Validate configuration
	if a.baseURL == "" {
		return fmt.Errorf("alertmanager endpoint is required")
	}

	// Test connection
	return a.HealthCheck(ctx)
}

// HealthCheck verifies Alertmanager is accessible
func (a *AlertmanagerProvider) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", a.baseURL+"/-/healthy", nil)
	if err != nil {
		return err
	}

	if a.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+a.apiKey)
	}

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to Alertmanager: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("alertmanager health check failed: status %d", resp.StatusCode)
	}

	return nil
}

// Supports checks if Alertmanager supports a capability
func (a *AlertmanagerProvider) Supports(capability providers.Capability) bool {
	switch capability {
	case providers.CapabilityNotifications,
		providers.CapabilitySilences,
		providers.CapabilityRouting:
		return true
	default:
		return false
	}
}

// GetAlertingProvider returns the alerting provider interface
func (a *AlertmanagerProvider) GetAlertingProvider() (providers.AlertingProvider, error) {
	return &AlertmanagerAlertingProvider{provider: a}, nil
}

// GetDashboardProvider returns error as Alertmanager doesn't support dashboards
func (a *AlertmanagerProvider) GetDashboardProvider() (providers.DashboardProvider, error) {
	return nil, fmt.Errorf("alertmanager does not support dashboards")
}

// doRequest performs an HTTP request to Alertmanager
func (a *AlertmanagerProvider) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, a.baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}

	if a.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+a.apiKey)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// AlertmanagerAlertingProvider implements AlertingProvider for Alertmanager
type AlertmanagerAlertingProvider struct {
	provider *AlertmanagerProvider
}

// Note: Alertmanager doesn't manage alert rules directly - that's Prometheus's job
// These methods will return errors indicating the operations are not supported

// CreateAlertRule is not supported by Alertmanager
func (a *AlertmanagerAlertingProvider) CreateAlertRule(ctx context.Context, rule *monitoringv1alpha1.AlertRule) (string, error) {
	return "", fmt.Errorf("alertmanager does not support creating alert rules - use Prometheus or Grafana")
}

// UpdateAlertRule is not supported by Alertmanager
func (a *AlertmanagerAlertingProvider) UpdateAlertRule(ctx context.Context, rule *monitoringv1alpha1.AlertRule) error {
	return fmt.Errorf("alertmanager does not support updating alert rules - use Prometheus or Grafana")
}

// DeleteAlertRule is not supported by Alertmanager
func (a *AlertmanagerAlertingProvider) DeleteAlertRule(ctx context.Context, uid string) error {
	return fmt.Errorf("alertmanager does not support deleting alert rules - use Prometheus or Grafana")
}

// GetAlertRule is not supported by Alertmanager
func (a *AlertmanagerAlertingProvider) GetAlertRule(ctx context.Context, uid string) (*providers.AlertRuleStatus, error) {
	return nil, fmt.Errorf("alertmanager does not support getting alert rules - use Prometheus or Grafana")
}

// ListAlertRules is not supported by Alertmanager
func (a *AlertmanagerAlertingProvider) ListAlertRules(ctx context.Context) ([]providers.AlertRuleStatus, error) {
	return nil, fmt.Errorf("alertmanager does not support listing alert rules - use Prometheus or Grafana")
}

// CreateContactPoint creates a receiver in Alertmanager config
// Note: This requires updating the entire Alertmanager configuration
func (a *AlertmanagerAlertingProvider) CreateContactPoint(ctx context.Context, cp *monitoringv1alpha1.ContactPoint) (string, error) {
	// Get current config
	config, err := a.getConfig(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get current config: %w", err)
	}

	// Add new receiver
	receiver := convertContactPointToReceiver(cp)
	config.Receivers = append(config.Receivers, receiver)

	// Update config
	if err := a.updateConfig(ctx, config); err != nil {
		return "", err
	}

	return cp.Name, nil
}

// UpdateContactPoint updates a receiver in Alertmanager config
func (a *AlertmanagerAlertingProvider) UpdateContactPoint(ctx context.Context, cp *monitoringv1alpha1.ContactPoint) error {
	// Get current config
	config, err := a.getConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to get current config: %w", err)
	}

	// Find and update receiver
	found := false
	receiver := convertContactPointToReceiver(cp)
	for i, r := range config.Receivers {
		if r.Name == cp.Name {
			config.Receivers[i] = receiver
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("receiver %s not found", cp.Name)
	}

	// Update config
	return a.updateConfig(ctx, config)
}

// DeleteContactPoint deletes a receiver from Alertmanager config
func (a *AlertmanagerAlertingProvider) DeleteContactPoint(ctx context.Context, uid string) error {
	// Get current config
	config, err := a.getConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to get current config: %w", err)
	}

	// Remove receiver
	newReceivers := []Receiver{}
	for _, r := range config.Receivers {
		if r.Name != uid {
			newReceivers = append(newReceivers, r)
		}
	}

	config.Receivers = newReceivers

	// Update config
	return a.updateConfig(ctx, config)
}

// GetContactPoint retrieves a receiver from Alertmanager config
func (a *AlertmanagerAlertingProvider) GetContactPoint(ctx context.Context, uid string) (*providers.ContactPointStatus, error) {
	// Get current config
	config, err := a.getConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get current config: %w", err)
	}

	// Find receiver
	for _, r := range config.Receivers {
		if r.Name == uid {
			return &providers.ContactPointStatus{
				UID:    uid,
				Name:   r.Name,
				Health: "ok",
			}, nil
		}
	}

	return nil, fmt.Errorf("receiver %s not found", uid)
}

// CreateNotificationPolicy creates a route in Alertmanager config
func (a *AlertmanagerAlertingProvider) CreateNotificationPolicy(ctx context.Context, policy *monitoringv1alpha1.NotificationPolicy) (string, error) {
	// Get current config
	config, err := a.getConfig(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get current config: %w", err)
	}

	// Convert to Alertmanager route
	route := convertNotificationPolicyToRoute(policy)

	// Add to root route
	if config.Route == nil {
		config.Route = &Route{}
	}
	config.Route.Routes = append(config.Route.Routes, route)

	// Update config
	if err := a.updateConfig(ctx, config); err != nil {
		return "", err
	}

	return policy.Name, nil
}

// UpdateNotificationPolicy updates a route in Alertmanager config
func (a *AlertmanagerAlertingProvider) UpdateNotificationPolicy(ctx context.Context, policy *monitoringv1alpha1.NotificationPolicy) error {
	// Get current config
	config, err := a.getConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to get current config: %w", err)
	}

	// Convert to Alertmanager route
	route := convertNotificationPolicyToRoute(policy)

	// Find and update route
	found := false
	if config.Route != nil {
		for i, r := range config.Route.Routes {
			if r.Receiver == policy.Name {
				config.Route.Routes[i] = route
				found = true
				break
			}
		}
	}

	if !found {
		return fmt.Errorf("route for policy %s not found", policy.Name)
	}

	// Update config
	return a.updateConfig(ctx, config)
}

// DeleteNotificationPolicy deletes a route from Alertmanager config
func (a *AlertmanagerAlertingProvider) DeleteNotificationPolicy(ctx context.Context, uid string) error {
	// Get current config
	config, err := a.getConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to get current config: %w", err)
	}

	// Remove route
	if config.Route != nil {
		newRoutes := []Route{}
		for _, r := range config.Route.Routes {
			if r.Receiver != uid {
				newRoutes = append(newRoutes, r)
			}
		}
		config.Route.Routes = newRoutes
	}

	// Update config
	return a.updateConfig(ctx, config)
}

// GetNotificationPolicy retrieves a route from Alertmanager config
func (a *AlertmanagerAlertingProvider) GetNotificationPolicy(ctx context.Context, uid string) (*providers.NotificationPolicyStatus, error) {
	// Get current config
	config, err := a.getConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get current config: %w", err)
	}

	// Find route
	if config.Route != nil {
		for _, r := range config.Route.Routes {
			if r.Receiver == uid {
				return &providers.NotificationPolicyStatus{
					UID:    uid,
					Name:   r.Receiver,
					Active: true,
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("route for policy %s not found", uid)
}

// GetAlertStatus gets the status of an alert
func (a *AlertmanagerAlertingProvider) GetAlertStatus(ctx context.Context, ruleUID string) (*providers.AlertStatus, error) {
	resp, err := a.provider.doRequest(ctx, "GET", "/api/v2/alerts", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get alerts: status %d, body: %s", resp.StatusCode, string(body))
	}

	var alerts []Alert
	if err := json.NewDecoder(resp.Body).Decode(&alerts); err != nil {
		return nil, err
	}

	// Find alert matching ruleUID
	for _, alert := range alerts {
		if alert.Labels["alertname"] == ruleUID {
			return &providers.AlertStatus{
				RuleUID:     ruleUID,
				RuleName:    ruleUID,
				State:       string(alert.Status.State),
				ActiveSince: alert.StartsAt,
				Annotations: alert.Annotations,
				Labels:      alert.Labels,
			}, nil
		}
	}

	return &providers.AlertStatus{
		RuleUID: ruleUID,
		State:   "ok",
	}, nil
}

// ListActiveAlerts lists all active alerts
func (a *AlertmanagerAlertingProvider) ListActiveAlerts(ctx context.Context) ([]providers.Alert, error) {
	resp, err := a.provider.doRequest(ctx, "GET", "/api/v2/alerts?filter=active=true", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list active alerts: status %d, body: %s", resp.StatusCode, string(body))
	}

	var alerts []Alert
	if err := json.NewDecoder(resp.Body).Decode(&alerts); err != nil {
		return nil, err
	}

	// Convert to provider.Alert
	result := make([]providers.Alert, len(alerts))
	for i, alert := range alerts {
		result[i] = providers.Alert{
			RuleName:    alert.Labels["alertname"],
			State:       string(alert.Status.State),
			ActiveSince: alert.StartsAt,
			Annotations: alert.Annotations,
			Labels:      alert.Labels,
			Receivers:   alert.Receivers,
		}
	}

	return result, nil
}

// SilenceAlert creates a silence for an alert
func (a *AlertmanagerAlertingProvider) SilenceAlert(ctx context.Context, silence *providers.Silence) (string, error) {
	payload := Silence{
		Matchers:  convertMatchersToAlertmanager(silence.Matchers),
		StartsAt:  silence.StartsAt,
		EndsAt:    silence.EndsAt,
		CreatedBy: silence.CreatedBy,
		Comment:   silence.Comment,
	}

	resp, err := a.provider.doRequest(ctx, "POST", "/api/v2/silences", payload)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create silence: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result["silenceID"].(string), nil
}

// Helper methods

func (a *AlertmanagerAlertingProvider) getConfig(ctx context.Context) (*AlertmanagerConfig, error) {
	resp, err := a.provider.doRequest(ctx, "GET", "/api/v2/status", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get config: status %d, body: %s", resp.StatusCode, string(body))
	}

	var status struct {
		Config AlertmanagerConfig `json:"config"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, err
	}

	return &status.Config, nil
}

func (a *AlertmanagerAlertingProvider) updateConfig(ctx context.Context, config *AlertmanagerConfig) error {
	// Note: Alertmanager doesn't have a direct API to update config
	// This would typically require updating the config file and reloading
	// For a production implementation, you'd use the Alertmanager config operator
	// or a config management system
	return fmt.Errorf("updating alertmanager config requires reloading - use Alertmanager config operator")
}

// Conversion helpers

func convertContactPointToReceiver(cp *monitoringv1alpha1.ContactPoint) Receiver {
	receiver := Receiver{
		Name: cp.Name,
	}

	// Convert based on type
	switch cp.Spec.Type {
	case "slack":
		if cp.Spec.Slack != nil {
			receiver.SlackConfigs = []SlackConfig{
				{
					APIURL:   "", // Would come from secret
					Channel:  cp.Spec.Slack.Channel,
					Username: cp.Spec.Slack.Username,
					Title:    cp.Spec.Slack.Title,
					Text:     cp.Spec.Slack.Text,
				},
			}
		}
	case "pagerduty":
		if cp.Spec.PagerDuty != nil {
			receiver.PagerdutyConfigs = []PagerdutyConfig{
				{
					ServiceKey: "", // Would come from secret
					Severity:   cp.Spec.PagerDuty.Severity,
					Class:      cp.Spec.PagerDuty.Class,
					Component:  cp.Spec.PagerDuty.Component,
				},
			}
		}
	case "email":
		if cp.Spec.Email != nil {
			receiver.EmailConfigs = []EmailConfig{
				{
					To:      cp.Spec.Email.To,
					Subject: cp.Spec.Email.Subject,
				},
			}
		}
	case "webhook":
		if cp.Spec.Webhook != nil {
			receiver.WebhookConfigs = []WebhookConfig{
				{
					URL:        cp.Spec.Webhook.URL,
					HTTPConfig: &HTTPConfig{},
				},
			}
		}
	}

	return receiver
}

func convertNotificationPolicyToRoute(policy *monitoringv1alpha1.NotificationPolicy) Route {
	route := Route{
		Receiver:       policy.Spec.Receivers[0].ContactPointRef.Name,
		GroupBy:        policy.Spec.GroupBy,
		GroupWait:      policy.Spec.GroupWait,
		GroupInterval:  policy.Spec.GroupInterval,
		RepeatInterval: policy.Spec.RepeatInterval,
	}

	// Convert matchers
	if len(policy.Spec.Matchers) > 0 {
		matchers := make([]Matcher, len(policy.Spec.Matchers))
		for i, m := range policy.Spec.Matchers {
			matchers[i] = Matcher{
				Name:  m.Label,
				Value: m.Value,
				Regex: m.Operator == "=~" || m.Operator == "!~",
			}
		}
		route.Matchers = matchers
	}

	return route
}

func convertMatchersToAlertmanager(matchers []providers.Matcher) []Matcher {
	result := make([]Matcher, len(matchers))
	for i, m := range matchers {
		result[i] = Matcher{
			Name:  m.Name,
			Value: m.Value,
			Regex: m.IsRegex,
		}
	}
	return result
}
