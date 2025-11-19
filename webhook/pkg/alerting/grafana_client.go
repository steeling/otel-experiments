package alerting

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// GrafanaClient handles interactions with Grafana's Unified Alerting API
type GrafanaClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewGrafanaClient creates a new Grafana API client
func NewGrafanaClient(baseURL, apiKey string) *GrafanaClient {
	return &GrafanaClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// AlertRule represents a Grafana alert rule
type AlertRule struct {
	UID              string                 `json:"uid,omitempty"`
	Title            string                 `json:"title"`
	Condition        string                 `json:"condition"`
	Data             []QueryModel           `json:"data"`
	NoDataState      string                 `json:"noDataState"`
	ExecErrState     string                 `json:"execErrState"`
	For              string                 `json:"for"`
	Annotations      map[string]string      `json:"annotations"`
	Labels           map[string]string      `json:"labels"`
	FolderUID        string                 `json:"folderUID,omitempty"`
	RuleGroup        string                 `json:"ruleGroup,omitempty"`
	IntervalSeconds  int64                  `json:"intervalSeconds,omitempty"`
}

// QueryModel represents a query in an alert rule
type QueryModel struct {
	RefID             string                 `json:"refID"`
	QueryType         string                 `json:"queryType,omitempty"`
	RelativeTimeRange RelativeTimeRange      `json:"relativeTimeRange"`
	DatasourceUID     string                 `json:"datasourceUid"`
	Model             map[string]interface{} `json:"model"`
}

// RelativeTimeRange defines the time range for a query
type RelativeTimeRange struct {
	From int64 `json:"from"`
	To   int64 `json:"to"`
}

// ContactPoint represents a Grafana contact point
type ContactPoint struct {
	UID                   string                 `json:"uid,omitempty"`
	Name                  string                 `json:"name"`
	Type                  string                 `json:"type"`
	Settings              map[string]interface{} `json:"settings"`
	DisableResolveMessage bool                   `json:"disableResolveMessage"`
}

// NotificationPolicy represents a Grafana notification policy
type NotificationPolicy struct {
	Receiver          string              `json:"receiver"`
	GroupBy           []string            `json:"group_by"`
	ObjectMatchers    [][]string          `json:"object_matchers,omitempty"`
	Continue          bool                `json:"continue"`
	GroupWait         string              `json:"group_wait,omitempty"`
	GroupInterval     string              `json:"group_interval,omitempty"`
	RepeatInterval    string              `json:"repeat_interval,omitempty"`
	MuteTimeIntervals []string            `json:"mute_time_intervals,omitempty"`
	Routes            []NotificationPolicy `json:"routes,omitempty"`
}

// CreateOrUpdateAlertRule creates or updates an alert rule
func (c *GrafanaClient) CreateOrUpdateAlertRule(ctx context.Context, rule *AlertRule) (string, error) {
	// If UID exists, update; otherwise create
	if rule.UID != "" {
		return rule.UID, c.updateAlertRule(ctx, rule)
	}
	return c.createAlertRule(ctx, rule)
}

// createAlertRule creates a new alert rule
func (c *GrafanaClient) createAlertRule(ctx context.Context, rule *AlertRule) (string, error) {
	endpoint := fmt.Sprintf("%s/api/v1/provisioning/alert-rules", c.baseURL)

	body, err := json.Marshal(rule)
	if err != nil {
		return "", fmt.Errorf("failed to marshal alert rule: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result AlertRule
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.UID, nil
}

// updateAlertRule updates an existing alert rule
func (c *GrafanaClient) updateAlertRule(ctx context.Context, rule *AlertRule) error {
	endpoint := fmt.Sprintf("%s/api/v1/provisioning/alert-rules/%s", c.baseURL, rule.UID)

	body, err := json.Marshal(rule)
	if err != nil {
		return fmt.Errorf("failed to marshal alert rule: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "PUT", endpoint, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// DeleteAlertRule deletes an alert rule
func (c *GrafanaClient) DeleteAlertRule(ctx context.Context, uid string) error {
	endpoint := fmt.Sprintf("%s/api/v1/provisioning/alert-rules/%s", c.baseURL, uid)

	req, err := http.NewRequestWithContext(ctx, "DELETE", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// CreateOrUpdateContactPoint creates or updates a contact point
func (c *GrafanaClient) CreateOrUpdateContactPoint(ctx context.Context, cp *ContactPoint) (string, error) {
	endpoint := fmt.Sprintf("%s/api/v1/provisioning/contact-points", c.baseURL)

	body, err := json.Marshal(cp)
	if err != nil {
		return "", fmt.Errorf("failed to marshal contact point: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result ContactPoint
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.UID, nil
}

// DeleteContactPoint deletes a contact point
func (c *GrafanaClient) DeleteContactPoint(ctx context.Context, uid string) error {
	endpoint := fmt.Sprintf("%s/api/v1/provisioning/contact-points/%s", c.baseURL, uid)

	req, err := http.NewRequestWithContext(ctx, "DELETE", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// UpdateNotificationPolicy updates the notification policy tree
func (c *GrafanaClient) UpdateNotificationPolicy(ctx context.Context, policy *NotificationPolicy) error {
	endpoint := fmt.Sprintf("%s/api/v1/provisioning/policies", c.baseURL)

	body, err := json.Marshal(policy)
	if err != nil {
		return fmt.Errorf("failed to marshal notification policy: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "PUT", endpoint, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// GetNotificationPolicyTree retrieves the current notification policy tree
func (c *GrafanaClient) GetNotificationPolicyTree(ctx context.Context) (*NotificationPolicy, error) {
	endpoint := fmt.Sprintf("%s/api/v1/provisioning/policies", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var policy NotificationPolicy
	if err := json.NewDecoder(resp.Body).Decode(&policy); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &policy, nil
}
