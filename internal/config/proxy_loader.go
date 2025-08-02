package config

import (
	"io/ioutil"
	"log/slog"
	"strings"

	"mockman/internal/models"

	"gopkg.in/yaml.v3"
)

// ProxyLoader handles loading proxy rules from YAML files
type ProxyLoader struct {
	logger *slog.Logger
}

// NewProxyLoader creates a new proxy rules loader
func NewProxyLoader(logger *slog.Logger) *ProxyLoader {
	return &ProxyLoader{
		logger: logger,
	}
}

// LoadProxyRules loads proxy rules from a YAML file
func (pl *ProxyLoader) LoadProxyRules(filePath string) (models.ProxyRules, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var config struct {
		ProxyRules models.ProxyRules `yaml:"proxy_rules"`
	}

	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	pl.logger.Info("Loaded proxy rules", "count", len(config.ProxyRules), "file", filePath)

	// Log each proxy rule
	for i, rule := range config.ProxyRules {
		pl.logger.Debug("Proxy rule loaded",
			"index", i+1,
			"path", rule.Path,
			"target_url", rule.TargetURL,
			"timeout", rule.Timeout)
	}

	return config.ProxyRules, nil
}

// FindMatchingProxyRule finds a proxy rule that matches the given path
func (pl *ProxyLoader) FindMatchingProxyRule(path string, rules models.ProxyRules) *models.ProxyRule {
	for _, rule := range rules {
		if pl.pathMatches(path, rule.Path) {
			pl.logger.Debug("Found matching proxy rule",
				"path", path,
				"rule_path", rule.Path,
				"target_url", rule.TargetURL)
			return &rule
		}
	}
	return nil
}

// pathMatches checks if a path matches a pattern
// Supports wildcard patterns like "/api/*", "/users/:id", etc.
func (pl *ProxyLoader) pathMatches(actualPath, pattern string) bool {
	// Handle wildcard patterns
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		return strings.HasPrefix(actualPath, prefix)
	}

	// Handle parameter patterns like "/users/:id"
	if strings.Contains(pattern, ":") {
		return pl.matchParameterizedPath(actualPath, pattern)
	}

	// Exact match
	return actualPath == pattern
}

// matchParameterizedPath matches paths with parameters
func (pl *ProxyLoader) matchParameterizedPath(actualPath, pattern string) bool {
	actualParts := strings.Split(strings.Trim(actualPath, "/"), "/")
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")

	if len(actualParts) != len(patternParts) {
		return false
	}

	for i, patternPart := range patternParts {
		if strings.HasPrefix(patternPart, ":") {
			continue // Parameter matches anything
		}
		if actualParts[i] != patternPart {
			return false
		}
	}

	return true
}
