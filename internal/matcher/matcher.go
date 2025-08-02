package matcher

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"strings"

	"mockman/internal/models"

	"github.com/labstack/echo/v4"
)

// Matcher handles request matching logic
type Matcher struct {
	logger *slog.Logger
	mocks  []models.Mock
}

// NewMatcher creates a new request matcher
func NewMatcher(logger *slog.Logger, mocks []models.Mock) *Matcher {
	return &Matcher{
		logger: logger,
		mocks:  mocks,
	}
}

// FindMatchingMock finds a mock that matches the given request
func (m *Matcher) FindMatchingMock(c echo.Context) (*models.Mock, int) {
	req := c.Request()

	for i, mock := range m.mocks {
		if m.isMatch(c, mock) {
			m.logger.Info("Mock matched",
				"mock_id", i+1,
				"method", mock.Request.Method,
				"path", mock.Request.Path,
				"status", mock.Response.Status)
			return &mock, i
		}
	}

	m.logger.Warn("No mock found for request",
		"method", req.Method,
		"path", req.URL.Path)
	return nil, -1
}

// isMatch checks if a request matches a mock configuration
func (m *Matcher) isMatch(c echo.Context, mock models.Mock) bool {
	req := c.Request()

	// Match method
	if !strings.EqualFold(req.Method, mock.Request.Method) {
		m.logger.Debug("Method mismatch",
			"expected", mock.Request.Method,
			"got", req.Method)
		return false
	}

	// Match path (exact or parameterized)
	if !m.matchPath(req.URL.Path, mock.Request.Path) {
		m.logger.Debug("Path mismatch",
			"expected", mock.Request.Path,
			"got", req.URL.Path)
		return false
	}

	// Match headers
	for key, val := range mock.Request.Headers {
		if req.Header.Get(key) != val {
			m.logger.Debug("Header mismatch",
				"header", key,
				"expected", val,
				"got", req.Header.Get(key))
			return false
		}
	}

	// Match query params
	q := req.URL.Query()
	for key, val := range mock.Request.Query {
		if q.Get(key) != val {
			m.logger.Debug("Query mismatch",
				"param", key,
				"expected", val,
				"got", q.Get(key))
			return false
		}
	}

	// Match body
	if mock.Request.Body != nil {
		buf, err := io.ReadAll(req.Body)
		if err != nil {
			m.logger.Error("Failed to read request body", "error", err)
			return false
		}
		req.Body = io.NopCloser(bytes.NewReader(buf)) // reset reader
		if !m.bodyMatches(mock.Request.Body, buf) {
			m.logger.Debug("Body mismatch",
				"expected", mock.Request.Body,
				"got", string(buf))
			return false
		}
	}

	return true
}

// matchPath checks if the actual path matches the expected path (with parameter support)
func (m *Matcher) matchPath(actual, expected string) bool {
	// Basic match: exact or with ":param" support
	aParts := strings.Split(strings.Trim(actual, "/"), "/")
	eParts := strings.Split(strings.Trim(expected, "/"), "/")

	if len(aParts) != len(eParts) {
		return false
	}

	for i := range aParts {
		if strings.HasPrefix(eParts[i], ":") {
			continue
		}
		if aParts[i] != eParts[i] {
			return false
		}
	}
	return true
}

// bodyMatches checks if the request body matches the expected body
func (m *Matcher) bodyMatches(expected map[string]any, body []byte) bool {
	var actual map[string]any
	if err := json.Unmarshal(body, &actual); err != nil {
		return false
	}

	// Use JSON marshaling to normalize the comparison
	expectedJSON, err := json.Marshal(expected)
	if err != nil {
		return false
	}

	actualJSON, err := json.Marshal(actual)
	if err != nil {
		return false
	}

	return string(expectedJSON) == string(actualJSON)
}
