#!/usr/bin/env bash
# Go + sanitizer unit tests. Run before any container starts so a unit
# failure costs seconds, not a Foundry boot.
set -euo pipefail
REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
(cd "$REPO_DIR/go-relay" && go test ./...) || { echo "ERROR: go tests failed" >&2; exit 1; }
(cd "$REPO_DIR" && pnpm -s test:unit) || { echo "ERROR: unit tests failed" >&2; exit 1; }
