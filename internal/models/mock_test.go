package models

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRequestMatcher_UnmarshalYAML(t *testing.T) {
	tests := []struct {
		name     string
		yamlData string
		expected RequestMatcher
	}{
		{
			name: "basic request matcher",
			yamlData: `
method: GET
path: /api/users
query:
  page: "1"
  limit: "10"
headers:
  Authorization: "Bearer token123"
  Content-Type: "application/json"
body:
  name: "John Doe"
  email: "john@example.com"
`,
			expected: RequestMatcher{
				Method: "GET",
				Path:   "/api/users",
				Query: map[string]string{
					"page":  "1",
					"limit": "10",
				},
				Headers: map[string]string{
					"Authorization": "Bearer token123",
					"Content-Type":  "application/json",
				},
				Body: map[string]any{
					"name":  "John Doe",
					"email": "john@example.com",
				},
			},
		},
		{
			name: "minimal request matcher",
			yamlData: `
method: POST
path: /api/users
`,
			expected: RequestMatcher{
				Method: "POST",
				Path:   "/api/users",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result RequestMatcher
			err := yaml.Unmarshal([]byte(tt.yamlData), &result)

			if err != nil {
				t.Errorf("Failed to unmarshal YAML: %v", err)
			}

			if result.Method != tt.expected.Method {
				t.Errorf("Expected method %s, got %s", tt.expected.Method, result.Method)
			}

			if result.Path != tt.expected.Path {
				t.Errorf("Expected path %s, got %s", tt.expected.Path, result.Path)
			}

			// Check query parameters
			for key, expectedValue := range tt.expected.Query {
				if result.Query[key] != expectedValue {
					t.Errorf("Expected query param %s=%s, got %s", key, expectedValue, result.Query[key])
				}
			}

			// Check headers
			for key, expectedValue := range tt.expected.Headers {
				if result.Headers[key] != expectedValue {
					t.Errorf("Expected header %s=%s, got %s", key, expectedValue, result.Headers[key])
				}
			}

			// Check body
			if tt.expected.Body != nil {
				if result.Body == nil {
					t.Error("Expected body to be present, got nil")
				}
			}
		})
	}
}

func TestResponseMock_UnmarshalYAML(t *testing.T) {
	tests := []struct {
		name     string
		yamlData string
		expected ResponseMock
	}{
		{
			name: "complete response mock",
			yamlData: `
status: 200
headers:
  Content-Type: "application/json"
  Cache-Control: "no-cache"
  X-Request-ID: "req-123"
body:
  message: "success"
  data:
    - "user1"
    - "user2"
    - "user3"
  pagination:
    page: 1
    limit: 10
    total: 100
response_time: 150
`,
			expected: ResponseMock{
				Status: 200,
				Headers: map[string]string{
					"Content-Type":  "application/json",
					"Cache-Control": "no-cache",
					"X-Request-ID":  "req-123",
				},
				Body: map[string]any{
					"message": "success",
					"data":    []any{"user1", "user2", "user3"},
					"pagination": map[string]any{
						"page":  1,
						"limit": 10,
						"total": 100,
					},
				},
				ResponseTime: 150,
			},
		},
		{
			name: "minimal response mock",
			yamlData: `
status: 404
body:
  error: "Not found"
`,
			expected: ResponseMock{
				Status: 404,
				Body: map[string]any{
					"error": "Not found",
				},
			},
		},
		{
			name: "response with string body",
			yamlData: `
status: 200
body: "Hello, World!"
`,
			expected: ResponseMock{
				Status: 200,
				Body:   "Hello, World!",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result ResponseMock
			err := yaml.Unmarshal([]byte(tt.yamlData), &result)

			if err != nil {
				t.Errorf("Failed to unmarshal YAML: %v", err)
			}

			if result.Status != tt.expected.Status {
				t.Errorf("Expected status %d, got %d", tt.expected.Status, result.Status)
			}

			if result.ResponseTime != tt.expected.ResponseTime {
				t.Errorf("Expected response time %d, got %d", tt.expected.ResponseTime, result.ResponseTime)
			}

			// Check headers
			for key, expectedValue := range tt.expected.Headers {
				if result.Headers[key] != expectedValue {
					t.Errorf("Expected header %s=%s, got %s", key, expectedValue, result.Headers[key])
				}
			}

			// Check body (simple comparison)
			if tt.expected.Body != nil {
				if result.Body == nil {
					t.Error("Expected body to be present, got nil")
				}
			}
		})
	}
}

