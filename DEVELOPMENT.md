# Fleet MCP Server Development Guide

## Prerequisites

- **Go 1.21 or later** (required by MCP SDK - uses `iter`, `cmp`, `log/slog`, `maps`, `slices` packages)
- Docker (for containerized builds)
- kubectl (for Kubernetes deployment)
- Access to a Kubernetes cluster with Fleet installed
- Rancher server (optional, for Rancher integration)

> **Note**: The MCP Go SDK requires Go 1.21+ due to dependencies on newer standard library packages. If you have Go 1.19, you'll need to upgrade to build this project.

## Project Structure

```
fleet-mcp/
├── main.go                      # MCP server entry point
├── go.mod                       # Go module definition
├── Makefile                     # Build automation
├── README.md                    # User documentation
├── .gitignore                   # Git ignore rules
├── internal/
│   ├── client/                  # Kubernetes client wrapper
│   │   └── client.go
│   ├── converter/               # Resource kind to GVR mappings
│   │   ├── converter.go
│   │   └── converter_test.go
│   ├── response/                # MCP response builder
│   │   ├── response.go
│   │   └── response_test.go
│   ├── tools/                   # MCP tool implementations
│   │   ├── tools.go             # Read operations
│   │   └── tools_operations.go  # Write & diagnostic operations
│   └── mocks/                   # Test mocks (to be generated)
└── package/
    ├── Dockerfile               # Container image
    └── fleet-mcp.yaml          # Kubernetes manifests
```

## Development Workflow

### 1. Setup Development Environment

```bash
# Clone the repository
cd /Users/rossella/workspace/fleet/fleet-mcp

# Install dependencies
make install-deps

# Run tests
make test

# Build the binary
make build
```

### 2. Running Locally

For local development without TLS:

```bash
# Set environment variables
export INSECURE_SKIP_TLS=true
export PORT=8080
export HOST=0.0.0.0

# Build and run
make build
make run
```

Or use a kubeconfig directly:

```bash
# Modify main.go to use kubeconfig instead of token
# Then run:
./fleet-mcp
```

### 3. Testing with curl

Test the health endpoint (once implemented):

```bash
curl http://localhost:8080/health
```

Test an MCP tool call:

```bash
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -H "R_token: <your-rancher-token>" \
  -H "R_url: https://rancher.example.com" \
  -d '{
    "method": "listGitRepos",
    "params": {
      "namespace": "fleet-default"
    }
  }'
```

### 4. Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run tests for specific package
go test -v ./internal/converter/...

# Run specific test
go test -v -run TestKindToGVR ./internal/converter/
```

### 5. Building Docker Image

```bash
# Build single-platform image
make docker-build

# Build and push multi-platform image
make docker-buildx IMAGE_TAG=v1.0.0

# Build with custom tag
make docker-build IMAGE_TAG=dev
```

### 6. Deploying to Kubernetes

```bash
# Deploy to Kubernetes
make deploy

# Check deployment status
kubectl get pods -n cattle-mcp-system
kubectl logs -n cattle-mcp-system -l app=fleet-mcp -f

# Remove deployment
make undeploy
```

## Adding New MCP Tools

To add a new MCP tool:

1. **Define parameter struct** in `internal/tools/tools.go`:

```go
type NewToolParams struct {
    Name      string `json:"name"`
    Namespace string `json:"namespace"`
    // ... other fields
}
```

2. **Implement tool method** in `internal/tools/`:

```go
func (t *Tools) NewTool(ctx context.Context, params NewToolParams) (response.MCPResponse, error) {
    t.logger.Info("Executing NewTool", zap.String("name", params.Name))
    
    // Implementation here
    
    builder := response.NewBuilder()
    // Build response...
    return builder.Build(), nil
}
```

3. **Register tool** in `main.go`:

```go
mcp.AddTool(mcpServer, &mcp.Tool{
    Name: "newTool",
    Description: `Description of what the tool does.
Parameters:
- name: The name parameter
- namespace: The namespace parameter`,
})
```

4. **Add route handler** in `handleRequest`:

```go
case "newTool":
    var params tools.NewToolParams
    if err := parseParams(req.Params, &params); err != nil {
        return nil, err
    }
    return fleetTools.NewTool(ctx, params)
```

5. **Write tests** in `internal/tools/tools_test.go`:

```go
func TestNewTool(t *testing.T) {
    // Test implementation
}
```

## Testing Strategy

### Unit Tests

Focus on individual components:

- Converter: Test GVR mappings and type conversions
- Response: Test response formatting and status extraction
- Tools: Test parameter validation and error handling

### Integration Tests (Future)

Test with fake Kubernetes client:

```go
import (
    "k8s.io/client-go/dynamic/fake"
    "k8s.io/apimachinery/pkg/runtime"
)

func TestToolsIntegration(t *testing.T) {
    // Create fake client
    scheme := runtime.NewScheme()
    client := fake.NewSimpleDynamicClient(scheme)
    
    // Test tools with fake client
}
```

### E2E Tests (Future)

Test with actual Fleet installation in a test cluster.

## Common Issues

### Issue: Import errors

**Solution**: Run `make install-deps` to download all dependencies.

### Issue: Client authentication fails

**Solution**: Ensure R_token and R_url headers are set correctly and the token has proper RBAC permissions.

### Issue: TLS certificate errors

**Solution**: For development, set `INSECURE_SKIP_TLS=true`. For production, ensure certificates are properly configured.

### Issue: Fleet resources not found

**Solution**: Verify Fleet is installed in the cluster and the service account has proper ClusterRole permissions.

## Production Considerations

### Security

1. **RBAC**: Review and restrict ClusterRole permissions in `package/fleet-mcp.yaml`
2. **TLS**: Always use TLS in production (set `INSECURE_SKIP_TLS=false`)
3. **Token validation**: Validate Rancher tokens properly
4. **Audit logging**: Add audit logging for all write operations

### Performance

1. **Resource limits**: Adjust CPU/memory limits based on usage
2. **Replica count**: Increase replicas for high availability
3. **Caching**: Consider caching cluster lookups
4. **Connection pooling**: Implement client connection pooling

### Monitoring

1. **Metrics**: Add Prometheus metrics for tool calls, errors, latency
2. **Logging**: Structured logging with appropriate levels
3. **Health checks**: Implement proper health and readiness endpoints
4. **Distributed tracing**: Add OpenTelemetry tracing

## Next Steps

1. Implement health check endpoint
2. Add metrics collection
3. Write comprehensive integration tests
4. Add rate limiting
5. Implement request timeout handling
6. Add webhook support for GitRepo updates
7. Support for dry-run operations
8. Add validation webhook for resource creation

## Resources

- [Model Context Protocol Documentation](https://modelcontextprotocol.io)
- [Fleet Documentation](https://fleet.rancher.io)
- [Rancher AI MCP Reference](https://github.com/rancher-sandbox/rancher-ai-mcp)
- [Go SDK for MCP](https://github.com/modelcontextprotocol/go-sdk)
