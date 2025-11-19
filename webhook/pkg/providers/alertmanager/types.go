package alertmanager

// AlertmanagerConfig represents the Alertmanager configuration
type AlertmanagerConfig struct {
	Global    *GlobalConfig `json:"global,omitempty"`
	Route     *Route        `json:"route,omitempty"`
	Receivers []Receiver    `json:"receivers,omitempty"`
	Templates []string      `json:"templates,omitempty"`
}

// GlobalConfig contains global Alertmanager configuration
type GlobalConfig struct {
	ResolveTimeout string `json:"resolve_timeout,omitempty"`
	HTTPConfig     *HTTPConfig `json:"http_config,omitempty"`
}

// Route defines a node in the routing tree
type Route struct {
	Receiver       string    `json:"receiver,omitempty"`
	GroupBy        []string  `json:"group_by,omitempty"`
	GroupWait      string    `json:"group_wait,omitempty"`
	GroupInterval  string    `json:"group_interval,omitempty"`
	RepeatInterval string    `json:"repeat_interval,omitempty"`
	Matchers       []Matcher `json:"matchers,omitempty"`
	Continue       bool      `json:"continue,omitempty"`
	Routes         []Route   `json:"routes,omitempty"`
}

// Matcher represents a label matcher
type Matcher struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Regex bool   `json:"regex,omitempty"`
}

// Receiver represents a notification receiver
type Receiver struct {
	Name             string             `json:"name"`
	EmailConfigs     []EmailConfig      `json:"email_configs,omitempty"`
	PagerdutyConfigs []PagerdutyConfig  `json:"pagerduty_configs,omitempty"`
	SlackConfigs     []SlackConfig      `json:"slack_configs,omitempty"`
	WebhookConfigs   []WebhookConfig    `json:"webhook_configs,omitempty"`
	OpsgenieConfigs  []OpsgenieConfig   `json:"opsgenie_configs,omitempty"`
}

// EmailConfig configures email notifications
type EmailConfig struct {
	To         []string `json:"to,omitempty"`
	From       string   `json:"from,omitempty"`
	Smarthost  string   `json:"smarthost,omitempty"`
	Hello      string   `json:"hello,omitempty"`
	AuthUser   string   `json:"auth_username,omitempty"`
	AuthPass   string   `json:"auth_password,omitempty"`
	Subject    string   `json:"subject,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	HTML       string   `json:"html,omitempty"`
	Text       string   `json:"text,omitempty"`
	RequireTLS bool     `json:"require_tls,omitempty"`
}

// PagerdutyConfig configures PagerDuty notifications
type PagerdutyConfig struct {
	RoutingKey  string            `json:"routing_key,omitempty"`
	ServiceKey  string            `json:"service_key,omitempty"`
	URL         string            `json:"url,omitempty"`
	Client      string            `json:"client,omitempty"`
	ClientURL   string            `json:"client_url,omitempty"`
	Description string            `json:"description,omitempty"`
	Severity    string            `json:"severity,omitempty"`
	Class       string            `json:"class,omitempty"`
	Component   string            `json:"component,omitempty"`
	Group       string            `json:"group,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
	HTTPConfig  *HTTPConfig       `json:"http_config,omitempty"`
}

// SlackConfig configures Slack notifications
type SlackConfig struct {
	APIURL     string            `json:"api_url,omitempty"`
	Channel    string            `json:"channel,omitempty"`
	Username   string            `json:"username,omitempty"`
	Color      string            `json:"color,omitempty"`
	Title      string            `json:"title,omitempty"`
	TitleLink  string            `json:"title_link,omitempty"`
	Pretext    string            `json:"pretext,omitempty"`
	Text       string            `json:"text,omitempty"`
	Fields     []SlackField      `json:"fields,omitempty"`
	ShortFields bool             `json:"short_fields,omitempty"`
	Footer     string            `json:"footer,omitempty"`
	Fallback   string            `json:"fallback,omitempty"`
	CallbackID string            `json:"callback_id,omitempty"`
	IconEmoji  string            `json:"icon_emoji,omitempty"`
	IconURL    string            `json:"icon_url,omitempty"`
	ImageURL   string            `json:"image_url,omitempty"`
	ThumbURL   string            `json:"thumb_url,omitempty"`
	LinkNames  bool              `json:"link_names,omitempty"`
	MrkdwnIn   []string          `json:"mrkdwn_in,omitempty"`
	Actions    []SlackAction     `json:"actions,omitempty"`
	HTTPConfig *HTTPConfig       `json:"http_config,omitempty"`
}

