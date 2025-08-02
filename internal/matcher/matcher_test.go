package matcher

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"mockman/internal/models"

	"log/slog"

	"github.com/labstack/echo/v4"
)

func TestNewMatcher(t *testing.T) {
	logger := slog.Default()
	mocks := []models.Mock{}

	matcher := NewMatcher(logger, mocks)

	if matcher == nil {
		t.Fatal("Expected matcher to be created, got nil")
	}

	if matcher.logger != logger {
		t.Error("Expected logger to be set correctly")
	}

	if len(matcher.mocks) != 0 {
		t.Errorf("Expected empty mocks slice, got %d", len(matcher.mocks))
	}
}

func TestMatcher_FindMatchingMock(t *testing.T) {
	logger := slog.Default()

	mocks := []models.Mock{
		{
			Request: models.RequestMatcher{
				Method: "GET",
				Path:   "/api/users",
			},
			Response: models.ResponseMock{
				Status: 200,
				Body:   map[string]interface{}{"message": "success"},
			},
		},
		{
			Request: models.RequestMatcher{
				Method: "POST",
				Path:   "/api/users",
			},
			Response: models.ResponseMock{
				Status: 201,
				Body:   map[string]interface{}{"message": "created"},
			},
		},
	}

	matcher := NewMatcher(logger, mocks)

	tests := []struct {
		name          string
		method        string
		path          string
		expectedMock  *models.Mock
		expectedIndex int
	}{
		{
			name:          "should find GET /api/users mock",
			method:        "GET",
			path:          "/api/users",
			expectedMock:  &mocks[0],
			expectedIndex: 0,
		},
		{
			name:          "should find POST /api/users mock",
			method:        "POST",
			path:          "/api/users",
			expectedMock:  &mocks[1],
			expectedIndex: 1,
		},
		{
			name:          "should not find PUT /api/users mock",
			method:        "PUT",
			path:          "/api/users",
			expectedMock:  nil,
			expectedIndex: -1,
		},
		{
			name:          "should not find GET /api/unknown mock",
			method:        "GET",
			path:          "/api/unknown",
			expectedMock:  nil,
			expectedIndex: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()
			c := echo.New().NewContext(req, rec)

			mock, index := matcher.FindMatchingMock(c)

			if tt.expectedMock == nil {
				if mock != nil {
					t.Errorf("Expected no mock to be found, but got one")
				}
				if index != tt.expectedIndex {
					t.Errorf("Expected index %d, got %d", tt.expectedIndex, index)
				}
			} else {
				if mock == nil {
					t.Errorf("Expected mock to be found, but got nil")
				} else {
					if mock.Request.Method != tt.expectedMock.Request.Method {
						t.Errorf("Expected method %s, got %s", tt.expectedMock.Request.Method, mock.Request.Method)
					}
					if mock.Request.Path != tt.expectedMock.Request.Path {
						t.Errorf("Expected path %s, got %s", tt.expectedMock.Request.Path, mock.Request.Path)
					}
				}
				if index != tt.expectedIndex {
					t.Errorf("Expected index %d, got %d", tt.expectedIndex, index)
				}
			}
		})
	}
}

func TestMatcher_MatchPath(t *testing.T) {
	logger := slog.Default()
	matcher := NewMatcher(logger, []models.Mock{})

	tests := []struct {
		name        string
		actual      string
		expected    string
		shouldMatch bool
	}{
		{
			name:        "exact path match",
			actual:      "/api/users",
			expected:    "/api/users",
			shouldMatch: true,
		},
		{
			name:        "path with parameter",
			actual:      "/api/users/123",
			expected:    "/api/users/:id",
			shouldMatch: true,
		},
		{
			name:        "path with multiple parameters",
			actual:      "/api/users/123/posts/456",
			expected:    "/api/users/:userId/posts/:postId",
			shouldMatch: true,
		},
		{
			name:        "path mismatch",
			actual:      "/api/users",
			expected:    "/api/posts",
			shouldMatch: false,
		},
		{
			name:        "different path length",
			actual:      "/api/users/123",
			expected:    "/api/users",
			shouldMatch: false,
		},
		{
			name:        "empty paths",
			actual:      "",
			expected:    "",
			shouldMatch: true,
		},
		{
			name:        "root path",
			actual:      "/",
			expected:    "/",
			shouldMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matcher.matchPath(tt.actual, tt.expected)
			if result != tt.shouldMatch {
				t.Errorf("Expected match %v for actual='%s' and expected='%s', got %v",
					tt.shouldMatch, tt.actual, tt.expected, result)
			}
		})
	}
}

