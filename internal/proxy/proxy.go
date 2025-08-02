package proxy

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"

	"mockman/internal/models"
	"github.com/labstack/echo/v4"
)

// Proxy handles request forwarding to backend services
type Proxy struct {
	logger *slog.Logger
	client *http.Client
}

// NewProxy creates a new proxy instance
func NewProxy(logger *slog.Logger) *Proxy {
	return &Proxy{
		logger: logger,
		client: &http.Client{
			Timeout: 30 * time.Second, // Default timeout
		},
	}
}

// ForwardRequest forwards the request to the target URL
func (p *Proxy) ForwardRequest(c echo.Context, config models.ProxyConfig) error {
	req := c.Request()
	
	// Create target URL
	targetURL := config.TargetURL + req.URL.Path
	if req.URL.RawQuery != "" {
		targetURL += "?" + req.URL.RawQuery
	}

	p.logger.Info("Forwarding request to backend",
		"method", req.Method,
		"original_path", req.URL.Path,
		"target_url", targetURL)

	// Read request body
	var body io.Reader
	if req.Body != nil {
		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			p.logger.Error("Failed to read request body", "error", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to read request body"})
		}
		req.Body = io.NopCloser(bytes.NewReader(bodyBytes)) // Reset body for potential reuse
		body = bytes.NewReader(bodyBytes)
	}

	// Create new request
	proxyReq, err := http.NewRequestWithContext(context.Background(), req.Method, targetURL, body)
	if err != nil {
		p.logger.Error("Failed to create proxy request", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to create proxy request"})
	}

	// Copy headers from original request
	for key, values := range req.Header {
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	// Add custom headers from config
	for key, value := range config.Headers {
		proxyReq.Header.Set(key, value)
	}

	// Set timeout if configured
	if config.Timeout > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(config.Timeout)*time.Second)
		defer cancel()
		proxyReq = proxyReq.WithContext(ctx)
	}

	// Execute request
	startTime := time.Now()
	resp, err := p.client.Do(proxyReq)
	if err != nil {
		p.logger.Error("Failed to forward request", "error", err, "target_url", targetURL)
		return c.JSON(http.StatusBadGateway, map[string]string{"error": "failed to forward request to backend"})
	}
	defer resp.Body.Close()

	duration := time.Since(startTime)
	p.logger.Info("Backend response received",
		"method", req.Method,
		"path", req.URL.Path,
		"status", resp.StatusCode,
		"duration", duration)

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Response().Header().Add(key, value)
		}
	}

	// Set response status
	c.Response().WriteHeader(resp.StatusCode)

	// Copy response body
	_, err = io.Copy(c.Response(), resp.Body)
	if err != nil {
		p.logger.Error("Failed to copy response body", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to copy response body"})
	}

	return nil
} 