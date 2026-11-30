#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}/.."

echo "===================================================================="
echo "  Project Valhalla (HLA-4 RTI) - Full Verification & Test Suite"
echo "===================================================================="

echo "[1/4] Checking gofmt formatting and LF line endings (go run ./scripts/tools/gofmtcheck)"
go run ./scripts/tools/gofmtcheck

echo "[2/4] Running go vet ./..."
go vet ./...

echo "[3/4] Running go build ./..."
go build ./...

echo "[4/4] Running go test -race -count=1 -cover ./..."
go test -race -count=1 -cover ./...

echo ""
echo "===================================================================="
echo "  ALL VERIFICATION GATES PASSED (0 vet warnings, 0 data races)"
echo "===================================================================="
