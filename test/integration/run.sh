#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if ! command -v kind >/dev/null 2>&1; then
  echo "kind is required for integration tests" >&2
  exit 1
fi

if ! command -v kubectl >/dev/null 2>&1; then
  echo "kubectl is required for integration tests" >&2
  exit 1
fi

CLUSTER_NAME="kubelens-test"
if ! kind get clusters | grep -qx "$CLUSTER_NAME"; then
  kind create cluster --name "$CLUSTER_NAME"
fi

KUBECONFIG="$(kind get kubeconfig --name "$CLUSTER_NAME")"
export KUBECONFIG

kubectl apply -f examples/insecure-pod.yaml
kubectl wait --for=condition=Ready pod/payment-api -n production --timeout=120s || true

go build -o bin/kubelens ./cmd/kubelens
set +e
./bin/kubelens analyze examples/insecure-pod.yaml --no-color
code=$?
set -e
if [[ "$code" -eq 0 ]]; then
  echo "expected non-zero exit code for insecure pod" >&2
  exit 1
fi

./bin/kubelens analyze --namespace production --pod payment-api --no-color --policy examples/policies/basic.yaml
cluster_code=$?
if [[ "$cluster_code" -eq 0 ]]; then
  echo "expected non-zero exit code for live insecure pod" >&2
  exit 1
fi

./bin/kubelens analyze examples/secure-pod.yaml --no-color
if [[ "$?" -ne 0 ]]; then
  echo "secure pod analysis failed" >&2
  exit 1
fi

kubectl delete -f examples/insecure-pod.yaml --ignore-not-found
echo "integration tests passed"
