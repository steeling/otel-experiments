package grafana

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

// GrafanaProvider implements the Provider interface for Grafana
type GrafanaProvider struct {
	name       string
	config     providers.ProviderConfig
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

// NewGrafanaProvider creates a new Grafana provider
func NewGrafanaProvider(config providers.ProviderConfig) (providers.Provider, error) {
	return &GrafanaProvider{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// Name returns the provider name
func (g *GrafanaProvider) Name() string {
	return g.name
}

// Type returns the provider type
func (g *GrafanaProvider) Type() providers.ProviderType {
	return providers.ProviderTypeGrafana
}

// Initialize initializes the Grafana provider
func (g *GrafanaProvider) Initialize(ctx context.Context, config providers.ProviderConfig) error {
	g.config = config
	g.baseURL = config.Endpoint
	g.apiKey = config.Authentication.Token

	// Validate configuration
	if g.baseURL == "" {
		return fmt.Errorf("grafana endpoint is required")
	}
	if g.apiKey == "" {
		return fmt.Errorf("grafana API key is required")
	}

	// Test connection
	return g.HealthCheck(ctx)
}

// HealthCheck verifies Grafana is accessible
func (g *GrafanaProvider) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", g.baseURL+"/api/health", nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+g.apiKey)

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to Grafana: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("grafana health check failed: status %d", resp.StatusCode)
	}

	return nil
}

// Supports checks if Grafana supports a capability
func (g *GrafanaProvider) Supports(capability providers.Capability) bool {
	switch capability {
	case providers.CapabilityAlerting,
		providers.CapabilityDashboards,
		providers.CapabilityNotifications,
		providers.CapabilityVisualization,
		providers.CapabilitySilences,
		providers.CapabilityTemplating:
		return true
	default:
		return false
	}
}

// GetAlertingProvider returns the alerting provider interface
func (g *GrafanaProvider) GetAlertingProvider() (providers.AlertingProvider, error) {
	return &GrafanaAlertingProvider{provider: g}, nil
}

// GetDashboardProvider returns the dashboard provider interface
func (g *GrafanaProvider) GetDashboardProvider() (providers.DashboardProvider, error) {
	return &GrafanaDashboardProvider{provider: g}, nil
}

// doRequest performs an HTTP request to Grafana
func (g *GrafanaProvider) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, g.baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// GrafanaAlertingProvider implements AlertingProvider for Grafana
type GrafanaAlertingProvider struct {
	provider *GrafanaProvider
}

// CreateAlertRule creates an alert rule in Grafana
func (a *GrafanaAlertingProvider) CreateAlertRule(ctx context.Context, rule *monitoringv1alpha1.AlertRule) (string, error) {
	// Convert CRD to Grafana format
	grafanaRule, err := ConvertAlertRuleCRDToGrafana(rule)
	if err != nil {
		return "", fmt.Errorf("failed to convert alert rule: %w", err)
	}

	// Create rule group wrapper
	payload := map[string]interface{}{
		"name":     "default",
		"interval": "1m",
		"rules":    []interface{}{grafanaRule},
	}

	resp, err := a.provider.doRequest(ctx, "POST", "/api/ruler/grafana/api/v1/rules/default", payload)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create alert rule: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Return the rule UID
	return grafanaRule.UID, nil
}

// UpdateAlertRule updates an alert rule in Grafana
func (a *GrafanaAlertingProvider) UpdateAlertRule(ctx context.Context, rule *monitoringv1alpha1.AlertRule) error {
	// For Grafana, update is the same as create (upsert)
	_, err := a.CreateAlertRule(ctx, rule)
	return err
}

// DeleteAlertRule deletes an alert rule from Grafana
func (a *GrafanaAlertingProvider) DeleteAlertRule(ctx context.Context, uid string) error {
	resp, err := a.provider.doRequest(ctx, "DELETE", fmt.Sprintf("/api/ruler/grafana/api/v1/rules/default/%s", uid), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete alert rule: status %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetAlertRule retrieves an alert rule from Grafana
func (a *GrafanaAlertingProvider) GetAlertRule(ctx context.Context, uid string) (*providers.AlertRuleStatus, error) {
	resp, err := a.provider.doRequest(ctx, "GET", fmt.Sprintf("/api/v1/provisioning/alert-rules/%s", uid), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get alert rule: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &providers.AlertRuleStatus{
		UID:    uid,
		Name:   result["title"].(string),
		State:  "ok", // Would need to query alert state separately
		Health: "ok",
	}, nil
}

// ListAlertRules lists all alert rules in Grafana
func (a *GrafanaAlertingProvider) ListAlertRules(ctx context.Context) ([]providers.AlertRuleStatus, error) {
	resp, err := a.provider.doRequest(ctx, "GET", "/api/v1/provisioning/alert-rules", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list alert rules: status %d, body: %s", resp.StatusCode, string(body))
	}

	var results []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, err
	}

	statuses := make([]providers.AlertRuleStatus, len(results))
	for i, r := range results {
		statuses[i] = providers.AlertRuleStatus{
			UID:    r["uid"].(string),
			Name:   r["title"].(string),
			State:  "ok",
			Health: "ok",
		}
	}

	return statuses, nil
}

// CreateContactPoint creates a contact point in Grafana
func (a *GrafanaAlertingProvider) CreateContactPoint(ctx context.Context, cp *monitoringv1alpha1.ContactPoint) (string, error) {
	grafanaCP, err := ConvertContactPointCRDToGrafana(cp, nil) // TODO: pass secrets
	if err != nil {
		return "", err
	}

	resp, err := a.provider.doRequest(ctx, "POST", "/api/v1/provisioning/contact-points", grafanaCP)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create contact point: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result["uid"].(string), nil
}

// UpdateContactPoint updates a contact point in Grafana
func (a *GrafanaAlertingProvider) UpdateContactPoint(ctx context.Context, cp *monitoringv1alpha1.ContactPoint) error {
	grafanaCP, err := ConvertContactPointCRDToGrafana(cp, nil)
	if err != nil {
		return err
	}

	resp, err := a.provider.doRequest(ctx, "PUT", fmt.Sprintf("/api/v1/provisioning/contact-points/%s", cp.Status.GrafanaUID), grafanaCP)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update contact point: status %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteContactPoint deletes a contact point from Grafana
func (a *GrafanaAlertingProvider) DeleteContactPoint(ctx context.Context, uid string) error {
	resp, err := a.provider.doRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/provisioning/contact-points/%s", uid), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete contact point: status %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetContactPoint retrieves a contact point from Grafana
func (a *GrafanaAlertingProvider) GetContactPoint(ctx context.Context, uid string) (*providers.ContactPointStatus, error) {
	resp, err := a.provider.doRequest(ctx, "GET", fmt.Sprintf("/api/v1/provisioning/contact-points/%s", uid), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get contact point: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &providers.ContactPointStatus{
		UID:    uid,
		Name:   result["name"].(string),
		Type:   result["type"].(string),
		Health: "ok",
	}, nil
}

// CreateNotificationPolicy creates a notification policy in Grafana
func (a *GrafanaAlertingProvider) CreateNotificationPolicy(ctx context.Context, policy *monitoringv1alpha1.NotificationPolicy) (string, error) {
	grafanaPolicy, err := ConvertNotificationPolicyCRDToGrafana(policy)
	if err != nil {
		return "", err
	}

	resp, err := a.provider.doRequest(ctx, "PUT", "/api/v1/provisioning/policies", grafanaPolicy)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create notification policy: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Grafana doesn't return UID for policies, use name
	return policy.Name, nil
}

// UpdateNotificationPolicy updates a notification policy in Grafana
func (a *GrafanaAlertingProvider) UpdateNotificationPolicy(ctx context.Context, policy *monitoringv1alpha1.NotificationPolicy) error {
	_, err := a.CreateNotificationPolicy(ctx, policy) // Grafana uses PUT for create/update
	return err
}

// DeleteNotificationPolicy deletes a notification policy from Grafana
func (a *GrafanaAlertingProvider) DeleteNotificationPolicy(ctx context.Context, uid string) error {
	// Grafana uses a tree structure for policies, so we reset to default
	resp, err := a.provider.doRequest(ctx, "DELETE", "/api/v1/provisioning/policies", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete notification policy: status %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetNotificationPolicy retrieves a notification policy from Grafana
func (a *GrafanaAlertingProvider) GetNotificationPolicy(ctx context.Context, uid string) (*providers.NotificationPolicyStatus, error) {
	resp, err := a.provider.doRequest(ctx, "GET", "/api/v1/provisioning/policies", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get notification policy: status %d, body: %s", resp.StatusCode, string(body))
	}

	return &providers.NotificationPolicyStatus{
		UID:    uid,
		Name:   uid,
		Active: true,
	}, nil
}

// GetAlertStatus gets the status of an alert
func (a *GrafanaAlertingProvider) GetAlertStatus(ctx context.Context, ruleUID string) (*providers.AlertStatus, error) {
	resp, err := a.provider.doRequest(ctx, "GET", fmt.Sprintf("/api/alertmanager/grafana/api/v2/alerts?filter=alertname=%s", ruleUID), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get alert status: status %d, body: %s", resp.StatusCode, string(body))
	}

	var results []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return &providers.AlertStatus{
			RuleUID: ruleUID,
			State:   "ok",
		}, nil
	}

	result := results[0]
	return &providers.AlertStatus{
		RuleUID:     ruleUID,
		State:       result["status"].(map[string]interface{})["state"].(string),
		Annotations: convertToStringMap(result["annotations"]),
		Labels:      convertToStringMap(result["labels"]),
	}, nil
}

// ListActiveAlerts lists all active alerts
func (a *GrafanaAlertingProvider) ListActiveAlerts(ctx context.Context) ([]providers.Alert, error) {
	resp, err := a.provider.doRequest(ctx, "GET", "/api/alertmanager/grafana/api/v2/alerts", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list active alerts: status %d, body: %s", resp.StatusCode, string(body))
	}

	var results []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, err
	}

	alerts := make([]providers.Alert, 0, len(results))
	for _, r := range results {
		if state, ok := r["status"].(map[string]interface{}); ok && state["state"].(string) == "active" {
			alerts = append(alerts, providers.Alert{
				State:       "active",
				Annotations: convertToStringMap(r["annotations"]),
				Labels:      convertToStringMap(r["labels"]),
			})
		}
	}

	return alerts, nil
}

// SilenceAlert creates a silence for an alert
func (a *GrafanaAlertingProvider) SilenceAlert(ctx context.Context, silence *providers.Silence) (string, error) {
	payload := map[string]interface{}{
		"matchers":  convertMatchersToGrafana(silence.Matchers),
		"startsAt":  silence.StartsAt,
		"endsAt":    silence.EndsAt,
		"createdBy": silence.CreatedBy,
		"comment":   silence.Comment,
	}

	resp, err := a.provider.doRequest(ctx, "POST", "/api/alertmanager/grafana/api/v2/silences", payload)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create silence: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result["silenceID"].(string), nil
}

// GrafanaDashboardProvider implements DashboardProvider for Grafana
type GrafanaDashboardProvider struct {
	provider *GrafanaProvider
}

// CreateDashboard creates a dashboard in Grafana
func (d *GrafanaDashboardProvider) CreateDashboard(ctx context.Context, dashboard *providers.Dashboard) (string, error) {
	payload := map[string]interface{}{
		"dashboard": dashboard.Data,
		"folderUid": dashboard.FolderUID,
		"overwrite": false,
	}

	resp, err := d.provider.doRequest(ctx, "POST", "/api/dashboards/db", payload)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create dashboard: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result["uid"].(string), nil
}

// UpdateDashboard updates a dashboard in Grafana
func (d *GrafanaDashboardProvider) UpdateDashboard(ctx context.Context, dashboard *providers.Dashboard) error {
	payload := map[string]interface{}{
		"dashboard": dashboard.Data,
		"folderUid": dashboard.FolderUID,
		"overwrite": true,
	}

	resp, err := d.provider.doRequest(ctx, "POST", "/api/dashboards/db", payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update dashboard: status %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteDashboard deletes a dashboard from Grafana
func (d *GrafanaDashboardProvider) DeleteDashboard(ctx context.Context, uid string) error {
	resp, err := d.provider.doRequest(ctx, "DELETE", fmt.Sprintf("/api/dashboards/uid/%s", uid), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete dashboard: status %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetDashboard retrieves a dashboard from Grafana
func (d *GrafanaDashboardProvider) GetDashboard(ctx context.Context, uid string) (*providers.Dashboard, error) {
	resp, err := d.provider.doRequest(ctx, "GET", fmt.Sprintf("/api/dashboards/uid/%s", uid), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get dashboard: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	dashData := result["dashboard"].(map[string]interface{})
	return &providers.Dashboard{
		UID:         dashData["uid"].(string),
		Title:       dashData["title"].(string),
		Description: getStringOrEmpty(dashData, "description"),
		FolderUID:   getStringOrEmpty(result, "meta.folderUid"),
		Data:        dashData,
	}, nil
}

// ListDashboards lists all dashboards in Grafana
func (d *GrafanaDashboardProvider) ListDashboards(ctx context.Context) ([]providers.DashboardSummary, error) {
	resp, err := d.provider.doRequest(ctx, "GET", "/api/search?type=dash-db", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list dashboards: status %d, body: %s", resp.StatusCode, string(body))
	}

	var results []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, err
	}

	summaries := make([]providers.DashboardSummary, len(results))
	for i, r := range results {
		summaries[i] = providers.DashboardSummary{
			UID:       r["uid"].(string),
			Title:     r["title"].(string),
			FolderUID: getStringOrEmpty(r, "folderUid"),
			URL:       r["url"].(string),
		}
	}

	return summaries, nil
}

// CreateDatasource creates a datasource in Grafana
func (d *GrafanaDashboardProvider) CreateDatasource(ctx context.Context, ds *providers.Datasource) (string, error) {
	resp, err := d.provider.doRequest(ctx, "POST", "/api/datasources", ds)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create datasource: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result["uid"].(string), nil
}

// UpdateDatasource updates a datasource in Grafana
func (d *GrafanaDashboardProvider) UpdateDatasource(ctx context.Context, ds *providers.Datasource) error {
	resp, err := d.provider.doRequest(ctx, "PUT", fmt.Sprintf("/api/datasources/uid/%s", ds.UID), ds)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update datasource: status %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// DeleteDatasource deletes a datasource from Grafana
func (d *GrafanaDashboardProvider) DeleteDatasource(ctx context.Context, uid string) error {
	resp, err := d.provider.doRequest(ctx, "DELETE", fmt.Sprintf("/api/datasources/uid/%s", uid), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete datasource: status %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetDatasource retrieves a datasource from Grafana
func (d *GrafanaDashboardProvider) GetDatasource(ctx context.Context, uid string) (*providers.Datasource, error) {
	resp, err := d.provider.doRequest(ctx, "GET", fmt.Sprintf("/api/datasources/uid/%s", uid), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get datasource: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result providers.Datasource
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateFolder creates a folder in Grafana
func (d *GrafanaDashboardProvider) CreateFolder(ctx context.Context, folder *providers.Folder) (string, error) {
	resp, err := d.provider.doRequest(ctx, "POST", "/api/folders", folder)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create folder: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result["uid"].(string), nil
}

// GetFolder retrieves a folder from Grafana
func (d *GrafanaDashboardProvider) GetFolder(ctx context.Context, uid string) (*providers.Folder, error) {
	resp, err := d.provider.doRequest(ctx, "GET", fmt.Sprintf("/api/folders/%s", uid), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get folder: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result providers.Folder
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Helper functions

func convertToStringMap(val interface{}) map[string]string {
	if val == nil {
		return nil
	}
	m := val.(map[string]interface{})
	result := make(map[string]string)
	for k, v := range m {
		if s, ok := v.(string); ok {
			result[k] = s
		}
	}
	return result
}

func convertMatchersToGrafana(matchers []providers.Matcher) []map[string]interface{} {
	result := make([]map[string]interface{}, len(matchers))
	for i, m := range matchers {
		result[i] = map[string]interface{}{
			"name":    m.Name,
			"value":   m.Value,
			"isRegex": m.IsRegex,
			"isEqual": m.IsEqual,
		}
	}
	return result
}

func getStringOrEmpty(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
