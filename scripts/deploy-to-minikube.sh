#!/bin/bash
# ============================================================
# Deploy gomall Go microservices to minikube
# Infrastructure (MySQL, Redis, Kafka, etc.) stays in Docker
# Images are built on host Docker, then loaded into minikube
# ============================================================
set -e

SERVICES="facade user product cart order payment checkout email stock"
NAMESPACE="gomall"
MINIKUBE_CPUS=${MINIKUBE_CPUS:-4}
MINIKUBE_MEMORY=${MINIKUBE_MEMORY:-4096}
GOPROXY=${GOPROXY:-https://goproxy.cn,direct}

echo "============================================"
echo "  Gomall Minikube Deployment"
echo "============================================"

# 1. Ensure minikube is running
echo ""
echo "[1/6] Checking minikube status..."
if ! minikube status > /dev/null 2>&1; then
    echo "  Starting minikube (cpus=${MINIKUBE_CPUS}, memory=${MINIKUBE_MEMORY}MB)..."
    minikube start --cpus=${MINIKUBE_CPUS} --memory=${MINIKUBE_MEMORY}
else
    echo "  Minikube is already running."
fi

# 2. Ensure Docker infrastructure is up
echo ""
echo "[2/6] Checking Docker infrastructure..."
INFRA_WAS_RUNNING=false
if docker ps --format '{{.Names}}' | grep -q 'mysql'; then
    INFRA_WAS_RUNNING=true
fi
echo "  Ensuring docker-compose infrastructure is running..."
docker-compose up -d --remove-orphans
if [ "${INFRA_WAS_RUNNING}" = false ]; then
    echo "  Waiting for infrastructure to be ready..."
    sleep 15
else
    echo "  Docker infrastructure already running."
fi

# 3. Build images on HOST Docker, then load into minikube
echo ""
echo "[3/6] Building service images on host Docker..."
for svc in $SERVICES; do
    echo "  Building gomall/$svc:latest..."
    docker build \
        -t "gomall/${svc}:latest" \
        --build-arg "SERVICE=${svc}" \
        --build-arg "GOPROXY=${GOPROXY}" \
        -f Dockerfile.k8s . \
        || { echo "  ERROR: Failed to build gomall/$svc"; exit 1; }
done
echo "  All images built successfully on host."

echo ""
echo "  Importing images into minikube..."
for svc in $SERVICES; do
    echo "  Loading gomall/$svc:latest..."
    minikube image load "gomall/${svc}:latest" --overwrite=true
done
echo "  All images loaded into minikube."

# 4. Create namespace and external services
echo ""
echo "[4/6] Applying Kubernetes manifests..."
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/external-services/
echo "  ExternalName services created."

# 5. Deploy Go microservices and in-cluster monitoring
echo ""
echo "[5/6] Deploying Go microservices and Prometheus..."
kubectl apply -f k8s/services/
kubectl apply -f k8s/monitoring/
echo "  Restarting deployments to use the newly loaded images..."
for svc in $SERVICES; do
    kubectl rollout restart deployment/${svc} -n ${NAMESPACE}
done

# 6. Wait for pods to be ready
echo ""
echo "[6/6] Waiting for pods to be ready..."
kubectl wait --for=condition=ready pod -l app=facade -n ${NAMESPACE} --timeout=180s 2>/dev/null || true
kubectl wait --for=condition=ready pod -l app=prometheus -n ${NAMESPACE} --timeout=180s 2>/dev/null || true

echo ""
echo "============================================"
echo "  Deployment Status"
echo "============================================"
kubectl get pods -n ${NAMESPACE}
echo ""
kubectl get svc -n ${NAMESPACE}
echo ""
echo "============================================"
echo "  Access"
echo "============================================"
FACADE_URL=$(minikube service facade-service -n ${NAMESPACE} --url 2>/dev/null || echo "N/A")
echo "  Facade URL: ${FACADE_URL}"
echo "  Or use port-forward: kubectl port-forward -n ${NAMESPACE} svc/facade-service 8081:8081"
echo ""
echo "  Prometheus: kubectl port-forward -n ${NAMESPACE} svc/prometheus 9090:9090"
echo "  Then open: http://localhost:9090"
echo ""
echo "  Check Consul: http://localhost:8500/v1/catalog/services"
echo ""
echo "============================================"
echo "  Useful Commands"
echo "============================================"
echo "  # View logs"
echo "  kubectl logs -n ${NAMESPACE} -l app=facade --tail=50 -f"
echo ""
echo "  # Restart a service"
echo "  kubectl rollout restart -n ${NAMESPACE} deployment/product"
echo ""
echo "  # Rebuild and update a single service"
echo "  docker build -t gomall/product:latest --build-arg SERVICE=product --build-arg GOPROXY=${GOPROXY} -f Dockerfile.k8s ."
echo "  minikube image load gomall/product:latest"
echo "  kubectl rollout restart -n ${NAMESPACE} deployment/product"
echo ""
echo "  # Test connectivity from inside a pod"
echo "  kubectl exec -n ${NAMESPACE} deployment/product -- wget -qO- http://consul:8500/v1/status/leader"
echo ""
echo "  # Delete everything"
echo "  kubectl delete namespace ${NAMESPACE}"
