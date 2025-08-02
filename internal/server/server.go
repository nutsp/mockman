package server

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"mockman/internal/config"
	"mockman/internal/handler"
	"mockman/internal/logger"
	"mockman/internal/matcher"
	"mockman/internal/models"

	"github.com/labstack/echo/v4"
)

// Config holds server configuration
type Config struct {
	Port             string
	MockConfigPath   string
	LogLevel         string
	EnableVersioning bool
	EnableProxy      bool
	ProxyRulesPath   string
}

// Server represents the mock API server
type Server struct {
	config *Config
	logger *slog.Logger
	echo   *echo.Echo
}

// NewServer creates a new server instance
func NewServer(config *Config) *Server {
	// Initialize logger
	logger := logger.NewLoggerFromEnv()

	// Create Echo instance
	e := echo.New()

	e.HideBanner = true

	return &Server{
		config: config,
		logger: logger,
		echo:   e,
	}
}

// Start initializes and starts the server
func (s *Server) Start() error {
	// Load mock configurations
	loader := config.NewLoader(s.logger)
	var mocks []models.Mock
	var err error

	if s.config.EnableVersioning {
		s.logger.Info("Loading versioned mock configurations")
		mocks, err = loader.LoadMocksFromVersionedDirectory(s.config.MockConfigPath)
	} else {
		s.logger.Info("Loading standard mock configurations")
		mocks, err = loader.LoadMocksFromDirectory(s.config.MockConfigPath)
	}

	if err != nil {
		s.logger.Error("Failed to load mock configurations", "error", err)
		os.Exit(1)
	}

	// Log mock endpoints configuration
	s.logger.Info("Mock endpoints configuration loaded",
		"endpoints", func() []map[string]interface{} {
			var endpoints []map[string]interface{}
			for i, mock := range mocks {
				endpoints = append(endpoints, map[string]interface{}{
					"id":     i + 1,
					"method": mock.Request.Method,
					"path":   mock.Request.Path,
					"status": mock.Response.Status,
				})
				// Debug log for each endpoint
				s.logger.Debug("Loaded mock endpoint",
					"id", i+1,
					"method", mock.Request.Method,
					"path", mock.Request.Path,
					"status", mock.Response.Status)
			}
			return endpoints
		}())

	// Load proxy rules if enabled
	var proxyRules models.ProxyRules
	if s.config.EnableProxy && s.config.ProxyRulesPath != "" {
		proxyLoader := config.NewProxyLoader(s.logger)
		rules, err := proxyLoader.LoadProxyRules(s.config.ProxyRulesPath)
		if err != nil {
			s.logger.Error("Failed to load proxy rules", "error", err)
			os.Exit(1)
		}
		proxyRules = rules
	}

	// Initialize matcher and handler
	matcher := matcher.NewMatcher(s.logger, mocks)
	requestHandler := handler.NewHandler(s.logger, matcher, s.config.EnableProxy, proxyRules)

	// Setup routes
	s.echo.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"status":    "healthy",
			"service":   "mockman",
			"version":   "1.0.0",
			"timestamp": time.Now().UTC(),
		})
	})
	s.echo.Any("/*", requestHandler.HandleRequest)

	// Start server
	s.logger.Info("Starting Mockman API Mock Server",
		"port", s.config.Port,
		"mock_config_path", s.config.MockConfigPath,
		"total_endpoints", len(mocks))

	return s.echo.Start(":" + s.config.Port)
}

// Stop gracefully stops the server
func (s *Server) Stop() error {
	s.logger.Info("Stopping Mockman API Mock Server")
	return s.echo.Close()
}
