#!/usr/bin/env bash
# Quarantine suite conformance_pending (PLANO-HLA-EVOLVED.md, section 6.6).
#
# Usage: scripts/test-conformance-pending.sh [-v]
#   -v  prints the raw go vet and go test output to stderr
#
# Runs the internal tool scripts/tools/pendingsuite with "go run" (no binary is produced).
# Exit code: 0 when the 6.6 rules hold and everything compiles (failures of quarantined tests are
# expected; a test that passes unexpectedly is highlighted in the report); non-zero on a rule
# violation, compile error, go vet failure, skipped test or test without result.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}/.."

exec go run ./scripts/tools/pendingsuite "$@"
