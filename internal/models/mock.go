package models

// RequestMatcher defines the criteria for matching incoming HTTP requests
type RequestMatcher struct {
	Method  string            `yaml:"method"`
	Path    string            `yaml:"path"`
	Query   map[string]string `yaml:"query,omitempty"`
	Headers map[string]string `yaml:"headers,omitempty"`
	Body    map[string]any    `yaml:"body,omitempty"`
}

// ResponseMock defines the response to be returned when a request matches
type ResponseMock struct {
	Status      int               `yaml:"status"`
	Headers     map[string]string `yaml:"headers"`
	Body        any               `yaml:"body"`
	ResponseTime int               `yaml:"response_time,omitempty"` // Response time in milliseconds
}

// ProxyConfig defines proxy configuration for forwarding requests
type ProxyConfig struct {
	TargetURL string            `yaml:"target_url"`
	Headers   map[string]string `yaml:"headers,omitempty"`
	Timeout   int               `yaml:"timeout,omitempty"` // Timeout in seconds
}

// ProxyRule defines a proxy rule for specific paths
type ProxyRule struct {
	Path      string       `yaml:"path"`      // Path pattern to match (e.g., "/api/*", "/external/*")
	TargetURL string       `yaml:"target_url"`
	Headers   map[string]string `yaml:"headers,omitempty"`
	Timeout   int          `yaml:"timeout,omitempty"`
}

// ProxyRules represents a collection of proxy rules
type ProxyRules []ProxyRule

// Mock represents a complete mock configuration with request matching and response
type Mock struct {
	Request  RequestMatcher `yaml:"request"`
	Response ResponseMock   `yaml:"response"`
}

// MockFile represents the structure of a YAML mock configuration file
type MockFile map[string][]Mock
