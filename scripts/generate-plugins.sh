#!/usr/bin/env bash
# Generate plugins/ from the narration agent team in specs/ with assistantkit.
#
# specs/ is the source; never edit plugins/ by hand.
#
# Usage:
#   ./scripts/generate-plugins.sh
#
# Requires the assistantkit CLI, or its source cloned beside this repository.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
ASSISTANTKIT_SRC="${PROJECT_ROOT}/../../plexusone/assistantkit"

if command -v assistantkit &> /dev/null; then
    assistantkit generate all \
        --specs="${PROJECT_ROOT}/specs" \
        --target=local \
        --output="${PROJECT_ROOT}"
elif [[ -d "$ASSISTANTKIT_SRC" ]]; then
    (cd "$ASSISTANTKIT_SRC" && go run ./cmd/assistantkit generate all \
        --specs="${PROJECT_ROOT}/specs" \
        --target=local \
        --output="${PROJECT_ROOT}")
else
    echo "Error: assistantkit not found. Install it with:"
    echo "  go install github.com/plexusone/assistantkit/cmd/assistantkit@latest"
    exit 1
fi
