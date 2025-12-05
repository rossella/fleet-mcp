package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"

	"github.com/rancher/fleet/fleet-mcp/internal/client"
	"github.com/rancher/fleet/fleet-mcp/internal/converter"
	"github.com/rancher/fleet/fleet-mcp/internal/response"
)

// Tools encapsulates all MCP tool operations for Fleet
type Tools struct {
	client *client.Client
	logger *zap.Logger
}

// NewTools creates a new Tools instance
func NewTools(c *client.Client, logger *zap.Logger) *Tools {
	return &Tools{
		client: c,
		logger: logger,
	}
}

// ============================================================================
// Parameter structs for tools
// ============================================================================

// ListParams parameters for listing resources
type ListParams struct {
	Namespace     string `json:"namespace,omitempty"`
	LabelSelector string `json:"labelSelector,omitempty"`
}

// GetParams parameters for getting a specific resource
type GetParams struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
}

// CreateGitRepoParams parameters for creating a GitRepo
type CreateGitRepoParams struct {
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace"`
	Spec      map[string]interface{} `json:"spec"`
}

// UpdateGitRepoParams parameters for updating a GitRepo
type UpdateGitRepoParams struct {
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace"`
	Spec      map[string]interface{} `json:"spec"`
}

// PatchParams parameters for patching a resource
type PatchParams struct {
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace,omitempty"`
	Patch     map[string]interface{} `json:"patch"`
}

// DeleteParams parameters for deleting a resource
type DeleteParams struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
}

// PauseParams parameters for pausing/unpausing a resource
type PauseParams struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Paused    bool   `json:"paused"`
}

// GetBundleDeploymentsParams parameters for getting bundle deployments
type GetBundleDeploymentsParams struct {
	BundleName string `json:"bundleName"`
	Namespace  string `json:"namespace"`
}

// ListBundlesParams parameters for listing bundles
type ListBundlesParams struct {
	Namespace     string `json:"namespace,omitempty"`
	GitRepoName   string `json:"gitrepoName,omitempty"`
	LabelSelector string `json:"labelSelector,omitempty"`
}

// CreateClusterGroupParams parameters for creating a ClusterGroup
type CreateClusterGroupParams struct {
	Name      string                 `json:"name"`
	Namespace string                 `json:"namespace"`
	Spec      map[string]interface{} `json:"spec"`
}

// ============================================================================
// Read Operations - GitRepo
// ============================================================================

