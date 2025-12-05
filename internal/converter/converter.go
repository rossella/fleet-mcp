package converter

import (
	"fmt"

	"k8s.io/apimachinery/pkg/runtime/schema"
)

// ResourceKind represents common Kubernetes resource types
type ResourceKind string

const (
	// Core Kubernetes resources
	KindPod                   ResourceKind = "pod"
	KindService               ResourceKind = "service"
	KindDeployment            ResourceKind = "deployment"
	KindStatefulSet           ResourceKind = "statefulset"
	KindDaemonSet             ResourceKind = "daemonset"
	KindJob                   ResourceKind = "job"
	KindCronJob               ResourceKind = "cronjob"
	KindConfigMap             ResourceKind = "configmap"
	KindSecret                ResourceKind = "secret"
	KindNamespace             ResourceKind = "namespace"
	KindNode                  ResourceKind = "node"
	KindPersistentVolume      ResourceKind = "persistentvolume"
	KindPersistentVolumeClaim ResourceKind = "persistentvolumeclaim"
	KindServiceAccount        ResourceKind = "serviceaccount"
	KindRole                  ResourceKind = "role"
	KindRoleBinding           ResourceKind = "rolebinding"
	KindClusterRole           ResourceKind = "clusterrole"
	KindClusterRoleBinding    ResourceKind = "clusterrolebinding"
	KindIngress               ResourceKind = "ingress"
	KindNetworkPolicy         ResourceKind = "networkpolicy"

	// Fleet resources
	KindGitRepo                  ResourceKind = "gitrepo"
	KindBundle                   ResourceKind = "bundle"
	KindBundleDeployment         ResourceKind = "bundledeployment"
	KindCluster                  ResourceKind = "cluster"
	KindClusterGroup             ResourceKind = "clustergroup"
	KindBundleNamespaceMapping   ResourceKind = "bundlenamespacemapping"
	KindClusterRegistration      ResourceKind = "clusterregistration"
	KindClusterRegistrationToken ResourceKind = "clusterregistrationtoken"
	KindContent                  ResourceKind = "content"
	KindImageScan                ResourceKind = "imagescan"
	KindGitRepoRestriction       ResourceKind = "gitreporestriction"

	// Rancher resources
	KindRancherCluster ResourceKind = "ranchercluster"
	KindProject        ResourceKind = "project"
	KindApp            ResourceKind = "app"
)

// KindToGVR maps resource kinds to their GroupVersionResource
func KindToGVR(kind ResourceKind) (schema.GroupVersionResource, error) {
	gvrMap := map[ResourceKind]schema.GroupVersionResource{
		// Core Kubernetes resources
		KindPod: {
			Group:    "",
			Version:  "v1",
			Resource: "pods",
		},
		KindService: {
			Group:    "",
			Version:  "v1",
			Resource: "services",
		},
		KindConfigMap: {
			Group:    "",
			Version:  "v1",
			Resource: "configmaps",
		},
		KindSecret: {
			Group:    "",
			Version:  "v1",
			Resource: "secrets",
		},
		KindNamespace: {
			Group:    "",
			Version:  "v1",
			Resource: "namespaces",
		},
		KindNode: {
			Group:    "",
			Version:  "v1",
			Resource: "nodes",
		},
		KindPersistentVolume: {
			Group:    "",
			Version:  "v1",
			Resource: "persistentvolumes",
		},
		KindPersistentVolumeClaim: {
			Group:    "",
			Version:  "v1",
			Resource: "persistentvolumeclaims",
		},
		KindServiceAccount: {
			Group:    "",
			Version:  "v1",
			Resource: "serviceaccounts",
		},

		// Apps resources
		KindDeployment: {
			Group:    "apps",
			Version:  "v1",
			Resource: "deployments",
		},
		KindStatefulSet: {
			Group:    "apps",
			Version:  "v1",
			Resource: "statefulsets",
		},
		KindDaemonSet: {
			Group:    "apps",
			Version:  "v1",
			Resource: "daemonsets",
		},

		// Batch resources
		KindJob: {
			Group:    "batch",
			Version:  "v1",
			Resource: "jobs",
		},
		KindCronJob: {
			Group:    "batch",
			Version:  "v1",
			Resource: "cronjobs",
		},

		// RBAC resources
		KindRole: {
			Group:    "rbac.authorization.k8s.io",
			Version:  "v1",
			Resource: "roles",
		},
		KindRoleBinding: {
			Group:    "rbac.authorization.k8s.io",
			Version:  "v1",
			Resource: "rolebindings",
		},
		KindClusterRole: {
			Group:    "rbac.authorization.k8s.io",
			Version:  "v1",
			Resource: "clusterroles",
		},
		KindClusterRoleBinding: {
			Group:    "rbac.authorization.k8s.io",
			Version:  "v1",
			Resource: "clusterrolebindings",
		},

		// Networking resources
		KindIngress: {
			Group:    "networking.k8s.io",
			Version:  "v1",
			Resource: "ingresses",
		},
		KindNetworkPolicy: {
			Group:    "networking.k8s.io",
			Version:  "v1",
			Resource: "networkpolicies",
		},

		// Fleet resources
		KindGitRepo: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "gitrepos",
		},
		KindBundle: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "bundles",
		},
		KindBundleDeployment: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "bundledeployments",
		},
		KindCluster: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "clusters",
		},
		KindClusterGroup: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "clustergroups",
		},
		KindBundleNamespaceMapping: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "bundlenamespacemappings",
		},
		KindClusterRegistration: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "clusterregistrations",
		},
		KindClusterRegistrationToken: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "clusterregistrationtokens",
		},
		KindContent: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "contents",
		},
		KindImageScan: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "imagescans",
		},
		KindGitRepoRestriction: {
			Group:    "fleet.cattle.io",
			Version:  "v1alpha1",
			Resource: "gitreporestrictions",
		},

		// Rancher resources
		KindRancherCluster: {
			Group:    "provisioning.cattle.io",
			Version:  "v1",
			Resource: "clusters",
		},
		KindProject: {
			Group:    "management.cattle.io",
			Version:  "v3",
			Resource: "projects",
		},
		KindApp: {
			Group:    "catalog.cattle.io",
			Version:  "v1",
			Resource: "apps",
		},
	}

	gvr, ok := gvrMap[kind]
	if !ok {
		return schema.GroupVersionResource{}, fmt.Errorf("unknown resource kind: %s", kind)
	}

	return gvr, nil
}

// GVRToSteveType converts a GroupVersionResource to a Rancher Steve API type string
// Format: {group}/{resource} or for core resources: {resource}
func GVRToSteveType(gvr schema.GroupVersionResource) string {
	if gvr.Group == "" {
		return gvr.Resource
	}
	return fmt.Sprintf("%s.%s", gvr.Group, gvr.Resource)
}

// KindToSteveType converts a resource kind directly to a Steve type string
func KindToSteveType(kind ResourceKind) (string, error) {
	gvr, err := KindToGVR(kind)
	if err != nil {
		return "", err
	}
	return GVRToSteveType(gvr), nil
}
