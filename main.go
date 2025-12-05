package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rancher/dynamiclistener"
	"go.uber.org/zap"

	"github.com/rancher/fleet/fleet-mcp/internal/client"
	"github.com/rancher/fleet/fleet-mcp/internal/tools"
)

const (
	defaultPort = "8080"
	defaultHost = "0.0.0.0"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting Fleet MCP Server")

	// Create MCP server
	mcpServer := mcp.NewMCPServer(
		"Fleet MCP Server",
		"1.0.0",
		mcp.WithResourceCapabilities(false, false),
		mcp.WithPromptCapabilities(false),
	)

	logger.Info("MCP server created", zap.String("name", "Fleet MCP Server"))

	// Create request handler
	handler := &RequestHandler{
		logger: logger,
	}

	// Register all Fleet tools
	registerTools(mcpServer, logger)

	// Setup HTTP handler with SSE streaming support
	httpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Received request",
			zap.String("method", r.Method),
			zap.String("path", r.Path),
			zap.String("remoteAddr", r.RemoteAddr))

		// Extract Rancher credentials from headers
		token := r.Header.Get("R_token")
		rancherURL := r.Header.Get("R_url")

		if token == "" || rancherURL == "" {
			logger.Error("Missing Rancher credentials",
				zap.Bool("hasToken", token != ""),
				zap.Bool("hasURL", rancherURL != ""))
			http.Error(w, "Missing R_token or R_url header", http.StatusUnauthorized)
			return
		}

		// Create K8s client with Rancher token
		k8sClient, err := client.NewClientFromToken(token, rancherURL, logger)
		if err != nil {
			logger.Error("Failed to create K8s client", zap.Error(err))
			http.Error(w, fmt.Sprintf("Failed to create K8s client: %v", err), http.StatusInternalServerError)
			return
		}

		// Store client in handler
		handler.client = k8sClient

		// Handle MCP request
		mcp.HandleHTTPRequest(mcpServer, w, r, handler.handleRequest)
	})

	// Get port from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	host := os.Getenv("HOST")
	if host == "" {
		host = defaultHost
	}

	addr := fmt.Sprintf("%s:%s", host, port)

	// Setup TLS if configured
	if shouldUseTLS() {
		logger.Info("Starting server with TLS", zap.String("addr", addr))
		if err := startWithTLS(addr, httpHandler, logger); err != nil {
			logger.Fatal("Failed to start server with TLS", zap.Error(err))
		}
	} else {
		logger.Info("Starting server without TLS", zap.String("addr", addr))
		if err := http.ListenAndServe(addr, httpHandler); err != nil {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}
}

// RequestHandler handles MCP requests with K8s client
type RequestHandler struct {
	client *client.Client
	logger *zap.Logger
}

