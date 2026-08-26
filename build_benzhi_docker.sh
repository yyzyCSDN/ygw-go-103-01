#!/usr/bin/env bash
set -euo pipefail
repo="$(cd "$(dirname "$0")" && pwd)"
image="pharmacipsip:local"
docker build -f "$repo/benzhi.Dockerfile" -t "$image" "$repo"
echo "built $image"
