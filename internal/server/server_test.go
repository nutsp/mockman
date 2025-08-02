package server

import (
	"testing"
)

func TestNewServer(t *testing.T) {
	config := &Config{
		Port:             "8080",
		MockConfigPath:   "config/mocks",
		LogLevel:         "INFO",
		EnableVersioning: false,
		EnableProxy:      false,
		ProxyRulesPath:   "config/proxy-rules.yaml",
	}

	server := NewServer(config)

	if server == nil {
		t.Fatal("Expected server to be created, got nil")
	}

	if server.config != config {
		t.Error("Expected config to be set correctly")
	}

	if server.logger == nil {
		t.Error("Expected logger to be initialized")
	}

	if server.echo == nil {
		t.Error("Expected Echo instance to be created")
	}
}

func TestServer_ConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
	}{
		{
			name: "valid config",
			config: &Config{
				Port:             "8080",
				MockConfigPath:   "config/mocks",
				LogLevel:         "INFO",
				EnableVersioning: false,
				EnableProxy:      false,
				ProxyRulesPath:   "config/proxy-rules.yaml",
			},
			expectError: false,
		},
		{
			name: "empty port",
			config: &Config{
				Port:             "",
				MockConfigPath:   "config/mocks",
				LogLevel:         "INFO",
				EnableVersioning: false,
				EnableProxy:      false,
				ProxyRulesPath:   "config/proxy-rules.yaml",
			},
			expectError: false, // Port can be empty, it will use default
		},
		{
			name: "empty mock config path",
			config: &Config{
				Port:             "8080",
				MockConfigPath:   "",
				LogLevel:         "INFO",
				EnableVersioning: false,
				EnableProxy:      false,
				ProxyRulesPath:   "config/proxy-rules.yaml",
			},
			expectError: false, // Path can be empty, it will use default
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := NewServer(tt.config)

			if server == nil {
				t.Fatal("Expected server to be created, got nil")
			}

			// Verify config values are set correctly
			if server.config.Port != tt.config.Port {
				t.Errorf("Expected port %s, got %s", tt.config.Port, server.config.Port)
			}

			if server.config.MockConfigPath != tt.config.MockConfigPath {
				t.Errorf("Expected mock config path %s, got %s", tt.config.MockConfigPath, server.config.MockConfigPath)
			}

			if server.config.LogLevel != tt.config.LogLevel {
				t.Errorf("Expected log level %s, got %s", tt.config.LogLevel, server.config.LogLevel)
			}

			if server.config.EnableVersioning != tt.config.EnableVersioning {
				t.Errorf("Expected enable versioning %v, got %v", tt.config.EnableVersioning, server.config.EnableVersioning)
			}

			if server.config.EnableProxy != tt.config.EnableProxy {
				t.Errorf("Expected enable proxy %v, got %v", tt.config.EnableProxy, server.config.EnableProxy)
			}

			if server.config.ProxyRulesPath != tt.config.ProxyRulesPath {
				t.Errorf("Expected proxy rules path %s, got %s", tt.config.ProxyRulesPath, server.config.ProxyRulesPath)
			}
		})
	}
}

func TestServer_EchoConfiguration(t *testing.T) {
	config := &Config{
		Port:             "8080",
		MockConfigPath:   "config/mocks",
		LogLevel:         "INFO",
		EnableVersioning: false,
		EnableProxy:      false,
		ProxyRulesPath:   "config/proxy-rules.yaml",
	}

	server := NewServer(config)

	if server.echo == nil {
		t.Fatal("Expected Echo instance to be created")
	}

	// Check that banner is hidden
	if !server.echo.HideBanner {
		t.Error("Expected Echo banner to be hidden")
	}
}

func TestServer_LoggerConfiguration(t *testing.T) {
	config := &Config{
		Port:             "8080",
		MockConfigPath:   "config/mocks",
		LogLevel:         "DEBUG",
		EnableVersioning: false,
		EnableProxy:      false,
		ProxyRulesPath:   "config/proxy-rules.yaml",
	}

	server := NewServer(config)

	if server.logger == nil {
		t.Fatal("Expected logger to be initialized")
	}

	// Test that logger can be used
	server.logger.Info("Test log message")
}

