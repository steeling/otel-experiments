package grafana

import (
	"fmt"
	"strings"

	monitoringv1alpha1 "github.com/your-org/azure-otel/api/v1alpha1"
)

// AlertRule represents a Grafana alert rule
type AlertRule struct {
	UID             string            `json:"uid,omitempty"`
	Title           string            `json:"title"`
	Condition       string            `json:"condition"`
	Data            []QueryModel      `json:"data"`
	NoDataState     string            `json:"noDataState"`
	ExecErrState    string            `json:"execErrState"`
	For             string            `json:"for"`
	Annotations     map[string]string `json:"annotations"`
	Labels          map[string]string `json:"labels"`
	FolderUID       string            `json:"folderUID,omitempty"`
	RuleGroup       string            `json:"ruleGroup,omitempty"`
	IntervalSeconds int64             `json:"intervalSeconds,omitempty"`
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
	Receiver          string               `json:"receiver"`
	GroupBy           []string             `json:"group_by"`
	ObjectMatchers    [][]string           `json:"object_matchers,omitempty"`
	Continue          bool                 `json:"continue"`
	GroupWait         string               `json:"group_wait,omitempty"`
	GroupInterval     string               `json:"group_interval,omitempty"`
	RepeatInterval    string               `json:"repeat_interval,omitempty"`
	MuteTimeIntervals []string             `json:"mute_time_intervals,omitempty"`
	Routes            []NotificationPolicy `json:"routes,omitempty"`
}

// ConvertAlertRuleCRDToGrafana converts our AlertRule CRD to Grafana format
func ConvertAlertRuleCRDToGrafana(crd *monitoringv1alpha1.AlertRule) (*AlertRule, error) {
	grafanaRule := &AlertRule{
		UID:         crd.Status.GrafanaUID, // Empty for new rules
		Title:       crd.Spec.Alert.Name,
		Condition:   "A", // Default to first query
		Annotations: crd.Spec.Alert.Annotations,
		Labels:      crd.Spec.Alert.Labels,
	}

	// Set folder
	if crd.Spec.Alert.Folder != "" {
		grafanaRule.FolderUID = crd.Spec.Alert.Folder
	}

	// Convert "for" duration
	if crd.Spec.For != "" {
		grafanaRule.For = crd.Spec.For
	}

	// Set evaluation interval
	if crd.Spec.EvaluationInterval != "" {
		grafanaRule.IntervalSeconds = parseDurationToSeconds(crd.Spec.EvaluationInterval)
	} else {
		grafanaRule.IntervalSeconds = 60 // Default 1 minute
	}

	// Set no data and error states
	grafanaRule.NoDataState = "NoData"
	grafanaRule.ExecErrState = "Error"

	// Convert queries
	if crd.Spec.Alert.Query != "" {
		// Single query case
		query := QueryModel{
			RefID:     "A",
			QueryType: "",
			RelativeTimeRange: RelativeTimeRange{
				From: 600, // Last 10 minutes
				To:   0,
			},
			DatasourceUID: crd.Spec.Alert.Datasource.Name,
			Model: map[string]interface{}{
				"rawSql":     crd.Spec.Alert.Query,
				"format":     "table",
				"datasource": crd.Spec.Alert.Datasource.Name,
			},
		}
		grafanaRule.Data = []QueryModel{query}
	} else if len(crd.Spec.Alert.Queries) > 0 {
		// Multiple queries case
		queries := make([]QueryModel, len(crd.Spec.Alert.Queries))
		for i, q := range crd.Spec.Alert.Queries {
			queries[i] = QueryModel{
				RefID:     q.Name,
				QueryType: "",
				RelativeTimeRange: RelativeTimeRange{
					From: 600,
					To:   0,
				},
				DatasourceUID: q.Datasource.Name,
				Model: map[string]interface{}{
					"rawSql":     q.Query,
					"format":     "table",
					"datasource": q.Datasource.Name,
				},
			}
		}
		grafanaRule.Data = queries
	}

	// Add condition/reduce/math expressions based on condition type
	grafanaRule.Data = append(grafanaRule.Data, buildConditionExpression(crd)...)

	return grafanaRule, nil
}

// buildConditionExpression creates Grafana expression queries for conditions
func buildConditionExpression(crd *monitoringv1alpha1.AlertRule) []QueryModel {
	expressions := []QueryModel{}

	switch crd.Spec.Alert.Condition.Type {
	case "threshold":
		// Add reduce expression (last value)
		expressions = append(expressions, QueryModel{
			RefID:     "B",
			QueryType: "reduce",
			DatasourceUID: "__expr__",
			RelativeTimeRange: RelativeTimeRange{From: 0, To: 0},
			Model: map[string]interface{}{
				"expression": "A",
				"reducer":    "last",
				"settings": map[string]interface{}{
					"mode": "strict",
				},
			},
		})

		// Add threshold expression
		expressions = append(expressions, QueryModel{
			RefID:     "C",
			QueryType: "threshold",
			DatasourceUID: "__expr__",
			RelativeTimeRange: RelativeTimeRange{From: 0, To: 0},
			Model: map[string]interface{}{
				"expression": "B",
				"conditions": []map[string]interface{}{
					{
						"evaluator": map[string]interface{}{
							"params": []interface{}{crd.Spec.Alert.Condition.Value},
							"type":   convertOperatorToGrafana(crd.Spec.Alert.Condition.Operator),
						},
						"operator": map[string]interface{}{
							"type": "and",
						},
						"query": map[string]interface{}{
							"params": []string{"C"},
						},
						"type": "query",
					},
				},
			},
		})

	case "expression":
		// Add math expression
		expressions = append(expressions, QueryModel{
			RefID:     "B",
			QueryType: "math",
			DatasourceUID: "__expr__",
			RelativeTimeRange: RelativeTimeRange{From: 0, To: 0},
			Model: map[string]interface{}{
				"expression": crd.Spec.Alert.Condition.Expression,
			},
		})
	}

	return expressions
}

