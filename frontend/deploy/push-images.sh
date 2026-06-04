#!/usr/bin/env bash
# Build, tag, and push kanasensei images to a private registry on the VPS.
#
# Run from the frontend repo root (monorepo: kanasensei/frontend):
#   ./deploy/push-images.sh
#
# Override defaults:
#   REGISTRY=registry.example.com:5000 TAG=v1.0 ./deploy/push-images.sh
#   API_CONTEXT=../api ./deploy/push-images.sh api
#
# Prerequisites (on the machine that runs this script):
#   - Docker daemon has REGISTRY in "insecure-registries" if using plain HTTP
#   - docker login "$REGISTRY"  (if the registry requires auth)
#
set -euo pipefail

REGISTRY="${REGISTRY:-registry.example.com:5000}"
# Path prefix inside the registry (your earlier pushes used wsl/…)
# IMAGE_PREFIX="${IMAGE_PREFIX:-wsl}"
TAG="${TAG:-latest}"
VITE_API_URL="${VITE_API_URL:-https://api.kanasensei.ru}"

# Golang API lives in a separate repo; set path or skip with: ./deploy/push-images.sh nginx frontend
API_CONTEXT="${API_CONTEXT:-../api}"
API_DOCKERFILE="${API_DOCKERFILE:-Dockerfile}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

registry_image() {
  local name="$1"
  # echo "${REGISTRY}/${IMAGE_PREFIX}/${name}:${TAG}"
  echo "${REGISTRY}/${name}:${TAG}"
}

build_nginx_proxy() {
  local img
  img="$(registry_image kanasensei-nginx-proxy)"
  echo "==> build $img"
  docker build -f deploy/nginx-proxy/Dockerfile -t "$img" .
}

build_frontend() {
  local img
  img="$(registry_image kanasensei-frontend)"
  echo "==> build $img (VITE_API_URL=$VITE_API_URL)"
  docker build -f deploy/frontend/Dockerfile \
    --build-arg "VITE_API_URL=${VITE_API_URL}" \
    -t "$img" .
}

build_api() {
  local img
  img="$(registry_image kanasensei-api)"
  if [[ ! -d "$API_CONTEXT" ]]; then
    echo "error: API_CONTEXT not found: $API_CONTEXT" >&2
    echo "  set API_CONTEXT to your golang repo or run: $0 nginx frontend" >&2
    exit 1
  fi
  echo "==> build $img from $API_CONTEXT"
  docker build -f "${API_CONTEXT}/${API_DOCKERFILE}" -t "$img" "$API_CONTEXT"
}

push_image() {
  local name="$1"
  local img
  img="$(registry_image "$name")"
  echo "==> push $img"
  docker push "$img"
}

usage() {
  cat <<EOF
Usage: $(basename "$0") [nginx|frontend|api|all]

  nginx     kanasensei-nginx-proxy
  frontend  kanasensei-frontend (Vue build)
  api       kanasensei-api (golang; needs API_CONTEXT)
  all       all three (default)

Environment:
  REGISTRY       default: ${REGISTRY}
  TAG            default: ${TAG}
  VITE_API_URL   default: ${VITE_API_URL}
  API_CONTEXT    default: ${API_CONTEXT}
EOF
}
  # IMAGE_PREFIX   default: ${IMAGE_PREFIX}

TARGETS=()
if [[ $# -eq 0 ]]; then
  TARGETS=(nginx frontend api)
else
  for arg in "$@"; do
    case "$arg" in
      nginx|frontend|api|all) ;;
      -h|--help) usage; exit 0 ;;
      *) echo "unknown target: $arg" >&2; usage; exit 1 ;;
    esac
  done
  if [[ "$1" == "all" ]]; then
    TARGETS=(nginx frontend api)
  else
    TARGETS=("$@")
  fi
fi

# echo "Registry: ${REGISTRY}/${IMAGE_PREFIX}/…:${TAG}"
echo "Registry: ${REGISTRY}/…:${TAG}"
echo "Repo root: $ROOT"
echo

for t in "${TARGETS[@]}"; do
  case "$t" in
    nginx)    build_nginx_proxy ;;
    frontend) build_frontend ;;
    api)      build_api ;;
  esac
done

echo
for t in "${TARGETS[@]}"; do
  case "$t" in
    nginx)    push_image kanasensei-nginx-proxy ;;
    frontend) push_image kanasensei-frontend ;;
    api)      push_image kanasensei-api ;;
  esac
done

echo
echo "Done. On the VPS, set compose image lines to:"
for t in "${TARGETS[@]}"; do
  case "$t" in
    nginx)    echo "  nginx-proxy: $(registry_image kanasensei-nginx-proxy)" ;;
    frontend) echo "  frontend:    $(registry_image kanasensei-frontend)" ;;
    api)      echo "  api:         $(registry_image kanasensei-api)" ;;
  esac
done
echo
echo "  docker compose pull && docker compose up -d"
