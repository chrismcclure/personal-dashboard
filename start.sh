#!/usr/bin/env bash
# Implements: CORE-016, CORE-017
# Spec: docs/specs/0001-dashboard-foundation.md
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export ROOT
# shellcheck source=scripts/runtime.sh
source "$ROOT/scripts/runtime.sh"
start_main
