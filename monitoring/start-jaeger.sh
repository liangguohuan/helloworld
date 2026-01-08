#!/bin/bash

# Jaeger Quick Start Script
# This script helps you quickly start Jaeger for distributed tracing

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Function to print colored messages
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check if Docker is installed and running
check_docker() {
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed. Please install Docker first."
        exit 1
    fi

    if ! docker info &> /dev/null; then
        print_error "Docker daemon is not running. Please start Docker."
        exit 1
    fi

    print_info "Docker is installed and running ✓"
}

# Function to check if port is available
check_port() {
    local port=$1
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1 ; then
        return 1
    else
        return 0
    fi
}

# Function to check required ports
check_ports() {
    print_info "Checking required ports..."

    local ports=(16686 4318 4317)
    local all_available=true

    for port in "${ports[@]}"; do
        if ! check_port $port; then
            print_warn "Port $port is already in use"
            all_available=false
        fi
    done

    if [ "$all_available" = false ]; then
        print_warn "Some ports are in use. This may cause conflicts."
        read -p "Do you want to continue? (y/n) " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            exit 1
        fi
    else
        print_info "All required ports are available ✓"
    fi
}

# Function to start Jaeger
start_jaeger() {
    print_info "Starting Jaeger..."

    cd "$SCRIPT_DIR"

    if [ -f "docker-compose.yml" ]; then
        docker-compose up -d jaeger
    else
        print_error "docker-compose.yml not found in $SCRIPT_DIR"
        exit 1
    fi

    print_info "Waiting for Jaeger to be ready..."
    sleep 5

    # Check if Jaeger is running
    if docker ps | grep -q jaeger; then
        print_info "Jaeger started successfully ✓"
    else
        print_error "Failed to start Jaeger"
        docker-compose logs jaeger
        exit 1
    fi
}

# Function to stop Jaeger
stop_jaeger() {
    print_info "Stopping Jaeger..."

    cd "$SCRIPT_DIR"

    if [ -f "docker-compose.yml" ]; then
        docker-compose stop jaeger
        print_info "Jaeger stopped ✓"
    else
        print_error "docker-compose.yml not found"
        exit 1
    fi
}

# Function to show Jaeger status
status_jaeger() {
    print_info "Checking Jaeger status..."

    if docker ps | grep -q jaeger; then
        print_info "Jaeger is running ✓"
        echo
        docker ps | grep jaeger
        echo
        print_info "Jaeger UI: http://localhost:16686"
        print_info "OTLP HTTP Endpoint: http://localhost:4318"
        print_info "OTLP gRPC Endpoint: http://localhost:4317"
    else
        print_warn "Jaeger is not running"
        return 1
    fi
}

# Function to show Jaeger logs
logs_jaeger() {
    cd "$SCRIPT_DIR"
    docker-compose logs -f jaeger
}

# Function to restart Jaeger
restart_jaeger() {
    stop_jaeger
    sleep 2
    start_jaeger
}

# Function to show help
show_help() {
    cat << EOF
Jaeger Quick Start Script

Usage: $0 [command]

Commands:
    start       Start Jaeger (default)
    stop        Stop Jaeger
    restart     Restart Jaeger
    status      Show Jaeger status
    logs        Show Jaeger logs (follow mode)
    open        Open Jaeger UI in browser
    health      Check Jaeger health
    clean       Stop and remove all Jaeger data
    help        Show this help message

Examples:
    $0 start        # Start Jaeger
    $0 status       # Check if Jaeger is running
    $0 logs         # View Jaeger logs
    $0 open         # Open Jaeger UI in browser

After starting Jaeger:
    - Jaeger UI: http://localhost:16686
    - OTLP HTTP: http://localhost:4318
    - OTLP gRPC: http://localhost:4317

Services in Jaeger UI:
    - helloworld            (Main service)
    - helloworld-sql        (SQL queries)
    - helloworld-cron       (Cron jobs)
    - helloworld-business   (Business logic)

EOF
}

# Function to open Jaeger UI
open_ui() {
    if ! status_jaeger &> /dev/null; then
        print_error "Jaeger is not running. Start it first with: $0 start"
        exit 1
    fi

    print_info "Opening Jaeger UI in browser..."

    case "$(uname -s)" in
        Darwin*)
            open http://localhost:16686
            ;;
        Linux*)
            if command -v xdg-open &> /dev/null; then
                xdg-open http://localhost:16686
            else
                print_warn "Please open http://localhost:16686 in your browser"
            fi
            ;;
        MINGW*|MSYS*|CYGWIN*)
            start http://localhost:16686
            ;;
        *)
            print_warn "Please open http://localhost:16686 in your browser"
            ;;
    esac
}

# Function to check Jaeger health
check_health() {
    print_info "Checking Jaeger health..."

    if ! status_jaeger &> /dev/null; then
        print_error "Jaeger is not running"
        exit 1
    fi

    # Check health endpoint
    if curl -sf http://localhost:14269/ > /dev/null; then
        print_info "Jaeger health check passed ✓"

        # Show some stats
        echo
        print_info "Jaeger metrics available at: http://localhost:14269/metrics"

        # Try to get basic info
        if command -v jq &> /dev/null; then
            echo
            print_info "Sampling strategies:"
            curl -s http://localhost:14268/sampling?service=helloworld | jq '.'
        fi
    else
        print_error "Jaeger health check failed"
        exit 1
    fi
}

# Function to clean all Jaeger data
clean_jaeger() {
    print_warn "This will stop Jaeger and remove all trace data!"
    read -p "Are you sure? (y/n) " -n 1 -r
    echo

    if [[ $REPLY =~ ^[Yy]$ ]]; then
        cd "$SCRIPT_DIR"

        # Stop and remove Jaeger container and volumes
        docker-compose stop jaeger
        docker-compose rm -f jaeger

        print_info "Jaeger data cleaned ✓"
    else
        print_info "Operation cancelled"
    fi
}

# Main script
main() {
    case "${1:-start}" in
        start)
            check_docker
            check_ports
            start_jaeger
            echo
            print_info "✨ Jaeger is ready!"
            print_info "🌐 Open Jaeger UI: http://localhost:16686"
            print_info "📡 OTLP HTTP Endpoint: localhost:4318"
            echo
            print_info "Tip: Use '$0 status' to check status"
            print_info "Tip: Use '$0 open' to open Jaeger UI"
            ;;
        stop)
            stop_jaeger
            ;;
        restart)
            restart_jaeger
            ;;
        status)
            status_jaeger
            ;;
        logs)
            logs_jaeger
            ;;
        open)
            open_ui
            ;;
        health)
            check_health
            ;;
        clean)
            clean_jaeger
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            print_error "Unknown command: $1"
            echo
            show_help
            exit 1
            ;;
    esac
}

# Run main function
main "$@"