// handleRequest processes incoming MCP tool calls
func (h *RequestHandler) handleRequest(ctx context.Context, req mcp.Request) (interface{}, error) {
	h.logger.Info("Handling MCP request",
		zap.String("method", req.Method),
		zap.Any("params", req.Params))

	// Create tools instance with client
	fleetTools := tools.NewTools(h.client, h.logger)

	// Route to appropriate tool handler
	switch req.Method {
	// Read Operations - GitRepo
	case "listGitRepos":
		var params tools.ListParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.ListGitRepos(ctx, params)

	case "getGitRepo":
		var params tools.GetParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.GetGitRepo(ctx, params)

	case "getGitRepoStatus":
		var params tools.GetParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.GetGitRepoStatus(ctx, params)

	case "inspectGitRepo":
		var params tools.GetParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.InspectGitRepo(ctx, params)

	// Read Operations - Bundle
	case "listBundles":
		var params tools.ListBundlesParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.ListBundles(ctx, params)

	case "getBundle":
		var params tools.GetParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.GetBundle(ctx, params)

	case "getBundleDeployments":
		var params tools.GetBundleDeploymentsParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.GetBundleDeployments(ctx, params)

	// Read Operations - Cluster
	case "listClusters":
		var params tools.ListParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.ListClusters(ctx, params)

	case "getCluster":
		var params tools.GetParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.GetCluster(ctx, params)

	// Read Operations - ClusterGroup
	case "listClusterGroups":
		var params tools.ListParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.ListClusterGroups(ctx, params)

	case "getClusterGroup":
		var params tools.GetParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.GetClusterGroup(ctx, params)

	// Write Operations - GitRepo
	case "createGitRepo":
		var params tools.CreateGitRepoParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.CreateGitRepo(ctx, params)

	case "updateGitRepo":
		var params tools.UpdateGitRepoParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.UpdateGitRepo(ctx, params)

	case "patchGitRepo":
		var params tools.PatchParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.PatchGitRepo(ctx, params)

	case "deleteGitRepo":
		var params tools.DeleteParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.DeleteGitRepo(ctx, params)

	case "pauseGitRepo":
		var params tools.PauseParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.PauseGitRepo(ctx, params)

	case "forceSyncGitRepo":
		var params tools.GetParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.ForceSyncGitRepo(ctx, params)

	// Write Operations - Cluster
	case "pauseCluster":
		var params tools.PauseParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.PauseCluster(ctx, params)

	// Write Operations - ClusterGroup
	case "createClusterGroup":
		var params tools.CreateClusterGroupParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.CreateClusterGroup(ctx, params)

	case "deleteClusterGroup":
		var params tools.DeleteParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.DeleteClusterGroup(ctx, params)

	// Write Operations - Bundle
	case "updateBundleTarget":
		var params tools.UpdateBundleTargetParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.UpdateBundleTarget(ctx, params)

	// Diagnostic Operations
	case "getGitRepoEvents":
		var params tools.GetParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.GetGitRepoEvents(ctx, params)

	case "getBundleDeploymentDetails":
		var params tools.GetBundleDeploymentDetailsParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.GetBundleDeploymentDetails(ctx, params)

	case "getFleetAgentStatus":
		var params tools.GetFleetAgentStatusParams
		if err := parseParams(req.Params, &params); err != nil {
			return nil, err
		}
		return fleetTools.GetFleetAgentStatus(ctx, params)

	default:
		return nil, fmt.Errorf("unknown method: %s", req.Method)
	}
}

// parseParams unmarshals request parameters into the target struct
func parseParams(params interface{}, target interface{}) error {
	data, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("failed to marshal params: %w", err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("failed to unmarshal params: %w", err)
	}

	return nil
}

