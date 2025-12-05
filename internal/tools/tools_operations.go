package tools

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/rancher/fleet/fleet-mcp/internal/converter"
	"github.com/rancher/fleet/fleet-mcp/internal/response"
)

// ============================================================================
// Write Operations - Cluster
// ============================================================================

// PauseCluster pauses or unpauses a Cluster
func (t *Tools) PauseCluster(ctx context.Context, params PauseParams) (response.MCPResponse, error) {
	t.logger.Info("Pausing/Unpausing Cluster",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name),
		zap.Bool("paused", params.Paused))

	gvr, err := converter.KindToGVR(converter.KindCluster)
	if err != nil {
		return response.FormatError(err), err
	}

	// Get existing resource
	existing, err := t.client.Get(ctx, gvr, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	// Update spec
	spec, found, _ := existing.Object["spec"].(map[string]interface{})
	if !found {
		spec = make(map[string]interface{})
		existing.Object["spec"] = spec
	}
	spec["paused"] = params.Paused

	updated, err := t.client.Update(ctx, gvr, params.Namespace, existing)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	action := "paused"
	if !params.Paused {
		action = "unpaused"
	}
	builder.AddText(fmt.Sprintf("Successfully %s Cluster %s/%s", action, params.Namespace, params.Name))
	if err := builder.AddResource(updated, converter.KindCluster); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// ============================================================================
// Write Operations - ClusterGroup
// ============================================================================

// CreateClusterGroup creates a new ClusterGroup
func (t *Tools) CreateClusterGroup(ctx context.Context, params CreateClusterGroupParams) (response.MCPResponse, error) {
	t.logger.Info("Creating ClusterGroup",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindClusterGroup)
	if err != nil {
		return response.FormatError(err), err
	}

	obj := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "fleet.cattle.io/v1alpha1",
			"kind":       "ClusterGroup",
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
	builder.AddText(fmt.Sprintf("Successfully created ClusterGroup %s/%s", params.Namespace, params.Name))
	if err := builder.AddResource(created, converter.KindClusterGroup); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// DeleteClusterGroup deletes a ClusterGroup
func (t *Tools) DeleteClusterGroup(ctx context.Context, params DeleteParams) (response.MCPResponse, error) {
	t.logger.Info("Deleting ClusterGroup",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindClusterGroup)
	if err != nil {
		return response.FormatError(err), err
	}

	err = t.client.Delete(ctx, gvr, params.Namespace, params.Name, metav1.DeleteOptions{})
	if err != nil {
		return response.FormatError(err), err
	}

	return response.FormatSuccess(fmt.Sprintf("Successfully deleted ClusterGroup %s/%s", params.Namespace, params.Name)), nil
}

// ============================================================================
// Write Operations - Bundle
// ============================================================================

// UpdateBundleTargetParams parameters for updating bundle targets
type UpdateBundleTargetParams struct {
	BundleName string                   `json:"bundleName"`
	Namespace  string                   `json:"namespace"`
	Targets    []map[string]interface{} `json:"targets"`
}

// UpdateBundleTarget updates the targets for a Bundle
func (t *Tools) UpdateBundleTarget(ctx context.Context, params UpdateBundleTargetParams) (response.MCPResponse, error) {
	t.logger.Info("Updating Bundle targets",
		zap.String("namespace", params.Namespace),
		zap.String("bundleName", params.BundleName))

	gvr, err := converter.KindToGVR(converter.KindBundle)
	if err != nil {
		return response.FormatError(err), err
	}

	// Get existing resource
	existing, err := t.client.Get(ctx, gvr, params.Namespace, params.BundleName)
	if err != nil {
		return response.FormatError(err), err
	}

	// Update spec targets
	spec, found, _ := existing.Object["spec"].(map[string]interface{})
	if !found {
		spec = make(map[string]interface{})
		existing.Object["spec"] = spec
	}
	spec["targets"] = params.Targets

	updated, err := t.client.Update(ctx, gvr, params.Namespace, existing)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("Successfully updated targets for Bundle %s/%s", params.Namespace, params.BundleName))
	if err := builder.AddResource(updated, converter.KindBundle); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// ============================================================================
// Diagnostic Operations
// ============================================================================

// GetGitRepoEvents gets events for a GitRepo
func (t *Tools) GetGitRepoEvents(ctx context.Context, params GetParams) (response.MCPResponse, error) {
	t.logger.Info("Getting GitRepo events",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	events, err := t.client.GetEvents(ctx, params.Namespace, params.Name, "GitRepo")
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("Events for GitRepo %s/%s:", params.Namespace, params.Name))

	if len(events) == 0 {
		builder.AddText("No events found")
	} else {
		for _, event := range events {
			reason, _, _ := unstructured.NestedString(event.Object, "reason")
			message, _, _ := unstructured.NestedString(event.Object, "message")
			eventType, _, _ := unstructured.NestedString(event.Object, "type")
			lastTimestamp, _, _ := unstructured.NestedString(event.Object, "lastTimestamp")

			builder.AddText(fmt.Sprintf("  [%s] %s: %s (%s)", lastTimestamp, eventType, reason, message))
		}
	}

	// Add events to UI context
	builder.uiContext = append(builder.uiContext, map[string]interface{}{
		"events": events,
	})

	return builder.Build(), nil
}

// GetBundleDeploymentDetailsParams parameters for getting bundle deployment details
type GetBundleDeploymentDetailsParams struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

// GetBundleDeploymentDetails gets detailed troubleshooting info for a BundleDeployment
func (t *Tools) GetBundleDeploymentDetails(ctx context.Context, params GetBundleDeploymentDetailsParams) (response.MCPResponse, error) {
	t.logger.Info("Getting BundleDeployment details",
		zap.String("namespace", params.Namespace),
		zap.String("name", params.Name))

	gvr, err := converter.KindToGVR(converter.KindBundleDeployment)
	if err != nil {
		return response.FormatError(err), err
	}

	// BundleDeployments are cluster-scoped, namespace is typically empty
	obj, err := t.client.Get(ctx, gvr, params.Namespace, params.Name)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("BundleDeployment %s details:", params.Name))

	// Extract status details
	status, found, _ := obj.Object["status"].(map[string]interface{})
	if found {
		// Conditions
		if conditions, ok := status["conditions"].([]interface{}); ok && len(conditions) > 0 {
			builder.AddText("\nConditions:")
			for _, c := range conditions {
				if cond, ok := c.(map[string]interface{}); ok {
					condType := cond["type"]
					condStatus := cond["status"]
					message := cond["message"]
					reason := cond["reason"]
					builder.AddText(fmt.Sprintf("  - %s: %s (Reason: %s, Message: %s)", condType, condStatus, reason, message))
				}
			}
		}

		// Display state
		if display, ok := status["display"].(map[string]interface{}); ok {
			if state, ok := display["state"].(string); ok {
				builder.AddText(fmt.Sprintf("\nDisplay State: %s", state))
			}
			if message, ok := display["message"].(string); ok {
				builder.AddText(fmt.Sprintf("Message: %s", message))
			}
		}

		// Release info
		if release, ok := status["release"].(string); ok {
			builder.AddText(fmt.Sprintf("\nHelm Release: %s", release))
		}

		// Resources
		if resources, ok := status["resources"].([]interface{}); ok && len(resources) > 0 {
			builder.AddText(fmt.Sprintf("\nManaged Resources: %d", len(resources)))
			for i, r := range resources {
				if resource, ok := r.(map[string]interface{}); ok {
					kind := resource["kind"]
					name := resource["name"]
					namespace := resource["namespace"]
					state := resource["state"]
					builder.AddText(fmt.Sprintf("  %d. %s %s/%s (State: %s)", i+1, kind, namespace, name, state))
				}
			}
		}

		// Modified resources
		if modified, ok := status["modifiedStatus"].([]interface{}); ok && len(modified) > 0 {
			builder.AddText(fmt.Sprintf("\nModified Resources: %d", len(modified)))
			for _, m := range modified {
				if mod, ok := m.(map[string]interface{}); ok {
					kind := mod["kind"]
					name := mod["name"]
					namespace := mod["namespace"]
					patch := mod["patch"]
					builder.AddText(fmt.Sprintf("  - %s %s/%s (Modified: %v)", kind, namespace, name, patch))
				}
			}
		}

		// Non-ready resources
		if nonReady, ok := status["nonReadyStatus"].([]interface{}); ok && len(nonReady) > 0 {
			builder.AddText(fmt.Sprintf("\nNon-Ready Resources: %d", len(nonReady)))
			for _, nr := range nonReady {
				if nonReadyRes, ok := nr.(map[string]interface{}); ok {
					kind := nonReadyRes["kind"]
					name := nonReadyRes["name"]
					namespace := nonReadyRes["namespace"]
					summary := nonReadyRes["summary"]
					builder.AddText(fmt.Sprintf("  - %s %s/%s (Summary: %v)", kind, namespace, name, summary))
				}
			}
		}
	}

	if err := builder.AddResource(obj, converter.KindBundleDeployment); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}

// GetFleetAgentStatusParams parameters for getting fleet agent status
type GetFleetAgentStatusParams struct {
	ClusterName string `json:"clusterName"`
	Namespace   string `json:"namespace"`
}

// GetFleetAgentStatus checks Fleet agent health in a cluster
func (t *Tools) GetFleetAgentStatus(ctx context.Context, params GetFleetAgentStatusParams) (response.MCPResponse, error) {
	t.logger.Info("Getting Fleet agent status",
		zap.String("namespace", params.Namespace),
		zap.String("clusterName", params.ClusterName))

	// Get Cluster resource
	clusterGVR, err := converter.KindToGVR(converter.KindCluster)
	if err != nil {
		return response.FormatError(err), err
	}

	cluster, err := t.client.Get(ctx, clusterGVR, params.Namespace, params.ClusterName)
	if err != nil {
		return response.FormatError(err), err
	}

	builder := response.NewBuilder()
	builder.AddText(fmt.Sprintf("Fleet agent status for cluster %s:", params.ClusterName))

	// Extract agent status from cluster
	status, found, _ := cluster.Object["status"].(map[string]interface{})
	if found {
		if agent, ok := status["agent"].(map[string]interface{}); ok {
			if lastSeen, ok := agent["lastSeen"].(string); ok {
				builder.AddText(fmt.Sprintf("  Last Seen: %s", lastSeen))
			}
			if namespace, ok := agent["namespace"].(string); ok {
				builder.AddText(fmt.Sprintf("  Agent Namespace: %s", namespace))
			}
		}

		// Check conditions
		if conditions, ok := status["conditions"].([]interface{}); ok && len(conditions) > 0 {
			builder.AddText("\n  Conditions:")
			for _, c := range conditions {
				if cond, ok := c.(map[string]interface{}); ok {
					condType := cond["type"]
					condStatus := cond["status"]
					message := cond["message"]
					builder.AddText(fmt.Sprintf("    - %s: %s (%s)", condType, condStatus, message))
				}
			}
		}

		// Summary
		if summary, ok := status["summary"].(map[string]interface{}); ok {
			ready, _ := summary["ready"].(int64)
			desiredReady, _ := summary["desiredReady"].(int64)
			builder.AddText(fmt.Sprintf("\n  Bundle Summary: %d/%d ready", ready, desiredReady))
		}
	}

	if err := builder.AddResource(cluster, converter.KindCluster); err != nil {
		return response.FormatError(err), err
	}

	return builder.Build(), nil
}
