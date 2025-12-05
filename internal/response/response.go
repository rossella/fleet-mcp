package response

import (
	"encoding/json"
	"fmt"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/rancher/fleet/fleet-mcp/internal/converter"
)

// MCPResponse represents the standardized response format for MCP tools
type MCPResponse struct {
	LLM       []string                 `json:"llm"`       // Human-readable text for LLM
	UIContext []map[string]interface{} `json:"uiContext"` // Structured data for UI
}

// Builder helps construct MCP responses
type Builder struct {
	llmParts  []string
	uiContext []map[string]interface{}
}

// NewBuilder creates a new response builder
func NewBuilder() *Builder {
	return &Builder{
		llmParts:  []string{},
		uiContext: []map[string]interface{}{},
	}
}

// AddText adds human-readable text to the LLM response
func (b *Builder) AddText(text string) *Builder {
	b.llmParts = append(b.llmParts, text)
	return b
}

// AddResource adds a Kubernetes resource to the response
func (b *Builder) AddResource(obj *unstructured.Unstructured, kind converter.ResourceKind) error {
	if obj == nil {
		return fmt.Errorf("resource is nil")
	}

	// Clean up the resource by removing managedFields
	b.removeManagedFields(obj)

	// Add to UI context
	uiData := obj.UnstructuredContent()

	// Add Steve type for Rancher UI integration
	gvr, err := converter.KindToGVR(kind)
	if err == nil {
		steveType := converter.GVRToSteveType(gvr)
		if uiData["metadata"] != nil {
			metadata := uiData["metadata"].(map[string]interface{})
			metadata["steveType"] = steveType
		}
	}

	b.uiContext = append(b.uiContext, uiData)

	// Add human-readable summary to LLM
	summary := b.resourceSummary(obj, kind)
	b.llmParts = append(b.llmParts, summary)

	return nil
}

// AddResources adds multiple resources to the response
func (b *Builder) AddResources(objects []unstructured.Unstructured, kind converter.ResourceKind) error {
	if len(objects) == 0 {
		b.AddText(fmt.Sprintf("No %s resources found.", kind))
		return nil
	}

	b.AddText(fmt.Sprintf("Found %d %s resource(s):", len(objects), kind))

	for i := range objects {
		if err := b.AddResource(&objects[i], kind); err != nil {
			return err
		}
	}

	return nil
}

// Build constructs the final MCPResponse
func (b *Builder) Build() MCPResponse {
	return MCPResponse{
		LLM:       b.llmParts,
		UIContext: b.uiContext,
	}
}

// removeManagedFields removes the managedFields from metadata to reduce payload size
func (b *Builder) removeManagedFields(obj *unstructured.Unstructured) {
	metadata := obj.Object["metadata"]
	if metadata != nil {
		if metaMap, ok := metadata.(map[string]interface{}); ok {
			delete(metaMap, "managedFields")
		}
	}
}

// resourceSummary creates a human-readable summary of a resource
func (b *Builder) resourceSummary(obj *unstructured.Unstructured, kind converter.ResourceKind) string {
	name := obj.GetName()
	namespace := obj.GetNamespace()

	var location string
	if namespace != "" {
		location = fmt.Sprintf("%s/%s", namespace, name)
	} else {
		location = name
	}

	// Extract status information based on resource type
	status := b.extractStatus(obj, kind)

	if status != "" {
		return fmt.Sprintf("- %s: %s (%s)", kind, location, status)
	}
	return fmt.Sprintf("- %s: %s", kind, location)
}

// extractStatus extracts relevant status information from a resource
func (b *Builder) extractStatus(obj *unstructured.Unstructured, kind converter.ResourceKind) string {
	status, found, err := unstructured.NestedMap(obj.Object, "status")
	if err != nil || !found {
		return ""
	}

	switch kind {
	case converter.KindGitRepo:
		return b.extractGitRepoStatus(status)
	case converter.KindBundle:
		return b.extractBundleStatus(status)
	case converter.KindBundleDeployment:
		return b.extractBundleDeploymentStatus(status)
	case converter.KindCluster:
		return b.extractClusterStatus(status)
	case converter.KindClusterGroup:
		return b.extractClusterGroupStatus(status)
	case converter.KindPod:
		if phase, found, _ := unstructured.NestedString(status, "phase"); found {
			return phase
		}
	case converter.KindDeployment:
		ready, _, _ := unstructured.NestedInt64(status, "readyReplicas")
		total, _, _ := unstructured.NestedInt64(status, "replicas")
		return fmt.Sprintf("%d/%d ready", ready, total)
	}

	return ""
}

