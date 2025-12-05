package response

import (
	"fmt"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/rancher/fleet/fleet-mcp/internal/converter"
)

func TestBuilder_AddResource(t *testing.T) {
	tests := []struct {
		name    string
		obj     *unstructured.Unstructured
		kind    converter.ResourceKind
		wantErr bool
	}{
		{
			name: "GitRepo with status",
			obj: &unstructured.Unstructured{
				Object: map[string]interface{}{
					"apiVersion": "fleet.cattle.io/v1alpha1",
					"kind":       "GitRepo",
					"metadata": map[string]interface{}{
						"name":      "test-repo",
						"namespace": "fleet-default",
					},
					"status": map[string]interface{}{
						"commit": "abc123",
						"conditions": []interface{}{
							map[string]interface{}{
								"type":   "Ready",
								"status": "True",
							},
						},
					},
				},
			},
			kind:    converter.KindGitRepo,
			wantErr: false,
		},
		{
			name:    "Nil resource",
			obj:     nil,
			kind:    converter.KindGitRepo,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewBuilder()
			err := b.AddResource(tt.obj, tt.kind)
			if (err != nil) != tt.wantErr {
				t.Errorf("Builder.AddResource() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				resp := b.Build()
				if len(resp.LLM) == 0 {
					t.Error("Expected LLM parts to be non-empty")
				}
				if len(resp.UIContext) == 0 {
					t.Error("Expected UIContext to be non-empty")
				}

				// Check managedFields was removed
				if tt.obj != nil {
					metadata := tt.obj.Object["metadata"].(map[string]interface{})
					if _, exists := metadata["managedFields"]; exists {
						t.Error("managedFields should have been removed")
					}
				}
			}
		})
	}
}

func TestBuilder_AddResources(t *testing.T) {
	tests := []struct {
		name    string
		objects []unstructured.Unstructured
		kind    converter.ResourceKind
		wantErr bool
	}{
		{
			name: "Multiple resources",
			objects: []unstructured.Unstructured{
				{
					Object: map[string]interface{}{
						"apiVersion": "fleet.cattle.io/v1alpha1",
						"kind":       "Bundle",
						"metadata": map[string]interface{}{
							"name":      "bundle-1",
							"namespace": "fleet-default",
						},
					},
				},
				{
					Object: map[string]interface{}{
						"apiVersion": "fleet.cattle.io/v1alpha1",
						"kind":       "Bundle",
						"metadata": map[string]interface{}{
							"name":      "bundle-2",
							"namespace": "fleet-default",
						},
					},
				},
			},
			kind:    converter.KindBundle,
			wantErr: false,
		},
		{
			name:    "Empty list",
			objects: []unstructured.Unstructured{},
			kind:    converter.KindBundle,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewBuilder()
			err := b.AddResources(tt.objects, tt.kind)
			if (err != nil) != tt.wantErr {
				t.Errorf("Builder.AddResources() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			resp := b.Build()
			if len(resp.LLM) == 0 {
				t.Error("Expected LLM parts to be non-empty")
			}

			if len(tt.objects) > 0 {
				if len(resp.UIContext) != len(tt.objects) {
					t.Errorf("Expected %d UIContext items, got %d", len(tt.objects), len(resp.UIContext))
				}
			}
		})
	}
}

func TestExtractGitRepoStatus(t *testing.T) {
	tests := []struct {
		name   string
		status map[string]interface{}
		want   string
	}{
		{
			name: "Ready with commit",
			status: map[string]interface{}{
				"commit": "abc123def456",
				"conditions": []interface{}{
					map[string]interface{}{
						"type":   "Ready",
						"status": "True",
					},
				},
			},
			want: "Ready, commit: abc123d",
		},
		{
			name: "Not ready with message",
			status: map[string]interface{}{
				"conditions": []interface{}{
					map[string]interface{}{
						"type":    "Ready",
						"status":  "False",
						"message": "Git clone failed",
					},
				},
			},
			want: "Not Ready: Git clone failed",
		},
		{
			name: "No conditions, with summary",
			status: map[string]interface{}{
				"summary": "GitJobStatus: failed",
			},
			want: "GitJobStatus: failed",
		},
		{
			name:   "Empty status",
			status: map[string]interface{}{},
			want:   "Unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewBuilder()
			got := b.extractGitRepoStatus(tt.status)
			if got != tt.want {
				t.Errorf("extractGitRepoStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtractBundleStatus(t *testing.T) {
	tests := []struct {
		name   string
		status map[string]interface{}
		want   string
	}{
		{
			name: "With summary",
			status: map[string]interface{}{
				"summary": "Ready: 3/3",
			},
			want: "Ready: 3/3",
		},
		{
			name: "Ready count",
			status: map[string]interface{}{
				"ready":        int64(2),
				"desiredReady": int64(5),
			},
			want: "2/5 ready",
		},
		{
			name:   "Pending",
			status: map[string]interface{}{},
			want:   "Pending",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewBuilder()
			got := b.extractBundleStatus(tt.status)
			if got != tt.want {
				t.Errorf("extractBundleStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatError(t *testing.T) {
	err := fmt.Errorf("test error")
	resp := FormatError(err)

	if len(resp.LLM) != 1 {
		t.Errorf("Expected 1 LLM part, got %d", len(resp.LLM))
	}

	if resp.LLM[0] != "Error: test error" {
		t.Errorf("Expected error message, got %s", resp.LLM[0])
	}

	if len(resp.UIContext) != 0 {
		t.Errorf("Expected empty UIContext, got %d items", len(resp.UIContext))
	}
}

func TestFormatSuccess(t *testing.T) {
	resp := FormatSuccess("Operation completed")

	if len(resp.LLM) != 1 {
		t.Errorf("Expected 1 LLM part, got %d", len(resp.LLM))
	}

	if resp.LLM[0] != "Operation completed" {
		t.Errorf("Expected success message, got %s", resp.LLM[0])
	}
}

func TestMCPResponse_ToJSON(t *testing.T) {
	resp := MCPResponse{
		LLM: []string{"Test message"},
		UIContext: []map[string]interface{}{
			{
				"key": "value",
			},
		},
	}

	json, err := resp.ToJSON()
	if err != nil {
		t.Errorf("ToJSON() error = %v", err)
	}

	if json == "" {
		t.Error("Expected non-empty JSON")
	}
}
