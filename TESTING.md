# Testing Guide for Mockman

This document describes the testing strategy and how to run tests for the Mockman application.

## Overview

Mockman uses a comprehensive testing strategy with unit tests covering all major components:

- **Matcher**: Tests request matching logic
- **Handler**: Tests HTTP request handling and response generation
- **Models**: Tests data structure serialization/deserialization
- **Server**: Tests server configuration and initialization
- **Main**: Tests environment variable handling

## Test Structure

### Unit Tests

Unit tests are located alongside the source code with the `_test.go` suffix:

```
mockman/
├── main_test.go                    # Tests for main package
├── internal/
│   ├── matcher/
│   │   ├── matcher.go
│   │   └── matcher_test.go         # Tests for request matching
│   ├── handler/
│   │   ├── handler.go
│   │   └── handler_test.go         # Tests for HTTP handling
│   ├── models/
│   │   ├── mock.go
│   │   └── mock_test.go            # Tests for data models
│   └── server/
│       ├── server.go
│       └── server_test.go          # Tests for server configuration
```

## Running Tests

### Using Makefile (Recommended)

```bash
# Run all unit tests
make test-unit

# Run tests with coverage report
make test-coverage

# Run tests with race detection
make test-race

# Run benchmarks
make benchmark

# Run specific test packages
make test-matcher
make test-handler
make test-models
make test-server
make test-main
```

### Using Go Commands Directly

```bash
# Run all tests
go test -v ./...

# Run tests with coverage
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# Run tests with race detection
go test -race -v ./...

# Run benchmarks
go test -bench=. -benchmem ./...

# Run specific package tests
go test -v ./internal/matcher
go test -v ./internal/handler
go test -v ./internal/models
go test -v ./internal/server
go test -v ./main
```

## Test Coverage

The test suite covers:

### Matcher Tests (`internal/matcher/matcher_test.go`)
- ✅ Request matching by method and path
- ✅ Path parameter matching (`/api/users/:id`)
- ✅ Header matching
- ✅ Query parameter matching
- ✅ Request body matching
- ✅ Edge cases and error conditions

### Handler Tests (`internal/handler/handler_test.go`)
- ✅ Mock response generation
- ✅ Response time delays
- ✅ Header setting
- ✅ Error handling (404 when no mock found)
- ✅ Proxy rule matching
- ✅ Complex response bodies
- ✅ Request body matching

### Models Tests (`internal/models/mock_test.go`)
- ✅ YAML serialization/deserialization
- ✅ Request matcher structure
- ✅ Response mock structure
- ✅ Proxy configuration
- ✅ Default value handling
- ✅ Complex nested structures

### Server Tests (`internal/server/server_test.go`)
- ✅ Server creation and configuration
- ✅ Echo framework setup
- ✅ Logger initialization
- ✅ Configuration validation
- ✅ Different log levels
- ✅ Proxy and versioning flags

### Main Tests (`main_test.go`)
- ✅ Environment variable handling
- ✅ Default value fallbacks
- ✅ Special characters in env vars
- ✅ Performance benchmarks

## Test Categories

### Unit Tests
- **Isolation**: Each test focuses on a single function or method
- **Speed**: Fast execution without external dependencies
- **Reliability**: Deterministic results
- **Coverage**: High code coverage for critical paths

### Integration Tests
- **HTTP Endpoints**: Test actual HTTP requests (skipped in unit tests)
- **File System**: Test YAML file loading (requires test fixtures)
- **Network**: Test proxy functionality (requires external services)

### Benchmarks
- **Performance**: Measure function execution time
- **Memory**: Track memory allocation patterns
- **Concurrency**: Test race conditions

## Best Practices

### Test Organization
1. **Table-Driven Tests**: Use struct slices for multiple test cases
2. **Descriptive Names**: Test names should clearly describe what is being tested
3. **Setup/Teardown**: Use `defer` for cleanup operations
4. **Error Messages**: Provide clear error messages with expected vs actual values

### Test Data
1. **Fixtures**: Use realistic test data that matches production scenarios
2. **Edge Cases**: Test boundary conditions and error cases
3. **Randomization**: Use deterministic but varied test data

### Mocking
1. **HTTP Requests**: Use `httptest` for HTTP testing
2. **File System**: Use temporary files or mock file operations
3. **External Services**: Mock external API calls

## Coverage Goals

- **Minimum Coverage**: 80% for all packages
- **Critical Paths**: 100% coverage for request matching and response generation
- **Error Handling**: Test all error conditions and edge cases

## Continuous Integration

Tests are automatically run:
- On every pull request
- Before merging to main branch
- As part of the release process

## Troubleshooting

### Common Issues

1. **Import Errors**: Ensure all dependencies are installed (`go mod tidy`)
2. **Test Failures**: Check that test data matches expected format
3. **Race Conditions**: Use `-race` flag to detect concurrency issues
4. **Coverage Issues**: Ensure all code paths are tested

### Debugging Tests

```bash
# Run tests with verbose output
go test -v -count=1 ./internal/matcher

# Run specific test function
go test -v -run TestMatcher_FindMatchingMock ./internal/matcher

# Run tests with debug output
go test -v -debug ./internal/handler
```

## Future Improvements

1. **Integration Tests**: Add end-to-end tests with real HTTP server
2. **Performance Tests**: Add load testing for high-traffic scenarios
3. **Security Tests**: Add tests for input validation and security vulnerabilities
4. **API Tests**: Add tests for all API endpoints with various scenarios 