// registerTools registers all Fleet MCP tools
func registerTools(mcpServer *mcp.MCPServer, logger *zap.Logger) {
	logger.Info("Registering Fleet MCP tools")

	// Read Operations - GitRepo
	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "listGitRepos",
		Description: `Lists Fleet GitRepo resources in a namespace.
Parameters:
- namespace (optional): The namespace to list GitRepos from
- labelSelector (optional): Label selector to filter GitRepos`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "getGitRepo",
		Description: `Gets a specific Fleet GitRepo resource.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace of the GitRepo`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "getGitRepoStatus",
		Description: `Gets the deployment status of a Fleet GitRepo.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace of the GitRepo`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "inspectGitRepo",
		Description: `Performs deep inspection of a GitRepo including all related Bundles and BundleDeployments.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace of the GitRepo`,
	})

	// Read Operations - Bundle
	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "listBundles",
		Description: `Lists Fleet Bundle resources.
Parameters:
- namespace (optional): The namespace to list Bundles from
- gitrepoName (optional): Filter Bundles by GitRepo name
- labelSelector (optional): Label selector to filter Bundles`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "getBundle",
		Description: `Gets a specific Fleet Bundle resource.
Parameters:
- name: The name of the Bundle
- namespace: The namespace of the Bundle`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "getBundleDeployments",
		Description: `Lists BundleDeployments for a specific Bundle.
Parameters:
- bundleName: The name of the Bundle
- namespace: The namespace of the Bundle`,
	})

	// Read Operations - Cluster
	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "listClusters",
		Description: `Lists Fleet managed clusters.
Parameters:
- namespace (optional): The namespace to list Clusters from
- labelSelector (optional): Label selector to filter Clusters`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "getCluster",
		Description: `Gets a specific Fleet Cluster resource.
Parameters:
- name: The name of the Cluster
- namespace: The namespace of the Cluster`,
	})

	// Read Operations - ClusterGroup
	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "listClusterGroups",
		Description: `Lists Fleet ClusterGroups.
Parameters:
- namespace (optional): The namespace to list ClusterGroups from
- labelSelector (optional): Label selector to filter ClusterGroups`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "getClusterGroup",
		Description: `Gets a specific Fleet ClusterGroup resource.
Parameters:
- name: The name of the ClusterGroup
- namespace: The namespace of the ClusterGroup`,
	})

	// Write Operations - GitRepo
	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "createGitRepo",
		Description: `Creates a new Fleet GitRepo resource.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace for the GitRepo
- spec: The GitRepo spec (repo, branch, paths, targets, etc.)`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "updateGitRepo",
		Description: `Updates an existing Fleet GitRepo resource.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace of the GitRepo
- spec: The updated GitRepo spec`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "patchGitRepo",
		Description: `Patches a Fleet GitRepo using JSON merge patch.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace of the GitRepo
- patch: The patch to apply (JSON merge patch format)`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "deleteGitRepo",
		Description: `Deletes a Fleet GitRepo resource.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace of the GitRepo`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "pauseGitRepo",
		Description: `Pauses or unpauses a Fleet GitRepo.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace of the GitRepo
- paused: true to pause, false to unpause`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "forceSyncGitRepo",
		Description: `Forces redeployment of a Fleet GitRepo by incrementing forceSyncGeneration.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace of the GitRepo`,
	})

	// Write Operations - Cluster
	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "pauseCluster",
		Description: `Pauses or unpauses a Fleet Cluster (stops BundleDeployment updates).
Parameters:
- name: The name of the Cluster
- namespace: The namespace of the Cluster
- paused: true to pause, false to unpause`,
	})

	// Write Operations - ClusterGroup
	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "createClusterGroup",
		Description: `Creates a new Fleet ClusterGroup resource.
Parameters:
- name: The name of the ClusterGroup
- namespace: The namespace for the ClusterGroup
- spec: The ClusterGroup spec (selector, etc.)`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "deleteClusterGroup",
		Description: `Deletes a Fleet ClusterGroup resource.
Parameters:
- name: The name of the ClusterGroup
- namespace: The namespace of the ClusterGroup`,
	})

	// Write Operations - Bundle
	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "updateBundleTarget",
		Description: `Updates the target clusters for a Fleet Bundle.
Parameters:
- bundleName: The name of the Bundle
- namespace: The namespace of the Bundle
- targets: Array of target specifications`,
	})

	// Diagnostic Operations
	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "getGitRepoEvents",
		Description: `Gets Kubernetes events for a Fleet GitRepo.
Parameters:
- name: The name of the GitRepo
- namespace: The namespace of the GitRepo`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "getBundleDeploymentDetails",
		Description: `Gets detailed troubleshooting information for a BundleDeployment.
Parameters:
- name: The name of the BundleDeployment
- namespace: The namespace of the BundleDeployment (usually empty for cluster-scoped)`,
	})

	mcp.AddTool(mcpServer, &mcp.Tool{
		Name: "getFleetAgentStatus",
		Description: `Checks Fleet agent health and status in a downstream cluster.
Parameters:
- clusterName: The name of the Fleet Cluster
- namespace: The namespace of the Fleet Cluster`,
	})

	logger.Info("All Fleet MCP tools registered successfully")
}

// shouldUseTLS checks if TLS should be enabled
func shouldUseTLS() bool {
	insecure := os.Getenv("INSECURE_SKIP_TLS")
	return insecure != "true"
}

// startWithTLS starts the server with TLS using dynamiclistener
func startWithTLS(addr string, handler http.Handler, logger *zap.Logger) error {
	// TLS certificate configuration
	tlsSecretName := os.Getenv("TLS_SECRET_NAME")
	if tlsSecretName == "" {
		tlsSecretName = "cattle-mcp-tls"
	}

	tlsCASecretName := os.Getenv("TLS_CA_SECRET_NAME")
	if tlsCASecretName == "" {
		tlsCASecretName = "cattle-mcp-ca"
	}

	logger.Info("TLS configuration",
		zap.String("tlsSecret", tlsSecretName),
		zap.String("caSecret", tlsCASecretName))

	// Create server with TLS
	server := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Use dynamiclistener for TLS certificate management
	return dynamiclistener.ListenAndServe(server, &dynamiclistener.Config{
		TLSConfig: dynamiclistener.TLSConfig{
			// Certificate and CA configuration would go here
			// This is a simplified version - actual implementation would
			// need to load certificates from Kubernetes secrets
		},
	})
}
