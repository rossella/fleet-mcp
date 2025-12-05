module github.com/rancher/fleet/fleet-mcp

go 1.21

require (
	github.com/modelcontextprotocol/go-sdk v0.1.0
	github.com/rancher/dynamiclistener v0.6.2
	github.com/rancher/fleet/pkg/apis v0.0.0-00010101000000-000000000000
	go.uber.org/zap v1.27.0
	k8s.io/api v0.34.2
	k8s.io/apimachinery v0.34.2
	k8s.io/client-go v0.32.1
	k8s.io/metrics v0.31.2
)

replace github.com/rancher/fleet/pkg/apis => ../pkg/apis
