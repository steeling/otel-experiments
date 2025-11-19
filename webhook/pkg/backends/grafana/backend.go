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
	"github.com/your-org/azure-otel/webhook/pkg/backends"
)

// GrafanaBackend implements the Backend interface for Grafana
type GrafanaBackend struct {
	name       string
	config     backends.BackendConfig
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

// NewGrafanaBackend creates a new Grafana backend
func NewGrafanaBackend(config backends.BackendConfig) (backends.Backend, error) {
	return &GrafanaBackend{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// Name returns the backend name
func (g *GrafanaBackend) Name() string {
	return g.name
}

// Type returns the backend type
func (g *GrafanaBackend) Type() backends.BackendType {
	return backends.BackendTypeGrafana
}

// Initialize initializes the Grafana backend
func (g *GrafanaBackend) Initialize(ctx context.Context, config backends.BackendConfig) error {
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
func (g *GrafanaBackend) HealthCheck(ctx context.Context) error {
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
func (g *GrafanaBackend) Supports(capability backends.Capability) bool {
	switch capability {
	case backends.CapabilityAlerting,
		backends.CapabilityDashboards,
		backends.CapabilityNotifications,
		backends.CapabilityVisualization,
		backends.CapabilitySilences,
		backends.CapabilityTemplating:
		return true
	default:
		return false
	}
}

// GetAlertingBackend returns the alerting backend interface
func (g *GrafanaBackend) GetAlertingBackend() (backends.AlertingBackend, error) {
	return &GrafanaAlertingBackend{backend: g}, nil
}

// GetDashboardBackend returns the dashboard backend interface
func (g *GrafanaBackend) GetDashboardBackend() (backends.DashboardBackend, error) {
	return &GrafanaDashboardBackend{backend: g}, nil
}

// doRequest performs an HTTP request to Grafana
func (g *GrafanaBackend) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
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

// GrafanaAlertingBackend implements AlertingBackend for Grafana
type GrafanaAlertingBackend struct {
	backend *GrafanaBackend
}

// CreateAlertRule creates an alert rule in Grafana
func (a *GrafanaAlertingBackend) CreateAlertRule(ctx context.Context, rule *monitoringv1alpha1.AlertRule) (string, error) {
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

	resp, err := a.backend.doRequest(ctx, "POST", "/api/ruler/grafana/api/v1/rules/default", payload)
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
func (a *GrafanaAlertingBackend) UpdateAlertRule(ctx context.Context, rule *monitoringv1alpha1.AlertRule) error {
	// For Grafana, update is the same as create (upsert)
	_, err := a.CreateAlertRule(ctx, rule)
	return err
}

// DeleteAlertRule deletes an alert rule from Grafana
func (a *GrafanaAlertingBackend) DeleteAlertRule(ctx context.Context, uid string) error {
	resp, err := a.backend.doRequest(ctx, "DELETE", fmt.Sprintf("/api/ruler/grafana/api/v1/rules/default/%s", uid), nil)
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
func (a *GrafanaAlertingBackend) GetAlertRule(ctx context.Context, uid string) (*backends.AlertRuleStatus, error) {
	resp, err := a.backend.doRequest(ctx, "GET", fmt.Sprintf("/api/v1/provisioning/alert-rules/%s", uid), nil)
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

	return &backends.AlertRuleStatus{
		UID:    uid,
		Name:   result["title"].(string),
		State:  "ok", // Would need to query alert state separately
		Health: "ok",
	}, nil
}

// ListAlertRules lists all alert rules in Grafana
func (a *GrafanaAlertingBackend) ListAlertRules(ctx context.Context) ([]backends.AlertRuleStatus, error) {
	resp, err := a.backend.doRequest(ctx, "GET", "/api/v1/provisioning/alert-rules", nil)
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

	statuses := make([]backends.AlertRuleStatus, len(results))
	for i, r := range results {
		statuses[i] = backends.AlertRuleStatus{
			UID:    r["uid"].(string),
			Name:   r["title"].(string),
			State:  "ok",
			Health: "ok",
		}
	}

	return statuses, nil
}

// CreateContactPoint creates a contact point in Grafana
func (a *GrafanaAlertingBackend) CreateContactPoint(ctx context.Context, cp *monitoringv1alpha1.ContactPoint) (string, error) {
	grafanaCP, err := ConvertContactPointCRDToGrafana(cp, nil) // TODO: pass secrets
	if err != nil {
		return "", err
	}

	resp, err := a.backend.doRequest(ctx, "POST", "/api/v1/provisioning/contact-points", grafanaCP)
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
func (a *GrafanaAlertingBackend) UpdateContactPoint(ctx context.Context, cp *monitoringv1alpha1.ContactPoint) error {
	grafanaCP, err := ConvertContactPointCRDToGrafana(cp, nil)
	if err != nil {
		return err
	}

	resp, err := a.backend.doRequest(ctx, "PUT", fmt.Sprintf("/api/v1/provisioning/contact-points/%s", cp.Status.GrafanaUID), grafanaCP)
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
func (a *GrafanaAlertingBackend) DeleteContactPoint(ctx context.Context, uid string) error {
	resp, err := a.backend.doRequest(ctx, "DELETE", fmt.Sprintf("/api/v1/provisioning/contact-points/%s", uid), nil)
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
func (a *GrafanaAlertingBackend) GetContactPoint(ctx context.Context, uid string) (*backends.ContactPointStatus, error) {
	resp, err := a.backend.doRequest(ctx, "GET", fmt.Sprintf("/api/v1/provisioning/contact-points/%s", uid), nil)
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

	return &backends.ContactPointStatus{
		UID:    uid,
		Name:   result["name"].(string),
		Type:   result["type"].(string),
		Health: "ok",
	}, nil
}

// CreateNotificationPolicy creates a notification policy in Grafana
func (a *GrafanaAlertingBackend) CreateNotificationPolicy(ctx context.Context, policy *monitoringv1alpha1.NotificationPolicy) (string, error) {
	grafanaPolicy, err := ConvertNotificationPolicyCRDToGrafana(policy)
	if err != nil {
		return "", err
	}

	resp, err := a.backend.doRequest(ctx, "PUT", "/api/v1/provisioning/policies", grafanaPolicy)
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
func (a *GrafanaAlertingBackend) UpdateNotificationPolicy(ctx context.Context, policy *monitoringv1alpha1.NotificationPolicy) error {
	_, err := a.CreateNotificationPolicy(ctx, policy) // Grafana uses PUT for create/update
	return err
}

// DeleteNotificationPolicy deletes a notification policy from Grafana
func (a *GrafanaAlertingBackend) DeleteNotificationPolicy(ctx context.Context, uid string) error {
	// Grafana uses a tree structure for policies, so we reset to default
	resp, err := a.backend.doRequest(ctx, "DELETE", "/api/v1/provisioning/policies", nil)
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
func (a *GrafanaAlertingBackend) GetNotificationPolicy(ctx context.Context, uid string) (*backends.NotificationPolicyStatus, error) {
	resp, err := a.backend.doRequest(ctx, "GET", "/api/v1/provisioning/policies", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get notification policy: status %d, body: %s", resp.StatusCode, string(body))
	}

	return &backends.NotificationPolicyStatus{
		UID:    uid,
		Name:   uid,
		Active: true,
	}, nil
}

// GetAlertStatus gets the status of an alert
func (a *GrafanaAlertingBackend) GetAlertStatus(ctx context.Context, ruleUID string) (*backends.AlertStatus, error) {
	resp, err := a.backend.doRequest(ctx, "GET", fmt.Sprintf("/api/alertmanager/grafana/api/v2/alerts?filter=alertname=%s", ruleUID), nil)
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
		return &backends.AlertStatus{
			RuleUID: ruleUID,
			State:   "ok",
		}, nil
	}

	result := results[0]
	return &backends.AlertStatus{
		RuleUID:     ruleUID,
		State:       result["status"].(map[string]interface{})["state"].(string),
		Annotations: convertToStringMap(result["annotations"]),
		Labels:      convertToStringMap(result["labels"]),
	}, nil
}

// ListActiveAlerts lists all active alerts
func (a *GrafanaAlertingBackend) ListActiveAlerts(ctx context.Context) ([]backends.Alert, error) {
	resp, err := a.backend.doRequest(ctx, "GET", "/api/alertmanager/grafana/api/v2/alerts", nil)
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

	alerts := make([]backends.Alert, 0, len(results))
	for _, r := range results {
		if state, ok := r["status"].(map[string]interface{}); ok && state["state"].(string) == "active" {
			alerts = append(alerts, backends.Alert{
				State:       "active",
				Annotations: convertToStringMap(r["annotations"]),
				Labels:      convertToStringMap(r["labels"]),
			})
		}
	}

	return alerts, nil
}

// SilenceAlert creates a silence for an alert
func (a *GrafanaAlertingBackend) SilenceAlert(ctx context.Context, silence *backends.Silence) (string, error) {
	payload := map[string]interface{}{
		"matchers":  convertMatchersToGrafana(silence.Matchers),
		"startsAt":  silence.StartsAt,
		"endsAt":    silence.EndsAt,
		"createdBy": silence.CreatedBy,
		"comment":   silence.Comment,
	}

	resp, err := a.backend.doRequest(ctx, "POST", "/api/alertmanager/grafana/api/v2/silences", payload)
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

// GrafanaDashboardBackend implements DashboardBackend for Grafana
type GrafanaDashboardBackend struct {
	backend *GrafanaBackend
}

// CreateDashboard creates a dashboard in Grafana
func (d *GrafanaDashboardBackend) CreateDashboard(ctx context.Context, dashboard *backends.Dashboard) (string, error) {
	payload := map[string]interface{}{
		"dashboard": dashboard.Data,
		"folderUid": dashboard.FolderUID,
		"overwrite": false,
	}

	resp, err := d.backend.doRequest(ctx, "POST", "/api/dashboards/db", payload)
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
func (d *GrafanaDashboardBackend) UpdateDashboard(ctx context.Context, dashboard *backends.Dashboard) error {
	payload := map[string]interface{}{
		"dashboard": dashboard.Data,
		"folderUid": dashboard.FolderUID,
		"overwrite": true,
	}

	resp, err := d.backend.doRequest(ctx, "POST", "/api/dashboards/db", payload)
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
func (d *GrafanaDashboardBackend) DeleteDashboard(ctx context.Context, uid string) error {
	resp, err := d.backend.doRequest(ctx, "DELETE", fmt.Sprintf("/api/dashboards/uid/%s", uid), nil)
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
func (d *GrafanaDashboardBackend) GetDashboard(ctx context.Context, uid string) (*backends.Dashboard, error) {
	resp, err := d.backend.doRequest(ctx, "GET", fmt.Sprintf("/api/dashboards/uid/%s", uid), nil)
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
	return &backends.Dashboard{
		UID:         dashData["uid"].(string),
		Title:       dashData["title"].(string),
		Description: getStringOrEmpty(dashData, "description"),
		FolderUID:   getStringOrEmpty(result, "meta.folderUid"),
		Data:        dashData,
	}, nil
}

// ListDashboards lists all dashboards in Grafana
func (d *GrafanaDashboardBackend) ListDashboards(ctx context.Context) ([]backends.DashboardSummary, error) {
	resp, err := d.backend.doRequest(ctx, "GET", "/api/search?type=dash-db", nil)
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

	summaries := make([]backends.DashboardSummary, len(results))
	for i, r := range results {
		summaries[i] = backends.DashboardSummary{
			UID:       r["uid"].(string),
			Title:     r["title"].(string),
			FolderUID: getStringOrEmpty(r, "folderUid"),
			URL:       r["url"].(string),
		}
	}

	return summaries, nil
}

// CreateDatasource creates a datasource in Grafana
func (d *GrafanaDashboardBackend) CreateDatasource(ctx context.Context, ds *backends.Datasource) (string, error) {
	resp, err := d.backend.doRequest(ctx, "POST", "/api/datasources", ds)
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
func (d *GrafanaDashboardBackend) UpdateDatasource(ctx context.Context, ds *backends.Datasource) error {
	resp, err := d.backend.doRequest(ctx, "PUT", fmt.Sprintf("/api/datasources/uid/%s", ds.UID), ds)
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
func (d *GrafanaDashboardBackend) DeleteDatasource(ctx context.Context, uid string) error {
	resp, err := d.backend.doRequest(ctx, "DELETE", fmt.Sprintf("/api/datasources/uid/%s", uid), nil)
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
func (d *GrafanaDashboardBackend) GetDatasource(ctx context.Context, uid string) (*backends.Datasource, error) {
	resp, err := d.backend.doRequest(ctx, "GET", fmt.Sprintf("/api/datasources/uid/%s", uid), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get datasource: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result backends.Datasource
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateFolder creates a folder in Grafana
func (d *GrafanaDashboardBackend) CreateFolder(ctx context.Context, folder *backends.Folder) (string, error) {
	resp, err := d.backend.doRequest(ctx, "POST", "/api/folders", folder)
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
func (d *GrafanaDashboardBackend) GetFolder(ctx context.Context, uid string) (*backends.Folder, error) {
	resp, err := d.backend.doRequest(ctx, "GET", fmt.Sprintf("/api/folders/%s", uid), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get folder: status %d, body: %s", resp.StatusCode, string(body))
	}

	var result backends.Folder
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

func convertMatchersToGrafana(matchers []backends.Matcher) []map[string]interface{} {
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
