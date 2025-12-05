package client

import (
	"context"
	"fmt"
	"sync"

	"go.uber.org/zap"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Client wraps Kubernetes dynamic client with Fleet-specific helpers
type Client struct {
	dynamic dynamic.Interface
	logger  *zap.Logger
	mu      sync.RWMutex
}

// NewClient creates a new Kubernetes client from REST config
func NewClient(config *rest.Config, logger *zap.Logger) (*Client, error) {
	dynamicClient, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	return &Client{
		dynamic: dynamicClient,
		logger:  logger,
	}, nil
}

// NewClientFromToken creates a client using Rancher token and URL
func NewClientFromToken(token, rancherURL string, logger *zap.Logger) (*Client, error) {
	if token == "" || rancherURL == "" {
		return nil, fmt.Errorf("token and rancher URL are required")
	}

	config := &rest.Config{
		Host:        rancherURL,
		BearerToken: token,
		TLSClientConfig: rest.TLSClientConfig{
			Insecure: false,
		},
	}

	return NewClient(config, logger)
}

// NewClientFromKubeconfig creates a client from kubeconfig file
func NewClientFromKubeconfig(kubeconfigPath string, logger *zap.Logger) (*Client, error) {
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to build config from kubeconfig: %w", err)
	}

	return NewClient(config, logger)
}

// Get retrieves a single resource
func (c *Client) Get(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string) (*unstructured.Unstructured, error) {
	c.logger.Debug("Getting resource",
		zap.String("gvr", gvr.String()),
		zap.String("namespace", namespace),
		zap.String("name", name))

	var resource dynamic.ResourceInterface
	if namespace != "" {
		resource = c.dynamic.Resource(gvr).Namespace(namespace)
	} else {
		resource = c.dynamic.Resource(gvr)
	}

	obj, err := resource.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get resource: %w", err)
	}

	return obj, nil
}

// List retrieves a list of resources
func (c *Client) List(ctx context.Context, gvr schema.GroupVersionResource, namespace string, opts metav1.ListOptions) ([]unstructured.Unstructured, error) {
	c.logger.Debug("Listing resources",
		zap.String("gvr", gvr.String()),
		zap.String("namespace", namespace),
		zap.String("labelSelector", opts.LabelSelector))

	var resource dynamic.ResourceInterface
	if namespace != "" {
		resource = c.dynamic.Resource(gvr).Namespace(namespace)
	} else {
		resource = c.dynamic.Resource(gvr)
	}

	list, err := resource.List(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to list resources: %w", err)
	}

	return list.Items, nil
}

// Create creates a new resource
func (c *Client) Create(ctx context.Context, gvr schema.GroupVersionResource, namespace string, obj *unstructured.Unstructured) (*unstructured.Unstructured, error) {
	c.logger.Debug("Creating resource",
		zap.String("gvr", gvr.String()),
		zap.String("namespace", namespace),
		zap.String("name", obj.GetName()))

	var resource dynamic.ResourceInterface
	if namespace != "" {
		resource = c.dynamic.Resource(gvr).Namespace(namespace)
	} else {
		resource = c.dynamic.Resource(gvr)
	}

	created, err := resource.Create(ctx, obj, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	return created, nil
}

// Update updates an existing resource
func (c *Client) Update(ctx context.Context, gvr schema.GroupVersionResource, namespace string, obj *unstructured.Unstructured) (*unstructured.Unstructured, error) {
	c.logger.Debug("Updating resource",
		zap.String("gvr", gvr.String()),
		zap.String("namespace", namespace),
		zap.String("name", obj.GetName()))

	var resource dynamic.ResourceInterface
	if namespace != "" {
		resource = c.dynamic.Resource(gvr).Namespace(namespace)
	} else {
		resource = c.dynamic.Resource(gvr)
	}

	updated, err := resource.Update(ctx, obj, metav1.UpdateOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to update resource: %w", err)
	}

	return updated, nil
}

// Patch patches an existing resource
func (c *Client) Patch(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string, patchData []byte, patchType types.PatchType) (*unstructured.Unstructured, error) {
	c.logger.Debug("Patching resource",
		zap.String("gvr", gvr.String()),
		zap.String("namespace", namespace),
		zap.String("name", name),
		zap.String("patchType", string(patchType)))

	var resource dynamic.ResourceInterface
	if namespace != "" {
		resource = c.dynamic.Resource(gvr).Namespace(namespace)
	} else {
		resource = c.dynamic.Resource(gvr)
	}

	patched, err := resource.Patch(ctx, name, patchType, patchData, metav1.PatchOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to patch resource: %w", err)
	}

	return patched, nil
}

// Delete deletes a resource
func (c *Client) Delete(ctx context.Context, gvr schema.GroupVersionResource, namespace, name string, opts metav1.DeleteOptions) error {
	c.logger.Debug("Deleting resource",
		zap.String("gvr", gvr.String()),
		zap.String("namespace", namespace),
		zap.String("name", name))

	var resource dynamic.ResourceInterface
	if namespace != "" {
		resource = c.dynamic.Resource(gvr).Namespace(namespace)
	} else {
		resource = c.dynamic.Resource(gvr)
	}

	err := resource.Delete(ctx, name, opts)
	if err != nil {
		return fmt.Errorf("failed to delete resource: %w", err)
	}

	return nil
}

// ListBundlesForGitRepo lists all Bundles created by a specific GitRepo
func (c *Client) ListBundlesForGitRepo(ctx context.Context, namespace, gitrepoName string, bundleGVR schema.GroupVersionResource) ([]unstructured.Unstructured, error) {
	labelSelector := fmt.Sprintf("fleet.cattle.io/repo-name=%s", gitrepoName)
	return c.List(ctx, bundleGVR, namespace, metav1.ListOptions{
		LabelSelector: labelSelector,
	})
}

// ListBundleDeploymentsForBundle lists all BundleDeployments for a specific Bundle
func (c *Client) ListBundleDeploymentsForBundle(ctx context.Context, namespace, bundleName string, bundleDeploymentGVR schema.GroupVersionResource) ([]unstructured.Unstructured, error) {
	labelSelector := fmt.Sprintf("fleet.cattle.io/bundle-name=%s", bundleName)

	// BundleDeployments are cluster-scoped
	return c.List(ctx, bundleDeploymentGVR, "", metav1.ListOptions{
		LabelSelector: labelSelector,
	})
}

// GetEvents retrieves events for a specific resource
func (c *Client) GetEvents(ctx context.Context, namespace, resourceName, resourceKind string) ([]unstructured.Unstructured, error) {
	eventGVR := schema.GroupVersionResource{
		Group:    "",
		Version:  "v1",
		Resource: "events",
	}

	fieldSelector := fmt.Sprintf("involvedObject.name=%s,involvedObject.kind=%s", resourceName, resourceKind)

	return c.List(ctx, eventGVR, namespace, metav1.ListOptions{
		FieldSelector: fieldSelector,
	})
}

// Dynamic returns the underlying dynamic client for advanced operations
func (c *Client) Dynamic() dynamic.Interface {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.dynamic
}