// extractGitRepoStatus extracts GitRepo-specific status
func (b *Builder) extractGitRepoStatus(status map[string]interface{}) string {
	// Check conditions for overall status
	conditions, found, _ := unstructured.NestedSlice(status, "conditions")
	if found && len(conditions) > 0 {
		// Look for Ready condition
		for _, c := range conditions {
			if cond, ok := c.(map[string]interface{}); ok {
				if condType, _ := cond["type"].(string); condType == "Ready" {
					condStatus, _ := cond["status"].(string)
					message, _ := cond["message"].(string)
					if condStatus == "True" {
						commit, _, _ := unstructured.NestedString(status, "commit")
						if commit != "" {
							return fmt.Sprintf("Ready, commit: %.7s", commit)
						}
						return "Ready"
					}
					if message != "" {
						return fmt.Sprintf("Not Ready: %s", message)
					}
					return "Not Ready"
				}
			}
		}
	}

	// Fallback to summary if available
	if summary, found, _ := unstructured.NestedString(status, "summary"); found {
		return summary
	}

	return "Unknown"
}

// extractBundleStatus extracts Bundle-specific status
func (b *Builder) extractBundleStatus(status map[string]interface{}) string {
	summary, _, _ := unstructured.NestedString(status, "summary")
	if summary != "" {
		return summary
	}

	ready, _, _ := unstructured.NestedInt64(status, "ready")
	total, _, _ := unstructured.NestedInt64(status, "desiredReady")

	if total > 0 {
		return fmt.Sprintf("%d/%d ready", ready, total)
	}

	return "Pending"
}

// extractBundleDeploymentStatus extracts BundleDeployment-specific status
func (b *Builder) extractBundleDeploymentStatus(status map[string]interface{}) string {
	conditions, found, _ := unstructured.NestedSlice(status, "conditions")
	if found && len(conditions) > 0 {
		for _, c := range conditions {
			if cond, ok := c.(map[string]interface{}); ok {
				if condType, _ := cond["type"].(string); condType == "Ready" {
					condStatus, _ := cond["status"].(string)
					if condStatus == "True" {
						return "Ready"
					}
					message, _ := cond["message"].(string)
					if message != "" {
						return fmt.Sprintf("Not Ready: %s", message)
					}
					return "Not Ready"
				}
			}
		}
	}

	// Check display state
	if display, found, _ := unstructured.NestedMap(status, "display"); found {
		if state, found, _ := unstructured.NestedString(display, "state"); found {
			return state
		}
	}

	return "Unknown"
}

// extractClusterStatus extracts Cluster-specific status
func (b *Builder) extractClusterStatus(status map[string]interface{}) string {
	conditions, found, _ := unstructured.NestedSlice(status, "conditions")
	if found && len(conditions) > 0 {
		for _, c := range conditions {
			if cond, ok := c.(map[string]interface{}); ok {
				if condType, _ := cond["type"].(string); condType == "Ready" {
					condStatus, _ := cond["status"].(string)
					if condStatus == "True" {
						return "Ready"
					}
					message, _ := cond["message"].(string)
					if message != "" {
						return fmt.Sprintf("Not Ready: %s", message)
					}
					return "Not Ready"
				}
			}
		}
	}

	// Check agent status
	if agentLastSeen, found, _ := unstructured.NestedString(status, "agent", "lastSeen"); found && agentLastSeen != "" {
		return "Agent Connected"
	}

	return "Unknown"
}

// extractClusterGroupStatus extracts ClusterGroup-specific status
func (b *Builder) extractClusterGroupStatus(status map[string]interface{}) string {
	ready, _, _ := unstructured.NestedInt64(status, "clusterCount")
	total, _, _ := unstructured.NestedInt64(status, "nonReadyClusterCount")
	total += ready

	if total > 0 {
		return fmt.Sprintf("%d/%d clusters ready", ready, total)
	}

	return "0 clusters"
}

// FormatError creates an error response
func FormatError(err error) MCPResponse {
	return MCPResponse{
		LLM:       []string{fmt.Sprintf("Error: %v", err)},
		UIContext: []map[string]interface{}{},
	}
}

// FormatSuccess creates a simple success response
func FormatSuccess(message string) MCPResponse {
	return MCPResponse{
		LLM:       []string{message},
		UIContext: []map[string]interface{}{},
	}
}

// ToJSON converts the response to JSON
func (r *MCPResponse) ToJSON() (string, error) {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
