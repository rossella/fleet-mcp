# Example GitRepo Specifications for Testing

This directory contains example Fleet GitRepo specifications for testing the MCP server.

## Simple GitRepo

```json
{
  "name": "simple-app",
  "namespace": "fleet-default",
  "spec": {
    "repo": "https://github.com/rancher/fleet-examples",
    "branch": "master",
    "paths": [
      "simple"
    ],
    "targets": [
      {
        "clusterSelector": {
          "matchLabels": {
            "env": "dev"
          }
        }
      }
    ]
  }
}
```

## GitRepo with Helm Chart

```json
{
  "name": "helm-app",
  "namespace": "fleet-default",
  "spec": {
    "repo": "https://github.com/rancher/fleet-examples",
    "branch": "master",
    "paths": [
      "helm"
    ],
    "helm": {
      "chart": "guestbook",
      "releaseName": "guestbook-release",
      "values": {
        "replicas": 2
      }
    },
    "targets": [
      {
        "clusterGroup": "production"
      }
    ]
  }
}
```

## GitRepo with Kustomize

```json
{
  "name": "kustomize-app",
  "namespace": "fleet-default",
  "spec": {
    "repo": "https://github.com/rancher/fleet-examples",
    "branch": "master",
    "paths": [
      "kustomize"
    ],
    "kustomize": {
      "dir": "overlays/production"
    },
    "targets": [
      {
        "name": "prod-cluster",
        "clusterName": "prod-cluster"
      }
    ]
  }
}
```

## GitRepo with Force Sync

```json
{
  "name": "always-sync-app",
  "namespace": "fleet-default",
  "spec": {
    "repo": "https://github.com/rancher/fleet-examples",
    "branch": "master",
    "paths": [
      "simple"
    ],
    "forceSyncGeneration": 1,
    "targets": [
      {
        "clusterSelector": {}
      }
    ]
  }
}
```

## GitRepo with Paused State

```json
{
  "name": "paused-app",
  "namespace": "fleet-default",
  "spec": {
    "repo": "https://github.com/rancher/fleet-examples",
    "branch": "master",
    "paths": [
      "simple"
    ],
    "paused": true,
    "targets": [
      {
        "clusterSelector": {}
      }
    ]
  }
}
```

## GitRepo with Service Account

```json
{
  "name": "private-repo-app",
  "namespace": "fleet-default",
  "spec": {
    "repo": "https://github.com/private/repo",
    "branch": "main",
    "paths": [
      "manifests"
    ],
    "clientSecretName": "git-credentials",
    "targets": [
      {
        "clusterSelector": {
          "matchLabels": {
            "env": "staging"
          }
        }
      }
    ]
  }
}
```

## ClusterGroup Example

```json
{
  "name": "production",
  "namespace": "fleet-default",
  "spec": {
    "selector": {
      "matchLabels": {
        "env": "production",
        "region": "us-west"
      }
    }
  }
}
```

## MCP Tool Call Examples

### List GitRepos

```json
{
  "method": "listGitRepos",
  "params": {
    "namespace": "fleet-default"
  }
}
```

### Get GitRepo

```json
{
  "method": "getGitRepo",
  "params": {
    "name": "simple-app",
    "namespace": "fleet-default"
  }
}
```

### Create GitRepo

```json
{
  "method": "createGitRepo",
  "params": {
    "name": "test-app",
    "namespace": "fleet-default",
    "spec": {
      "repo": "https://github.com/rancher/fleet-examples",
      "branch": "master",
      "paths": ["simple"],
      "targets": [{"clusterSelector": {}}]
    }
  }
}
```

### Pause GitRepo

```json
{
  "method": "pauseGitRepo",
  "params": {
    "name": "simple-app",
    "namespace": "fleet-default",
    "paused": true
  }
}
```

### Force Sync GitRepo

```json
{
  "method": "forceSyncGitRepo",
  "params": {
    "name": "simple-app",
    "namespace": "fleet-default"
  }
}
```

### Inspect GitRepo

```json
{
  "method": "inspectGitRepo",
  "params": {
    "name": "simple-app",
    "namespace": "fleet-default"
  }
}
```

### List Bundles for GitRepo

```json
{
  "method": "listBundles",
  "params": {
    "namespace": "fleet-default",
    "gitrepoName": "simple-app"
  }
}
```

### Get BundleDeployments

```json
{
  "method": "getBundleDeployments",
  "params": {
    "bundleName": "simple-app-simple",
    "namespace": "fleet-default"
  }
}
```

### Get GitRepo Events

```json
{
  "method": "getGitRepoEvents",
  "params": {
    "name": "simple-app",
    "namespace": "fleet-default"
  }
}
```

### List Clusters

```json
{
  "method": "listClusters",
  "params": {
    "namespace": "fleet-default",
    "labelSelector": "env=production"
  }
}
```

### Create ClusterGroup

```json
{
  "method": "createClusterGroup",
  "params": {
    "name": "staging",
    "namespace": "fleet-default",
    "spec": {
      "selector": {
        "matchLabels": {
          "env": "staging"
        }
      }
    }
  }
}
```

### Pause Cluster

```json
{
  "method": "pauseCluster",
  "params": {
    "name": "cluster-01",
    "namespace": "fleet-default",
    "paused": true
  }
}
```

### Get Fleet Agent Status

```json
{
  "method": "getFleetAgentStatus",
  "params": {
    "clusterName": "cluster-01",
    "namespace": "fleet-default"
  }
}
```

### Get BundleDeployment Details

```json
{
  "method": "getBundleDeploymentDetails",
  "params": {
    "name": "simple-app-simple-cluster-01",
    "namespace": ""
  }
}
```

### Update Bundle Target

```json
{
  "method": "updateBundleTarget",
  "params": {
    "bundleName": "simple-app-simple",
    "namespace": "fleet-default",
    "targets": [
      {
        "clusterSelector": {
          "matchLabels": {
            "env": "production"
          }
        }
      }
    ]
  }
}
```

### Delete GitRepo

```json
{
  "method": "deleteGitRepo",
  "params": {
    "name": "test-app",
    "namespace": "fleet-default"
  }
}
```
