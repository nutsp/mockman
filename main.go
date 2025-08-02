package main

import (
	"os"

	"mockman/internal/server"
)

func main() {
	// Get configuration from environment variables
	port := getEnv("PORT", "8082")
	mockConfigPath := getEnv("MOCK_CONFIG_PATH", "config/mocks")
	logLevel := getEnv("LOG_LEVEL", "INFO")
	enableVersioning := getEnv("ENABLE_VERSIONING", "false") == "true"
	enableProxy := getEnv("ENABLE_PROXY", "false") == "true"
	proxyRulesPath := getEnv("PROXY_RULES_PATH", "config/proxy-rules.yaml")

	// Create server configuration
	config := &server.Config{
		Port:             port,
		MockConfigPath:   mockConfigPath,
		LogLevel:         logLevel,
		EnableVersioning: enableVersioning,
		EnableProxy:      enableProxy,
		ProxyRulesPath:   proxyRulesPath,
	}

	// Create and start server
	srv := server.NewServer(config)
	if err := srv.Start(); err != nil {
		os.Exit(1)
	}
}

// getEnv gets an environment variable with a fallback default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
