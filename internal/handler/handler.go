package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"mockman/internal/config"
	"mockman/internal/matcher"
	"mockman/internal/models"
	"mockman/internal/proxy"

	"github.com/labstack/echo/v4"
)

// Handler handles HTTP requests and returns mock responses
type Handler struct {
	logger      *slog.Logger
	matcher     *matcher.Matcher
	proxy       *proxy.Proxy
	enableProxy bool
	proxyRules  models.ProxyRules
	proxyLoader *config.ProxyLoader
}

// NewHandler creates a new HTTP handler
func NewHandler(logger *slog.Logger, matcher *matcher.Matcher, enableProxy bool, proxyRules models.ProxyRules) *Handler {
	return &Handler{
		logger:      logger,
		matcher:     matcher,
		proxy:       proxy.NewProxy(logger),
		enableProxy: enableProxy,
		proxyRules:  proxyRules,
		proxyLoader: config.NewProxyLoader(logger),
	}
}

// HandleRequest handles incoming HTTP requests and returns appropriate mock responses
func (h *Handler) HandleRequest(c echo.Context) error {
	req := c.Request()
	startTime := time.Now()

	h.logger.Info("Incoming request",
		"method", req.Method,
		"path", req.URL.Path,
		"remote_addr", req.RemoteAddr)

	// Find matching mock
	mock, mockIndex := h.matcher.FindMatchingMock(c)
	if mock == nil {
		duration := time.Since(startTime)
		h.logger.Warn("No mock found for request",
			"method", req.Method,
			"path", req.URL.Path,
			"duration", duration)

		// Try to find matching proxy rule
		if h.enableProxy && len(h.proxyRules) > 0 {
			proxyRule := h.proxyLoader.FindMatchingProxyRule(req.URL.Path, h.proxyRules)
			if proxyRule != nil {
				h.logger.Info("Found matching proxy rule",
					"method", req.Method,
					"path", req.URL.Path,
					"rule_path", proxyRule.Path,
					"target_url", proxyRule.TargetURL)
				return h.proxy.ForwardRequest(c, models.ProxyConfig{
					TargetURL: proxyRule.TargetURL,
					Headers:   proxyRule.Headers,
					Timeout:   proxyRule.Timeout,
				})
			}
		}

		return c.JSON(http.StatusNotFound, map[string]string{"error": "no matching mock found"})
	}

	// Apply response time delay if configured
	if mock.Response.ResponseTime > 0 {
		h.logger.Debug("Applying response time delay",
			"mock_id", mockIndex+1,
			"response_time_ms", mock.Response.ResponseTime)
		time.Sleep(time.Duration(mock.Response.ResponseTime) * time.Millisecond)
	}

	duration := time.Since(startTime)
	h.logger.Info("Mock response sent",
		"mock_id", mockIndex+1,
		"method", mock.Request.Method,
		"path", mock.Request.Path,
		"status", mock.Response.Status,
		"duration", duration,
		"configured_delay_ms", mock.Response.ResponseTime)

	// Set response headers
	for k, v := range mock.Response.Headers {
		c.Response().Header().Set(k, v)
	}

	// Set response status
	c.Response().WriteHeader(mock.Response.Status)

	// Write response body
	if mock.Response.Body != nil {
		respBody, err := json.Marshal(mock.Response.Body)
		if err != nil {
			h.logger.Error("Failed to marshal response body", "error", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		}
		c.Response().Write(respBody)
	}

	return nil
}
