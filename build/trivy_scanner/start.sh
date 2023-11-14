#!/bin/bash
echo "Running trivy k8s pod for namespace = $NAMESPACE and workloads = $WORKLOAD_KINDS"
trivy k8s "$WORKLOAD_KINDS" --debug --report=summary --scanners=vuln --db-repository registry.gitlab.com/gitlab-org/security-products/dependencies/trivy-db-glad --namespace "$NAMESPACE" --format json --output result.json

echo "Sending the report"
curl -v -X POST -k -F "file=@./result.json" "$UPLOAD_ENDPOINT"
