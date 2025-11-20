#!/bin/bash

set -e

ENV=${1:-staging}
VERSION=${2:-latest}

echo "Deploying version $VERSION to $ENV"

case $ENV in
  staging)
    NAMESPACE="go-ci-cd-demo-staging"
    KUBECONFIG="$KUBECONFIG_STAGING"
    ;;
  production)
    NAMESPACE="go-ci-cd-demo-production"
    KUBECONFIG="$KUBECONFIG_PRODUCTION"
    ;;
  *)
    echo "Unknown environment: $ENV"
    exit 1
    ;;
esac

# Update deployment
kubectl --kubeconfig <(echo "$KUBECONFIG") -n $NAMESPACE \
  set image deployment/go-ci-cd-demo \
  server=ghcr.io/your-username/go-ci-cd-demo:$VERSION

# Wait for rollout
kubectl --kubeconfig <(echo "$KUBECONFIG") -n $NAMESPACE \
  rollout status deployment/go-ci-cd-demo --timeout=300s

echo "✅ Successfully deployed $VERSION to $ENV"