func TestServer_ConfigFields(t *testing.T) {
	config := &Config{
		Port:             "9090",
		MockConfigPath:   "test/mocks",
		LogLevel:         "WARN",
		EnableVersioning: true,
		EnableProxy:      true,
		ProxyRulesPath:   "test/proxy-rules.yaml",
	}

	server := NewServer(config)

	// Test all config fields are accessible
	if server.config.Port != "9090" {
		t.Errorf("Expected port 9090, got %s", server.config.Port)
	}

	if server.config.MockConfigPath != "test/mocks" {
		t.Errorf("Expected mock config path test/mocks, got %s", server.config.MockConfigPath)
	}

	if server.config.LogLevel != "WARN" {
		t.Errorf("Expected log level WARN, got %s", server.config.LogLevel)
	}

	if !server.config.EnableVersioning {
		t.Error("Expected enable versioning to be true")
	}

	if !server.config.EnableProxy {
		t.Error("Expected enable proxy to be true")
	}

	if server.config.ProxyRulesPath != "test/proxy-rules.yaml" {
		t.Errorf("Expected proxy rules path test/proxy-rules.yaml, got %s", server.config.ProxyRulesPath)
	}
}

func TestServer_Stop(t *testing.T) {
	config := &Config{
		Port:             "8080",
		MockConfigPath:   "config/mocks",
		LogLevel:         "INFO",
		EnableVersioning: false,
		EnableProxy:      false,
		ProxyRulesPath:   "config/proxy-rules.yaml",
	}

	server := NewServer(config)

	// Test that Stop method exists and can be called
	err := server.Stop()
	if err != nil {
		t.Errorf("Expected no error from Stop(), got %v", err)
	}
}

// TestServer_Start is not included because it would require actual HTTP server startup
// which is more of an integration test. In a real scenario, you might want to:
// 1. Use a test HTTP server
// 2. Mock the config loader
// 3. Test the health endpoint separately
func TestServer_HealthEndpoint(t *testing.T) {
	// This test would require starting the server and making HTTP requests
	// For unit tests, we'll skip this and focus on the server creation and configuration
	t.Skip("Health endpoint test requires HTTP server startup - better suited for integration tests")
}

func TestServer_WithDifferentLogLevels(t *testing.T) {
	logLevels := []string{"DEBUG", "INFO", "WARN", "ERROR"}

	for _, level := range logLevels {
		t.Run("log_level_"+level, func(t *testing.T) {
			config := &Config{
				Port:             "8080",
				MockConfigPath:   "config/mocks",
				LogLevel:         level,
				EnableVersioning: false,
				EnableProxy:      false,
				ProxyRulesPath:   "config/proxy-rules.yaml",
			}

			server := NewServer(config)

			if server == nil {
				t.Fatal("Expected server to be created")
			}

			if server.logger == nil {
				t.Fatal("Expected logger to be initialized")
			}

			// Test that logger works with different levels
			server.logger.Debug("Debug message")
			server.logger.Info("Info message")
			server.logger.Warn("Warn message")
			server.logger.Error("Error message")
		})
	}
}

func TestServer_WithProxyEnabled(t *testing.T) {
	config := &Config{
		Port:             "8080",
		MockConfigPath:   "config/mocks",
		LogLevel:         "INFO",
		EnableVersioning: false,
		EnableProxy:      true,
		ProxyRulesPath:   "config/proxy-rules.yaml",
	}

	server := NewServer(config)

	if server == nil {
		t.Fatal("Expected server to be created")
	}

	if !server.config.EnableProxy {
		t.Error("Expected proxy to be enabled")
	}

	if server.config.ProxyRulesPath != "config/proxy-rules.yaml" {
		t.Errorf("Expected proxy rules path config/proxy-rules.yaml, got %s", server.config.ProxyRulesPath)
	}
}

func TestServer_WithVersioningEnabled(t *testing.T) {
	config := &Config{
		Port:             "8080",
		MockConfigPath:   "config/mocks",
		LogLevel:         "INFO",
		EnableVersioning: true,
		EnableProxy:      false,
		ProxyRulesPath:   "config/proxy-rules.yaml",
	}

	server := NewServer(config)

	if server == nil {
		t.Fatal("Expected server to be created")
	}

	if !server.config.EnableVersioning {
		t.Error("Expected versioning to be enabled")
	}
} 