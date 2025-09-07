# Testing Guide

This guide explains how to run tests for the GoChat backend application.

## Test Structure

The test suite is organized into two main categories:

### Unit Tests (`tests/unit/`)
- **WebSocket Tests**: `tests/unit/websocket/`
  - `hub_test.go` - Tests for WebSocket hub functionality
  - `handler_test.go` - Tests for WebSocket handler and origin validation
- **Other Unit Tests**: Additional unit tests for individual components

### Integration Tests (`tests/integration/`)
- **Auth Integration Tests**: `tests/integration/auth_test.go`
  - User registration and login
  - Password reset flow
  - Token refresh
  - Device management
  - Duplicate email handling

## Prerequisites

### For Unit Tests
- Go 1.19 or higher
- Required Go modules (automatically installed)

### For Integration Tests
- Docker (optional, tests will skip if not available)
- PostgreSQL (for Docker-based tests)
- Redis (for integration tests)

## Running Tests

### Quick Start
```bash
# Run all tests (unit + integration)
make test

# Run only unit tests
make test-unit

# Run only integration tests
make test-integration
```

### Docker-based Testing
If you have Docker installed and running:

```bash
# Run integration tests with Docker (full database testing)
make test-with-docker
```

### Without Docker
If you don't have Docker or it's not working:

```bash
# Run integration tests without Docker (skips database-dependent tests)
make test-without-docker
```

### Environment Variables
- `SKIP_DOCKER_TESTS`: Set to `true` to skip Docker-dependent tests
  ```bash
  SKIP_DOCKER_TESTS=true make test-integration
  ```

## Test Coverage

Generate a coverage report:
```bash
make test-coverage
```

This will create `coverage.out` and `coverage.html` files in the project root.

## Test Commands Reference

| Command | Description |
|---------|-------------|
| `make test` | Run all tests |
| `make test-unit` | Run unit tests only |
| `make test-integration` | Run integration tests |
| `make test-with-docker` | Run integration tests with Docker |
| `make test-without-docker` | Run integration tests without Docker |
| `make test-coverage` | Generate test coverage report |
| `make clean-test` | Clean test artifacts |

## Test Results

### Unit Tests
All unit tests should pass successfully:
- WebSocket hub functionality
- WebSocket handler and origin validation
- Client management and subscription handling

### Integration Tests
Integration tests behavior depends on Docker availability:

**With Docker:**
- Full database integration tests
- User authentication flows
- Password reset functionality
- Token management

**Without Docker:**
- Tests will be skipped with appropriate messages
- No test failures due to missing Docker

## Troubleshooting

### Docker Issues
If you encounter Docker-related errors:

1. **Ensure Docker is running**: Check your Docker daemon
2. **Windows-specific issues**: On Windows, you might need Docker Desktop running with elevated privileges
3. **Use fallback mode**: Run tests with `SKIP_DOCKER_TESTS=true`

### Test Failures
1. **Missing dependencies**: Ensure all Go modules are installed with `go mod tidy`
2. **Port conflicts**: Make sure no services are running on required ports
3. **Database issues**: For integration tests, ensure PostgreSQL is accessible

### Running Individual Tests
```bash
# Run specific test file
go test ./tests/unit/websocket/hub_test.go -v

# Run specific test function
go test ./tests/unit/websocket/... -v -run TestWebSocketHub_ClientManagement
```

## Continuous Integration

The tests are designed to work in CI/CD environments:

1. **Unit tests**: Always run
2. **Integration tests**: Run with Docker when available, skip gracefully otherwise
3. **Coverage**: Generate coverage reports for code quality metrics

## Contributing

When adding new tests:

1. **Unit tests**: Add to appropriate subdirectory in `tests/unit/`
2. **Integration tests**: Add to `tests/integration/`
3. **Follow existing patterns**: Use the same testing patterns and assertion libraries
4. **Handle Docker gracefully**: Use the same fallback mechanism for Docker-dependent tests
5. **Update documentation**: Add new test categories to this guide

## Test Dependencies

Key testing libraries used:
- `testify/testify` - Assertions and test suites
- `testcontainers/testcontainers-go` - Container-based testing
- `gorilla/websocket` - WebSocket testing
- `pgx/v5` - PostgreSQL testing

## Best Practices

1. **Test isolation**: Each test should be independent
2. **Cleanup**: Properly clean up resources after each test
3. **Error handling**: Handle errors gracefully in tests
4. **Mocking**: Use mocks for external dependencies when appropriate
5. **Documentation**: Add clear comments explaining complex test scenarios