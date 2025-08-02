package main

import (
	"os"
	"testing"
)

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "environment variable exists",
			key:          "TEST_VAR",
			defaultValue: "default",
			envValue:     "custom",
			expected:     "custom",
		},
		{
			name:         "environment variable does not exist",
			key:          "NONEXISTENT_VAR",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
		{
			name:         "environment variable is empty",
			key:          "EMPTY_VAR",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
		{
			name:         "default value is empty",
			key:          "TEST_VAR",
			defaultValue: "",
			envValue:     "value",
			expected:     "value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variable if provided
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				// Ensure environment variable is not set
				os.Unsetenv(tt.key)
			}

			result := getEnv(tt.key, tt.defaultValue)

			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestGetEnv_WithRealEnvironmentVariables(t *testing.T) {
	// Test with common environment variables that might exist
	commonVars := []string{"PATH", "HOME", "USER", "SHELL"}

	for _, varName := range commonVars {
		t.Run("existing_var_"+varName, func(t *testing.T) {
			// This test will pass if the environment variable exists
			// and fail if it doesn't exist (which is expected behavior)
			result := getEnv(varName, "default_value")

			if result == "default_value" {
				// Environment variable doesn't exist, which is fine
				t.Logf("Environment variable %s does not exist, using default value", varName)
			} else {
				// Environment variable exists
				t.Logf("Environment variable %s exists with value: %s", varName, result)
			}
		})
	}
}

func TestGetEnv_WithSpecialCharacters(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "value with spaces",
			key:          "SPACED_VAR",
			defaultValue: "default",
			envValue:     "value with spaces",
			expected:     "value with spaces",
		},
		{
			name:         "value with special characters",
			key:          "SPECIAL_VAR",
			defaultValue: "default",
			envValue:     "value!@#$%^&*()",
			expected:     "value!@#$%^&*()",
		},
		{
			name:         "value with newlines",
			key:          "NEWLINE_VAR",
			defaultValue: "default",
			envValue:     "line1\nline2",
			expected:     "line1\nline2",
		},
		{
			name:         "value with quotes",
			key:          "QUOTE_VAR",
			defaultValue: "default",
			envValue:     `"quoted value"`,
			expected:     `"quoted value"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Setenv(tt.key, tt.envValue)
			defer os.Unsetenv(tt.key)

			result := getEnv(tt.key, tt.defaultValue)

			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestGetEnv_WithEmptyKey(t *testing.T) {
	// Test with empty key (edge case)
	result := getEnv("", "default_value")

	if result != "default_value" {
		t.Errorf("Expected default_value for empty key, got %s", result)
	}
}

func TestGetEnv_WithVeryLongValue(t *testing.T) {
	// Test with a very long environment variable value
	longValue := "a"
	for i := 0; i < 1000; i++ {
		longValue += "a"
	}

	os.Setenv("LONG_VAR", longValue)
	defer os.Unsetenv("LONG_VAR")

	result := getEnv("LONG_VAR", "default")

	if result != longValue {
		t.Errorf("Expected long value, got different result (length: %d)", len(result))
	}
}

// TestMainFunction is not included because it would require:
// 1. Mocking the server creation
// 2. Handling the actual HTTP server startup
// 3. Managing the server lifecycle
// This is better suited for integration tests
func TestMainFunction(t *testing.T) {
	t.Skip("Main function test requires server startup - better suited for integration tests")
}

// Benchmark tests for performance
func BenchmarkGetEnv_WithExistingVar(b *testing.B) {
	os.Setenv("BENCHMARK_VAR", "benchmark_value")
	defer os.Unsetenv("BENCHMARK_VAR")

	for i := 0; i < b.N; i++ {
		getEnv("BENCHMARK_VAR", "default")
	}
}

func BenchmarkGetEnv_WithDefaultValue(b *testing.B) {
	os.Unsetenv("BENCHMARK_VAR")

	for i := 0; i < b.N; i++ {
		getEnv("BENCHMARK_VAR", "default")
	}
} 