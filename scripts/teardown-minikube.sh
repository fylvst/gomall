#!/bin/bash
# ============================================================
# Teardown gomall K8s resources, Docker images, and minikube
# Usage: ./scripts/teardown-minikube.sh [--all|--images-only|--k8s-only|--stop-minikube]
# ============================================================
set -e

SERVICES="facade user product cart order payment checkout email stock"
NAMESPACE="gomall"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log()  { echo -e "${GREEN}[INFO]${NC}  $*"; }
warn() { echo -e "${YELLOW}[WARN]${NC}  $*"; }
err()  { echo -e "${RED}[ERROR]${NC} $*"; }

print_usage() {
    echo "Usage: $0 [OPTION]"
    echo ""
    echo "Options:"
    echo "  (none)           Tear down K8s resources AND remove Docker images (default)"
    echo "  --all            Tear down everything including stopping minikube"
    echo "  --k8s-only       Only delete Kubernetes resources (deployments, services, namespace)"
    echo "  --images-only    Only remove gomall Docker images from host and minikube"
    echo "  --stop-minikube  Only stop the minikube cluster"
    echo "  --help           Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0                  # Clean K8s resources + Docker images (safe, leaves minikube running)"
    echo "  $0 --all            # Nuclear option: delete everything and stop minikube"
    echo "  $0 --k8s-only       # Just delete K8s deployments/services/namespace"
    echo "  $0 --images-only    # Just remove gomall Docker images"
}

# ----- K8s cleanup -----
cleanup_k8s() {
    echo ""
    echo "============================================"
    echo "  Cleaning Kubernetes Resources"
    echo "============================================"

    # Check if namespace exists
    if kubectl get namespace ${NAMESPACE} > /dev/null 2>&1; then
        log "Deleting all deployments in namespace '${NAMESPACE}'..."
        for svc in $SERVICES; do
            if kubectl get deployment ${svc} -n ${NAMESPACE} > /dev/null 2>&1; then
                log "  Deleting deployment/${svc}..."
                kubectl delete deployment ${svc} -n ${NAMESPACE} --ignore-not-found=true --timeout=60s
            fi
        done

        log "Deleting all services in namespace '${NAMESPACE}'..."
        for svc in $SERVICES; do
            if kubectl get svc ${svc}-service -n ${NAMESPACE} > /dev/null 2>&1; then
                log "  Deleting svc/${svc}-service..."
                kubectl delete svc ${svc}-service -n ${NAMESPACE} --ignore-not-found=true --timeout=30s
            fi
        done

        log "Deleting namespace '${NAMESPACE}' (cascades to all remaining resources)..."
        kubectl delete namespace ${NAMESPACE} --ignore-not-found=true --timeout=120s || {
            warn "Namespace deletion timed out. Forcing removal of finalizers..."
            kubectl get namespace ${NAMESPACE} -o json \
                | jq '.spec.finalizers = []' \
                | kubectl replace --raw "/api/v1/namespaces/${NAMESPACE}/finalize" -f -
        }

        log "Kubernetes resources cleaned up."
    else
        warn "Namespace '${NAMESPACE}' not found. Nothing to delete in K8s."
    fi

    # Also clean up external services (these are in default namespace)
    if [ -d "k8s/external-services" ]; then
        log "Deleting ExternalName services..."
        kubectl delete -f k8s/external-services/ --ignore-not-found=true 2>/dev/null || true
    fi
}

# ----- Docker image cleanup (host) -----
cleanup_host_images() {
    echo ""
    echo "============================================"
    echo "  Cleaning Host Docker Images"
    echo "============================================"

    for svc in $SERVICES; do
        local img="gomall/${svc}:latest"
        if docker image inspect "${img}" > /dev/null 2>&1; then
            log "  Removing host image: ${img}"
            docker rmi "${img}" 2>/dev/null || {
                warn "  Could not remove ${img} (may be in use). Forcing..."
                docker rmi -f "${img}" 2>/dev/null || true
            }
        else
            log "  Host image ${img} not found, skipping."
        fi
    done

    # Clean up dangling build images (intermediate layers from multi-stage builds)
    log "Cleaning up dangling images..."
    docker image prune -f 2>/dev/null || true

    log "Host Docker images cleaned up."
}

# ----- Docker image cleanup (minikube) -----
cleanup_minikube_images() {
    echo ""
    echo "============================================"
    echo "  Cleaning Minikube Docker Images"
    echo "============================================"

    if ! minikube status > /dev/null 2>&1; then
        warn "Minikube is not running. Skipping minikube image cleanup."
        return
    fi

    for svc in $SERVICES; do
        local img="docker.io/library/gomall/${svc}:latest"
        log "  Removing minikube image: ${img}"
        minikube image rm "${img}" 2>/dev/null || {
            # Fallback: delete directly via minikube's Docker daemon
            minikube ssh "docker rmi gomall/${svc}:latest" 2>/dev/null || true
        }
    done

    log "Minikube images cleaned up."
}

# ----- Stop minikube -----
stop_minikube() {
    echo ""
    echo "============================================"
    echo "  Stopping Minikube"
    echo "============================================"

    if minikube status > /dev/null 2>&1; then
        log "Stopping minikube cluster..."
        minikube stop
        log "Minikube stopped."
    else
        warn "Minikube is not running."
    fi
}

# ============================================================
# Main
# ============================================================

case "${1:-}" in
    --help|-h)
        print_usage
        exit 0
        ;;
    --all)
        echo "============================================"
        echo "  FULL TEARDOWN (K8s + Images + Minikube)"
        echo "============================================"
        cleanup_k8s
        cleanup_host_images
        cleanup_minikube_images
        stop_minikube
        ;;
    --k8s-only)
        cleanup_k8s
        ;;
    --images-only)
        cleanup_host_images
        cleanup_minikube_images
        ;;
    --stop-minikube)
        stop_minikube
        ;;
    "")
        # Default: cleanup K8s + Docker images, leave minikube running
        echo "============================================"
        echo "  TEARDOWN (K8s + Docker Images)"
        echo "  (Minikube cluster stays running)"
        echo "============================================"
        cleanup_k8s
        cleanup_host_images
        cleanup_minikube_images
        ;;
    *)
        err "Unknown option: $1"
        print_usage
        exit 1
        ;;
esac

echo ""
echo "============================================"
echo "  Teardown Complete"
echo "============================================"
echo ""
echo "  To redeploy:"
echo "    ./scripts/deploy-to-minikube.sh"
echo ""