func TestMatcher_BodyMatches(t *testing.T) {
	logger := slog.Default()
	matcher := NewMatcher(logger, []models.Mock{})

	tests := []struct {
		name        string
		expected    map[string]any
		body        string
		shouldMatch bool
	}{
		{
			name: "exact body match",
			expected: map[string]any{
				"name": "John",
				"age":  30,
			},
			body:        `{"name":"John","age":30}`,
			shouldMatch: true,
		},
		{
			name: "body mismatch",
			expected: map[string]any{
				"name": "John",
				"age":  30,
			},
			body:        `{"name":"Jane","age":25}`,
			shouldMatch: false,
		},
		{
			name: "invalid JSON body",
			expected: map[string]any{
				"name": "John",
			},
			body:        `{"name":"John"`,
			shouldMatch: false,
		},
		{
			name:        "empty body",
			expected:    map[string]any{},
			body:        `{}`,
			shouldMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matcher.bodyMatches(tt.expected, []byte(tt.body))
			if result != tt.shouldMatch {
				t.Errorf("Expected match %v for expected=%v and body='%s', got %v",
					tt.shouldMatch, tt.expected, tt.body, result)
			}
		})
	}
}

func TestMatcher_IsMatch_WithHeaders(t *testing.T) {
	logger := slog.Default()

	mock := models.Mock{
		Request: models.RequestMatcher{
			Method: "GET",
			Path:   "/api/users",
			Headers: map[string]string{
				"Authorization": "Bearer token123",
				"Content-Type":  "application/json",
			},
		},
		Response: models.ResponseMock{
			Status: 200,
			Body:   map[string]interface{}{"message": "success"},
		},
	}

	matcher := NewMatcher(logger, []models.Mock{mock})

	tests := []struct {
		name        string
		headers     map[string]string
		shouldMatch bool
	}{
		{
			name: "matching headers",
			headers: map[string]string{
				"Authorization": "Bearer token123",
				"Content-Type":  "application/json",
			},
			shouldMatch: true,
		},
		{
			name: "missing header",
			headers: map[string]string{
				"Authorization": "Bearer token123",
			},
			shouldMatch: false,
		},
		{
			name: "wrong header value",
			headers: map[string]string{
				"Authorization": "Bearer wrongtoken",
				"Content-Type":  "application/json",
			},
			shouldMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/users", nil)
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			c := echo.New().NewContext(req, rec)

			result := matcher.isMatch(c, mock)
			if result != tt.shouldMatch {
				t.Errorf("Expected match %v for headers %v, got %v",
					tt.shouldMatch, tt.headers, result)
			}
		})
	}
}

func TestMatcher_IsMatch_WithQueryParams(t *testing.T) {
	logger := slog.Default()

	mock := models.Mock{
		Request: models.RequestMatcher{
			Method: "GET",
			Path:   "/api/users",
			Query: map[string]string{
				"page":  "1",
				"limit": "10",
			},
		},
		Response: models.ResponseMock{
			Status: 200,
			Body:   map[string]interface{}{"message": "success"},
		},
	}

	matcher := NewMatcher(logger, []models.Mock{mock})

	tests := []struct {
		name        string
		query       string
		shouldMatch bool
	}{
		{
			name:        "matching query params",
			query:       "page=1&limit=10",
			shouldMatch: true,
		},
		{
			name:        "missing query param",
			query:       "page=1",
			shouldMatch: false,
		},
		{
			name:        "wrong query param value",
			query:       "page=1&limit=20",
			shouldMatch: false,
		},
		{
			name:        "no query params",
			query:       "",
			shouldMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/users?"+tt.query, nil)
			rec := httptest.NewRecorder()
			c := echo.New().NewContext(req, rec)

			result := matcher.isMatch(c, mock)
			if result != tt.shouldMatch {
				t.Errorf("Expected match %v for query '%s', got %v",
					tt.shouldMatch, tt.query, result)
			}
		})
	}
}

func TestMatcher_IsMatch_WithBody(t *testing.T) {
	logger := slog.Default()

	expectedBody := map[string]any{
		"name":  "John Doe",
		"email": "john@example.com",
	}

	mock := models.Mock{
		Request: models.RequestMatcher{
			Method: "POST",
			Path:   "/api/users",
			Body:   expectedBody,
		},
		Response: models.ResponseMock{
			Status: 201,
			Body:   map[string]interface{}{"message": "created"},
		},
	}

	matcher := NewMatcher(logger, []models.Mock{mock})

	tests := []struct {
		name        string
		body        string
		shouldMatch bool
	}{
		{
			name:        "matching body",
			body:        `{"name":"John Doe","email":"john@example.com"}`,
			shouldMatch: true,
		},
		{
			name:        "different body",
			body:        `{"name":"Jane Doe","email":"jane@example.com"}`,
			shouldMatch: false,
		},
		{
			name:        "invalid JSON body",
			body:        `{"name":"John Doe"`,
			shouldMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/users", bytes.NewReader([]byte(tt.body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			c := echo.New().NewContext(req, rec)

			result := matcher.isMatch(c, mock)
			if result != tt.shouldMatch {
				t.Errorf("Expected match %v for body '%s', got %v",
					tt.shouldMatch, tt.body, result)
			}
		})
	}
}
