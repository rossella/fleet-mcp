package converter

import (
	"testing"

	"k8s.io/apimachinery/pkg/runtime/schema"
)

func TestKindToGVR(t *testing.T) {
	tests := []struct {
		name    string
		kind    ResourceKind
		want    schema.GroupVersionResource
		wantErr bool
	}{
		{
			name: "GitRepo",
			kind: KindGitRepo,
			want: schema.GroupVersionResource{
				Group:    "fleet.cattle.io",
				Version:  "v1alpha1",
				Resource: "gitrepos",
			},
			wantErr: false,
		},
		{
			name: "Bundle",
			kind: KindBundle,
			want: schema.GroupVersionResource{
				Group:    "fleet.cattle.io",
				Version:  "v1alpha1",
				Resource: "bundles",
			},
			wantErr: false,
		},
		{
			name: "BundleDeployment",
			kind: KindBundleDeployment,
			want: schema.GroupVersionResource{
				Group:    "fleet.cattle.io",
				Version:  "v1alpha1",
				Resource: "bundledeployments",
			},
			wantErr: false,
		},
		{
			name: "Cluster",
			kind: KindCluster,
			want: schema.GroupVersionResource{
				Group:    "fleet.cattle.io",
				Version:  "v1alpha1",
				Resource: "clusters",
			},
			wantErr: false,
		},
		{
			name: "ClusterGroup",
			kind: KindClusterGroup,
			want: schema.GroupVersionResource{
				Group:    "fleet.cattle.io",
				Version:  "v1alpha1",
				Resource: "clustergroups",
			},
			wantErr: false,
		},
		{
			name: "Pod (core resource)",
			kind: KindPod,
			want: schema.GroupVersionResource{
				Group:    "",
				Version:  "v1",
				Resource: "pods",
			},
			wantErr: false,
		},
		{
			name: "Deployment (apps)",
			kind: KindDeployment,
			want: schema.GroupVersionResource{
				Group:    "apps",
				Version:  "v1",
				Resource: "deployments",
			},
			wantErr: false,
		},
		{
			name:    "Unknown kind",
			kind:    ResourceKind("unknown"),
			want:    schema.GroupVersionResource{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := KindToGVR(tt.kind)
			if (err != nil) != tt.wantErr {
				t.Errorf("KindToGVR() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("KindToGVR() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGVRToSteveType(t *testing.T) {
	tests := []struct {
		name string
		gvr  schema.GroupVersionResource
		want string
	}{
		{
			name: "Fleet GitRepo",
			gvr: schema.GroupVersionResource{
				Group:    "fleet.cattle.io",
				Version:  "v1alpha1",
				Resource: "gitrepos",
			},
			want: "fleet.cattle.io.gitrepos",
		},
		{
			name: "Core Pod",
			gvr: schema.GroupVersionResource{
				Group:    "",
				Version:  "v1",
				Resource: "pods",
			},
			want: "pods",
		},
		{
			name: "Apps Deployment",
			gvr: schema.GroupVersionResource{
				Group:    "apps",
				Version:  "v1",
				Resource: "deployments",
			},
			want: "apps.deployments",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GVRToSteveType(tt.gvr); got != tt.want {
				t.Errorf("GVRToSteveType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestKindToSteveType(t *testing.T) {
	tests := []struct {
		name    string
		kind    ResourceKind
		want    string
		wantErr bool
	}{
		{
			name:    "GitRepo",
			kind:    KindGitRepo,
			want:    "fleet.cattle.io.gitrepos",
			wantErr: false,
		},
		{
			name:    "Bundle",
			kind:    KindBundle,
			want:    "fleet.cattle.io.bundles",
			wantErr: false,
		},
		{
			name:    "Pod",
			kind:    KindPod,
			want:    "pods",
			wantErr: false,
		},
		{
			name:    "Unknown",
			kind:    ResourceKind("invalid"),
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := KindToSteveType(tt.kind)
			if (err != nil) != tt.wantErr {
				t.Errorf("KindToSteveType() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("KindToSteveType() = %v, want %v", got, tt.want)
			}
		})
	}
}
