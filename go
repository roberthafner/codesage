#!/bin/bash

set -euo pipefail

PROJECT_ROOT=$(git rev-parse --show-toplevel)
DEPLOYMENTS_DIR="$PROJECT_ROOT/deployments"
DOCKER_COMPOSE_FILE="$DEPLOYMENTS_DIR/docker-compose.yaml"

# Function to display help menu
show_help() {
    cat << EOF
Usage: $(basename "$0") [COMMAND]

Commands:
  up        Spin up the local dev environment (detached)
  down      Stop containers (prompts to remove volumes)
  build     Build the Docker image for the ingestion service
  help      Display this help message

EOF
}

case ${1:-} in
  up)
    # Spin up a local development environment with Docker Compose
    docker compose -f "$DOCKER_COMPOSE_FILE" up -d
    ;;

  down)
    # Tear down the local development environment
    echo "Do you want to delete volumes as well? (y/N)"
    read -r cleanup_volumes

    if [[ "$cleanup_volumes" =~ ^([yY][eE][sS]|[yY])$ ]]; then
        echo "Stopping containers and removing volumes..."
        docker compose -f "$DOCKER_COMPOSE_FILE" down -v --remove-orphans
    else
        echo "Stopping containers but keeping volumes."
        docker compose -f "$DOCKER_COMPOSE_FILE" down --remove-orphans
    fi
    ;;

  build)
    # Build the Docker image
    docker build -t ingestion-service .
    ;;

  help|--help|-h)
    show_help
    exit 0
    ;;
  *)
    show_help
    exit 1
esac