// ListGitRepos lists all GitRepos in a namespace
func (t *Tools) ListGitRepos(ctx context.Context, params ListParams) (response.MCPResponse, error) {
	t.logger.Info("Listing GitRepos", zap.String("namespace", params.Namespace))

	gvr, err := converter.KindToGVR(converter.KindGitRepo)
	if err != nil {
		return response.FormatError(err), err
	}

	objects, err := t.client.List(ctx, gvr, params.Namespace, metav1.ListOptions{
		LabelSelector: params.LabelSelector,
	})
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	if err := builder.AddResources(objects, converter.KindGitRepo); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// GetGitRepo gets a specific GitRepo
func (t *Tools) GetGitRepo(ctx context.Context, params GetParams) (response.MCPResponse, error) {
	t.logger.Info("Getting GitRepo",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindGitRepo)
	if err != nil {
		return response.FormatError(err), err
	}

	obj, err := t.client.Get(ctx, gvr, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	if err := builder.AddResource(obj, converter.KindGitRepo); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// GetGitRepoStatus gets the status of a GitRepo
func (t *Tools) GetGitRepoStatus(ctx context.Context, params GetParams) (response.MCPResponse, error) {
	t.logger.Info("Getting GitRepo status",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindGitRepo)
	if err != nil {
		return response.FormatError(err), err
	}

	obj, err := t.client.Get(ctx, gvr, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("GitRepo %s/%s status:", params.Namespace, params.Name))

	// Extract and format status information
	status, found, _ := obj.Object["status"].(map[string]interface{})
	if !found {
		builder.AddText("No status available yet")
	} else {
		if commit, ok := status["commit"].(string); ok {
			builder.AddText(fmt.Sprintf("  Commit: %s", commit))
		}
		if summary, ok := status["summary"].(string); ok {
			builder.AddText(fmt.Sprintf("  Summary: %s", summary))
		}

		// Add conditions
		if conditions, ok := status["conditions"].([]interface{}); ok && len(conditions) > 0 {
			builder.AddText("  Conditions:")
			for _, c := range conditions {
				if cond, ok := c.(map[string]interface{}); ok {
					condType := cond["type"]
					condStatus := cond["status"]
					message := cond["message"]
					builder.AddText(fmt.Sprintf("    - %s: %s (%s)", condType, condStatus, message))
				}
			}
		}
	}

	if err := builder.AddResource(obj, converter.KindGitRepo); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// InspectGitRepo performs deep inspection of a GitRepo with related resources
func (t *Tools) InspectGitRepo(ctx context.Context, params GetParams) (response.MCPResponse, error) {
	t.logger.Info("Inspecting GitRepo",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("Inspecting GitRepo %s/%s", params.Namespace, params.Name))

	// Get GitRepo
	gitrepoGVR, err := converter.KindToGVR(converter.KindGitRepo)
	if err != nil {
		return response.FormatError(err), err
	}

	gitrepo, err := t.client.Get(ctx, gitrepoGVR, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	if err := builder.AddResource(gitrepo, converter.KindGitRepo); err != nil {
		return response.FormatError(err), err
	}

	// Get associated Bundles
	bundleGVR, err := converter.KindToGVR(converter.KindBundle)
	if err != nil {
		return response.FormatError(err), err
	}

	bundles, err := t.client.ListBundlesForGitRepo(ctx, params.Namespace, params.Name, bundleGVR)
	if err != nil {
		t.logger.Warn("Failed to list bundles for GitRepo", zap.Error(err))
	} else {
		builder.AddText(fmt.Sprintf("\nAssociated Bundles: %d", len(bundles)))
		if err := builder.AddResources(bundles, converter.KindBundle); err != nil {
			return response.FormatError(err), err
		}

		// For each bundle, get BundleDeployments
		bundleDeploymentGVR, err := converter.KindToGVR(converter.KindBundleDeployment)
		if err == nil {
			allDeployments := []unstructured.Unstructured{}
			for _, bundle := range bundles {
				deployments, err := t.client.ListBundleDeploymentsForBundle(ctx, params.Namespace, bundle.GetName(), bundleDeploymentGVR)
				if err == nil {
					allDeployments = append(allDeployments, deployments...)
				}
			}
			if len(allDeployments) > 0 {
				builder.AddText(fmt.Sprintf("\nTotal BundleDeployments: %d", len(allDeployments)))
				if err := builder.AddResources(allDeployments, converter.KindBundleDeployment); err != nil {
					return response.FormatError(err), err
				}
			}
		}
	}

	return builder.Build(), nil
}

// ============================================================================
// Read Operations - Bundle
// ============================================================================

// ListBundles lists Bundles in a namespace
func (t *Tools) ListBundles(ctx context.Context, params ListBundlesParams) (response.MCPResponse, error) {
	t.logger.Info("Listing Bundles", zap.String("namespace", params.Namespace))

	gvr, err := converter.KindToGVR(converter.KindBundle)
	if err != nil {
		return response.FormatError(err), err
	}

	var objects []unstructured.Unstructured

	if params.GitRepoName != "" {
		// List bundles for a specific GitRepo
		objects, err = t.client.ListBundlesForGitRepo(ctx, params.Namespace, params.GitRepoName, gvr)
	} else {
		// List all bundles
		objects, err = t.client.List(ctx, gvr, params.Namespace, metav1.ListOptions{
			LabelSelector: params.LabelSelector,
		})
	}

	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	if err := builder.AddResources(objects, converter.KindBundle); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// GetBundle gets a specific Bundle
func (t *Tools) GetBundle(ctx context.Context, params GetParams) (response.MCPResponse, error) {
	t.logger.Info("Getting Bundle",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindBundle)
	if err != nil {
		return response.FormatError(err), err
	}

	obj, err := t.client.Get(ctx, gvr, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	if err := builder.AddResource(obj, converter.KindBundle); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// GetBundleDeployments lists BundleDeployments for a Bundle
func (t *Tools) GetBundleDeployments(ctx context.Context, params GetBundleDeploymentsParams) (response.MCPResponse, error) {
	t.logger.Info("Getting BundleDeployments",
		zap.String("namespace", params.Namespace),
		zap.String("bundleName", params.BundleName))

	gvr, err := converter.KindToGVR(converter.KindBundleDeployment)
	if err != nil {
		return response.FormatError(err), err
	}

	objects, err := t.client.ListBundleDeploymentsForBundle(ctx, params.Namespace, params.BundleName, gvr)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	if err := builder.AddResources(objects, converter.KindBundleDeployment); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// ============================================================================
// Read Operations - Cluster
// ============================================================================

// ListClusters lists Fleet clusters
func (t *Tools) ListClusters(ctx context.Context, params ListParams) (response.MCPResponse, error) {
	t.logger.Info("Listing Clusters", zap.String("namespace", params.Namespace))

	gvr, err := converter.KindToGVR(converter.KindCluster)
	if err != nil {
		return response.FormatError(err), err
	}

	objects, err := t.client.List(ctx, gvr, params.Namespace, metav1.ListOptions{
		LabelSelector: params.LabelSelector,
	})
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	if err := builder.AddResources(objects, converter.KindCluster); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// GetCluster gets a specific Cluster
func (t *Tools) GetCluster(ctx context.Context, params GetParams) (response.MCPResponse, error) {
	t.logger.Info("Getting Cluster",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindCluster)
	if err != nil {
		return response.FormatError(err), err
	}

	obj, err := t.client.Get(ctx, gvr, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	if err := builder.AddResource(obj, converter.KindCluster); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// ============================================================================
// Read Operations - ClusterGroup
// ============================================================================

// ListClusterGroups lists ClusterGroups
func (t *Tools) ListClusterGroups(ctx context.Context, params ListParams) (response.MCPResponse, error) {
	t.logger.Info("Listing ClusterGroups", zap.String("namespace", params.Namespace))

	gvr, err := converter.KindToGVR(converter.KindClusterGroup)
	if err != nil {
		return response.FormatError(err), err
	}

	objects, err := t.client.List(ctx, gvr, params.Namespace, metav1.ListOptions{
		LabelSelector: params.LabelSelector,
	})
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	if err := builder.AddResources(objects, converter.KindClusterGroup); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// GetClusterGroup gets a specific ClusterGroup
func (t *Tools) GetClusterGroup(ctx context.Context, params GetParams) (response.MCPResponse, error) {
	t.logger.Info("Getting ClusterGroup",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindClusterGroup)
	if err != nil {
		return response.FormatError(err), err
	}

	obj, err := t.client.Get(ctx, gvr, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	if err := builder.AddResource(obj, converter.KindClusterGroup); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// ============================================================================
// Write Operations - GitRepo
// ============================================================================

// CreateGitRepo creates a new GitRepo
func (t *Tools) CreateGitRepo(ctx context.Context, params CreateGitRepoParams) (response.MCPResponse, error) {
	t.logger.Info("Creating GitRepo",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindGitRepo)
	if err != nil {
		return response.FormatError(err), err
	}

	obj := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "fleet.cattle.io/v1alpha1",
			"kind":       "GitRepo",
			"metadata": map[string]interface{}{
				"name":      params.Name,
				"namespace": params.Namespace,
			},
			"spec": params.Spec,
		},
	}

	created, err := t.client.Create(ctx, gvr, params.Namespace, obj)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("Successfully created GitRepo %s/%s", params.Namespace, params.Name))
	if err := builder.AddResource(created, converter.KindGitRepo); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// UpdateGitRepo updates a GitRepo
func (t *Tools) UpdateGitRepo(ctx context.Context, params UpdateGitRepoParams) (response.MCPResponse, error) {
	t.logger.Info("Updating GitRepo",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindGitRepo)
	if err != nil {
		return response.FormatError(err), err
	}

	// Get existing resource
	existing, err := t.client.Get(ctx, gvr, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	// Update spec
	existing.Object["spec"] = params.Spec

	updated, err := t.client.Update(ctx, gvr, params.Namespace, existing)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("Successfully updated GitRepo %s/%s", params.Namespace, params.Name))
	if err := builder.AddResource(updated, converter.KindGitRepo); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// PatchGitRepo patches a GitRepo using JSON patch
func (t *Tools) PatchGitRepo(ctx context.Context, params PatchParams) (response.MCPResponse, error) {
	t.logger.Info("Patching GitRepo",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindGitRepo)
	if err != nil {
		return response.FormatError(err), err
	}

	patchData, err := json.Marshal(params.Patch)
	if err != nil {
		return response.FormatError(fmt.Errorf("failed to marshal patch: %w", err)), err
	}

	patched, err := t.client.Patch(ctx, gvr, params.Namespace, params.Name, patchData, types.MergePatchType)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("Successfully patched GitRepo %s/%s", params.Namespace, params.Name))
	if err := builder.AddResource(patched, converter.KindGitRepo); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// DeleteGitRepo deletes a GitRepo
func (t *Tools) DeleteGitRepo(ctx context.Context, params DeleteParams) (response.MCPResponse, error) {
	t.logger.Info("Deleting GitRepo",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindGitRepo)
	if err != nil {
		return response.FormatError(err), err
	}

	err = t.client.Delete(ctx, gvr, params.Namespace, params.Name, metav1.DeleteOptions{})
	if err != nil {
		return response.FormatError(err), err
	}

	return response.FormatSuccess(fmt.Sprintf("Successfully deleted GitRepo %s/%s", params.Namespace, params.Name)), nil
}

// PauseGitRepo pauses or unpauses a GitRepo
func (t *Tools) PauseGitRepo(ctx context.Context, params PauseParams) (response.MCPResponse, error) {
	t.logger.Info("Pausing/Unpausing GitRepo",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name),
		zap.Bool("paused", params.Paused))

	patch := map[string]interface{}{
		"spec": map[string]interface{}{
			"paused": params.Paused,
		},
	}

	return t.PatchGitRepo(ctx, PatchParams{
		Name:      params.Name,
		Namespace: params.Namespace,
		Patch:     patch,
	})
}

// ForceSyncGitRepo forces redeployment of a GitRepo
func (t *Tools) ForceSyncGitRepo(ctx context.Context, params GetParams) (response.MCPResponse, error) {
	t.logger.Info("Force syncing GitRepo",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindGitRepo)
	if err != nil {
		return response.FormatError(err), err
	}

	// Get current resource
	existing, err := t.client.Get(ctx, gvr, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	// Increment forceSyncGeneration
	spec, found, _ := existing.Object["spec"].(map[string]interface{})
	if !found {
		spec = make(map[string]interface{})
		existing.Object["spec"] = spec
	}

	currentGen, _ := spec["forceSyncGeneration"].(int64)
	spec["forceSyncGeneration"] = currentGen + 1

	updated, err := t.client.Update(ctx, gvr, params.Namespace, existing)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("Successfully triggered force sync for GitRepo %s/%s", params.Namespace, params.Name))
	if err := builder.AddResource(updated, converter.KindGitRepo); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// Continuing in next part...