// convertOperatorToGrafana converts our operator to Grafana's format
func convertOperatorToGrafana(op string) string {
	switch op {
	case "gt":
		return "gt"
	case "gte":
		return "gte"
	case "lt":
		return "lt"
	case "lte":
		return "lte"
	case "eq":
		return "eq"
	case "ne":
		return "neq"
	default:
		return "gt"
	}
}

// parseDurationToSeconds converts duration string to seconds
func parseDurationToSeconds(duration string) int64 {
	// Simple parser for common cases
	duration = strings.TrimSpace(duration)
	if strings.HasSuffix(duration, "s") {
		var seconds int64
		fmt.Sscanf(duration, "%d", &seconds)
		return seconds
	} else if strings.HasSuffix(duration, "m") {
		var minutes int64
		fmt.Sscanf(duration, "%d", &minutes)
		return minutes * 60
	} else if strings.HasSuffix(duration, "h") {
		var hours int64
		fmt.Sscanf(duration, "%d", &hours)
		return hours * 3600
	}
	return 60 // Default 1 minute
}

// ConvertContactPointCRDToGrafana converts our ContactPoint CRD to Grafana format
func ConvertContactPointCRDToGrafana(crd *monitoringv1alpha1.ContactPoint, secrets map[string]string) (*ContactPoint, error) {
	cp := &ContactPoint{
		UID:      crd.Status.GrafanaUID,
		Name:     crd.Name,
		Type:     crd.Spec.Type,
		Settings: make(map[string]interface{}),
	}

	// Handle nil secrets map
	if secrets == nil {
		secrets = make(map[string]string)
	}

	// Convert based on type
	switch crd.Spec.Type {
	case "slack":
		if crd.Spec.Slack != nil {
			if url, ok := secrets["slack_webhook_url"]; ok {
				cp.Settings["url"] = url
			}
			cp.Settings["recipient"] = crd.Spec.Slack.Channel
			cp.Settings["username"] = crd.Spec.Slack.Username
			if crd.Spec.Slack.Title != "" {
				cp.Settings["title"] = crd.Spec.Slack.Title
			}
			if crd.Spec.Slack.Text != "" {
				cp.Settings["text"] = crd.Spec.Slack.Text
			}
		}

	case "pagerduty":
		if crd.Spec.PagerDuty != nil {
			if key, ok := secrets["pagerduty_integration_key"]; ok {
				cp.Settings["integrationKey"] = key
			}
			cp.Settings["severity"] = crd.Spec.PagerDuty.Severity
			cp.Settings["class"] = crd.Spec.PagerDuty.Class
			cp.Settings["component"] = crd.Spec.PagerDuty.Component
		}

	case "email":
		if crd.Spec.Email != nil {
			cp.Settings["addresses"] = strings.Join(crd.Spec.Email.To, ",")
			cp.Settings["singleEmail"] = true
			if crd.Spec.Email.Subject != "" {
				cp.Settings["subject"] = crd.Spec.Email.Subject
			}
		}

	case "webhook":
		if crd.Spec.Webhook != nil {
			cp.Settings["url"] = crd.Spec.Webhook.URL
			cp.Settings["httpMethod"] = crd.Spec.Webhook.HTTPMethod
			if crd.Spec.Webhook.BodyTemplate != "" {
				cp.Settings["message"] = crd.Spec.Webhook.BodyTemplate
			}
			if len(crd.Spec.Webhook.Headers) > 0 {
				cp.Settings["httpHeaders"] = crd.Spec.Webhook.Headers
			}
		}

	case "teams":
		if crd.Spec.Teams != nil {
			if url, ok := secrets["teams_webhook_url"]; ok {
				cp.Settings["url"] = url
			}
			if crd.Spec.Teams.Title != "" {
				cp.Settings["title"] = crd.Spec.Teams.Title
			}
		}
	}

	return cp, nil
}

// ConvertNotificationPolicyCRDToGrafana converts our NotificationPolicy CRD to Grafana format
func ConvertNotificationPolicyCRDToGrafana(crd *monitoringv1alpha1.NotificationPolicy) (*NotificationPolicy, error) {
	policy := &NotificationPolicy{
		Receiver:       "", // Will be set from receivers
		GroupBy:        crd.Spec.GroupBy,
		GroupWait:      crd.Spec.GroupWait,
		GroupInterval:  crd.Spec.GroupInterval,
		RepeatInterval: crd.Spec.RepeatInterval,
	}

	// Convert matchers
	if len(crd.Spec.Matchers) > 0 {
		matchers := make([][]string, len(crd.Spec.Matchers))
		for i, m := range crd.Spec.Matchers {
			matchers[i] = []string{m.Label, m.Operator, m.Value}
		}
		policy.ObjectMatchers = matchers
	}

	// Set receiver from first contact point
	if len(crd.Spec.Receivers) > 0 {
		policy.Receiver = crd.Spec.Receivers[0].ContactPointRef.Name
	}

	// Convert nested policies
	if len(crd.Spec.NestedPolicies) > 0 {
		routes := make([]NotificationPolicy, len(crd.Spec.NestedPolicies))
		for i, nested := range crd.Spec.NestedPolicies {
			nestedPolicy, err := ConvertNotificationPolicyCRDToGrafana(&nested)
			if err != nil {
				return nil, err
			}
			routes[i] = *nestedPolicy
		}
		policy.Routes = routes
	}

	return policy, nil
}