func TestMock_UnmarshalYAML(t *testing.T) {
	yamlData := `
request:
  method: POST
  path: /api/users
  headers:
    Content-Type: "application/json"
  body:
    name: "John Doe"
    email: "john@example.com"
response:
  status: 201
  headers:
    Content-Type: "application/json"
  body:
    message: "User created successfully"
    id: 123
  response_time: 100
`

	var result Mock
	err := yaml.Unmarshal([]byte(yamlData), &result)

	if err != nil {
		t.Errorf("Failed to unmarshal YAML: %v", err)
	}

	// Check request
	if result.Request.Method != "POST" {
		t.Errorf("Expected method POST, got %s", result.Request.Method)
	}

	if result.Request.Path != "/api/users" {
		t.Errorf("Expected path /api/users, got %s", result.Request.Path)
	}

	if result.Request.Headers["Content-Type"] != "application/json" {
		t.Errorf("Expected Content-Type header, got %s", result.Request.Headers["Content-Type"])
	}

	// Check response
	if result.Response.Status != 201 {
		t.Errorf("Expected status 201, got %d", result.Response.Status)
	}

	if result.Response.ResponseTime != 100 {
		t.Errorf("Expected response time 100, got %d", result.Response.ResponseTime)
	}

	if result.Response.Headers["Content-Type"] != "application/json" {
		t.Errorf("Expected Content-Type header in response, got %s", result.Response.Headers["Content-Type"])
	}
}

func TestProxyConfig_UnmarshalYAML(t *testing.T) {
	yamlData := `
target_url: "https://api.example.com/v1"
headers:
  X-API-Key: "secret-key"
  Authorization: "Bearer token123"
timeout: 30
`

	var result ProxyConfig
	err := yaml.Unmarshal([]byte(yamlData), &result)

	if err != nil {
		t.Errorf("Failed to unmarshal YAML: %v", err)
	}

	if result.TargetURL != "https://api.example.com/v1" {
		t.Errorf("Expected target URL https://api.example.com/v1, got %s", result.TargetURL)
	}

	if result.Timeout != 30 {
		t.Errorf("Expected timeout 30, got %d", result.Timeout)
	}

	if result.Headers["X-API-Key"] != "secret-key" {
		t.Errorf("Expected X-API-Key header, got %s", result.Headers["X-API-Key"])
	}

	if result.Headers["Authorization"] != "Bearer token123" {
		t.Errorf("Expected Authorization header, got %s", result.Headers["Authorization"])
	}
}

func TestProxyRule_UnmarshalYAML(t *testing.T) {
	yamlData := `
path: "/api/external/*"
target_url: "https://external-api.example.com"
headers:
  X-API-Key: "external-key"
  X-Source: "mockman"
timeout: 60
`

	var result ProxyRule
	err := yaml.Unmarshal([]byte(yamlData), &result)

	if err != nil {
		t.Errorf("Failed to unmarshal YAML: %v", err)
	}

	if result.Path != "/api/external/*" {
		t.Errorf("Expected path /api/external/*, got %s", result.Path)
	}

	if result.TargetURL != "https://external-api.example.com" {
		t.Errorf("Expected target URL https://external-api.example.com, got %s", result.TargetURL)
	}

	if result.Timeout != 60 {
		t.Errorf("Expected timeout 60, got %d", result.Timeout)
	}

	if result.Headers["X-API-Key"] != "external-key" {
		t.Errorf("Expected X-API-Key header, got %s", result.Headers["X-API-Key"])
	}

	if result.Headers["X-Source"] != "mockman" {
		t.Errorf("Expected X-Source header, got %s", result.Headers["X-Source"])
	}
}