// SlackField represents a field in a Slack message
type SlackField struct {
	Title string `json:"title,omitempty"`
	Value string `json:"value,omitempty"`
	Short bool   `json:"short,omitempty"`
}

// SlackAction represents an action in a Slack message
type SlackAction struct {
	Type  string `json:"type,omitempty"`
	Text  string `json:"text,omitempty"`
	URL   string `json:"url,omitempty"`
	Style string `json:"style,omitempty"`
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

// WebhookConfig configures webhook notifications
type WebhookConfig struct {
	URL        string      `json:"url,omitempty"`
	HTTPConfig *HTTPConfig `json:"http_config,omitempty"`
	MaxAlerts  int         `json:"max_alerts,omitempty"`
}

// OpsgenieConfig configures Opsgenie notifications
type OpsgenieConfig struct {
	APIURL      string            `json:"api_url,omitempty"`
	APIKey      string            `json:"api_key,omitempty"`
	Message     string            `json:"message,omitempty"`
	Description string            `json:"description,omitempty"`
	Source      string            `json:"source,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	Note        string            `json:"note,omitempty"`
	Priority    string            `json:"priority,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
	Responders  []OpsgenieResponder `json:"responders,omitempty"`
	HTTPConfig  *HTTPConfig       `json:"http_config,omitempty"`
}

// OpsgenieResponder represents an Opsgenie responder
type OpsgenieResponder struct {
	Type     string `json:"type,omitempty"`
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	Username string `json:"username,omitempty"`
}

// HTTPConfig contains HTTP client configuration
type HTTPConfig struct {
	BasicAuth       *BasicAuth `json:"basic_auth,omitempty"`
	BearerToken     string     `json:"bearer_token,omitempty"`
	BearerTokenFile string     `json:"bearer_token_file,omitempty"`
	ProxyURL        string     `json:"proxy_url,omitempty"`
	TLSConfig       *TLSConfig `json:"tls_config,omitempty"`
}

// BasicAuth contains basic authentication credentials
type BasicAuth struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

// TLSConfig contains TLS configuration
type TLSConfig struct {
	CAFile             string `json:"ca_file,omitempty"`
	CertFile           string `json:"cert_file,omitempty"`
	KeyFile            string `json:"key_file,omitempty"`
	ServerName         string `json:"server_name,omitempty"`
	InsecureSkipVerify bool   `json:"insecure_skip_verify,omitempty"`
}

// Alert represents an Alertmanager alert
type Alert struct {
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	StartsAt     string            `json:"startsAt"`
	EndsAt       string            `json:"endsAt"`
	GeneratorURL string            `json:"generatorURL"`
	Status       AlertStatus       `json:"status"`
	Receivers    []string          `json:"receivers"`
	Fingerprint  string            `json:"fingerprint"`
}

// AlertStatus represents the status of an alert
type AlertStatus struct {
	State       AlertState `json:"state"`
	SilencedBy  []string   `json:"silencedBy"`
	InhibitedBy []string   `json:"inhibitedBy"`
}

// AlertState represents the state of an alert
type AlertState string

const (
	AlertStateUnprocessed AlertState = "unprocessed"
	AlertStateActive      AlertState = "active"
	AlertStateSuppressed  AlertState = "suppressed"
)

// Silence represents an Alertmanager silence
type Silence struct {
	ID        string    `json:"id,omitempty"`
	Matchers  []Matcher `json:"matchers"`
	StartsAt  string    `json:"startsAt"`
	EndsAt    string    `json:"endsAt"`
	CreatedBy string    `json:"createdBy"`
	Comment   string    `json:"comment"`
	Status    SilenceStatus `json:"status,omitempty"`
}

// SilenceStatus represents the status of a silence
type SilenceStatus struct {
	State AlertState `json:"state"`
}
