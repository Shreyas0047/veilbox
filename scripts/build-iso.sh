#!/usr/bin/env bash
# Veilbox Linux — Fedora Live ISO Builder
# Wraps livemedia-creator in a containerized or native Fedora environment

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(dirname "$SCRIPT_DIR")"
OUTPUT_DIR="${OUTPUT_DIR:-$REPO_DIR/output}"
KS_FILE="${REPO_DIR}/kickstart/veilbox.ks"
ISO_NAME="veilbox-1.0-x86_64.iso"

echo "╔════════════════════════════════════════════════════════════════╗"
echo "║              Veilbox Linux — ISO Build Pipeline                ║"
echo "╚════════════════════════════════════════════════════════════════╝"

mkdir -p "$OUTPUT_DIR"

# 1. Compile the Veilbox CLI binary
echo "==> Building Veilbox platform binary..."
(cd "$REPO_DIR" && make build)

# 2. Check for container engine
CONTAINER_RUNTIME=""
if command -v podman &>/dev/null; then
    CONTAINER_RUNTIME="podman"
elif command -v docker &>/dev/null; then
    CONTAINER_RUNTIME="docker"
fi

if [ -n "$CONTAINER_RUNTIME" ]; then
    echo "==> Using $CONTAINER_RUNTIME to run livemedia-creator in Fedora container..."
    $CONTAINER_RUNTIME run --rm --privileged \
        -v "${REPO_DIR}:/veilbox:z" \
        -v "${OUTPUT_DIR}:/output:z" \
        registry.fedoraproject.org/fedora:41 \
        bash -c "
            dnf install -y lorax anaconda-tui && \
            rm -rf /output/build && \
            livemedia-creator \
                --make-iso \
                --no-virt \
                --ks=/veilbox/kickstart/veilbox.ks \
                --resultdir=/output/build \
                --project='Veilbox' \
                --releasever=41 \
                --volid='Veilbox-1' && \
            mv /output/build/*.iso /output/veilbox-1.0-x86_64.iso
        "
else
    echo "==> Running livemedia-creator natively on host..."
    if ! command -v livemedia-creator &>/dev/null; then
        echo "ERROR: livemedia-creator is required to build the ISO directly." >&2
        echo "Please install it: sudo dnf install lorax" >&2
        exit 1
    fi

    rm -rf "$OUTPUT_DIR/build"
    sudo livemedia-creator \
        --make-iso \
        --no-virt \
        --ks="$KS_FILE" \
        --resultdir="$OUTPUT_DIR/build" \
        --project="Veilbox" \
        --releasever=41 \
        --volid="Veilbox-1"
    mv "$OUTPUT_DIR"/build/*.iso "$OUTPUT_DIR/$ISO_NAME"
fi

echo "==> ISO Build finished! Output located in: $OUTPUT_DIR"