func TestProxyRules_UnmarshalYAML(t *testing.T) {
	yamlData := `
- path: "/api/users/*"
  target_url: "https://user-api.example.com"
  headers:
    X-API-Key: "user-key"
  timeout: 30

- path: "/api/products/*"
  target_url: "https://product-api.example.com"
  headers:
    X-API-Key: "product-key"
  timeout: 45
`

	var result ProxyRules
	err := yaml.Unmarshal([]byte(yamlData), &result)

	if err != nil {
		t.Errorf("Failed to unmarshal YAML: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 proxy rules, got %d", len(result))
	}

	// Check first rule
	if result[0].Path != "/api/users/*" {
		t.Errorf("Expected first rule path /api/users/*, got %s", result[0].Path)
	}

	if result[0].TargetURL != "https://user-api.example.com" {
		t.Errorf("Expected first rule target URL https://user-api.example.com, got %s", result[0].TargetURL)
	}

	if result[0].Timeout != 30 {
		t.Errorf("Expected first rule timeout 30, got %d", result[0].Timeout)
	}

	// Check second rule
	if result[1].Path != "/api/products/*" {
		t.Errorf("Expected second rule path /api/products/*, got %s", result[1].Path)
	}

	if result[1].TargetURL != "https://product-api.example.com" {
		t.Errorf("Expected second rule target URL https://product-api.example.com, got %s", result[1].TargetURL)
	}

	if result[1].Timeout != 45 {
		t.Errorf("Expected second rule timeout 45, got %d", result[1].Timeout)
	}
}

func TestMockFile_UnmarshalYAML(t *testing.T) {
	yamlData := `
users:
  - request:
      method: GET
      path: /api/users
    response:
      status: 200
      body:
        users:
          - id: 1
            name: "John Doe"
          - id: 2
            name: "Jane Smith"

auth:
  - request:
      method: POST
      path: /api/auth/login
      body:
        username: "test"
        password: "password"
    response:
      status: 200
      body:
        token: "jwt-token-123"
        expires_in: 3600
`

	var result MockFile
	err := yaml.Unmarshal([]byte(yamlData), &result)

	if err != nil {
		t.Errorf("Failed to unmarshal YAML: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 mock groups, got %d", len(result))
	}

	// Check users group
	users, exists := result["users"]
	if !exists {
		t.Error("Expected users group to exist")
	}

	if len(users) != 1 {
		t.Errorf("Expected 1 user mock, got %d", len(users))
	}

	if users[0].Request.Method != "GET" {
		t.Errorf("Expected user mock method GET, got %s", users[0].Request.Method)
	}

	// Check auth group
	auth, exists := result["auth"]
	if !exists {
		t.Error("Expected auth group to exist")
	}

	if len(auth) != 1 {
		t.Errorf("Expected 1 auth mock, got %d", len(auth))
	}

	if auth[0].Request.Method != "POST" {
		t.Errorf("Expected auth mock method POST, got %s", auth[0].Request.Method)
	}

	if auth[0].Response.Status != 200 {
		t.Errorf("Expected auth mock status 200, got %d", auth[0].Response.Status)
	}
}

func TestResponseTime_DefaultValue(t *testing.T) {
	// Test that ResponseTime defaults to 0 when not specified
	yamlData := `
status: 200
body:
  message: "success"
`

	var result ResponseMock
	err := yaml.Unmarshal([]byte(yamlData), &result)

	if err != nil {
		t.Errorf("Failed to unmarshal YAML: %v", err)
	}

	if result.ResponseTime != 0 {
		t.Errorf("Expected default response time 0, got %d", result.ResponseTime)
	}
}

func TestTimeout_DefaultValue(t *testing.T) {
	// Test that Timeout defaults to 0 when not specified
	yamlData := `
path: "/api/*"
target_url: "https://api.example.com"
`

	var result ProxyRule
	err := yaml.Unmarshal([]byte(yamlData), &result)

	if err != nil {
		t.Errorf("Failed to unmarshal YAML: %v", err)
	}

	if result.Timeout != 0 {
		t.Errorf("Expected default timeout 0, got %d", result.Timeout)
	}
} 