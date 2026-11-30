#!/usr/bin/env bash
# Live test against a real Portico executive (Sprint 0 decision D5; gates of Sprints 4 and 13).
#
# Usage:
#   VALHALLA_LIVE_PORTICO_ADDR=host:port scripts/test-live-portico.sh
#
# Runs TestIntegration_LivePortico_* in test/integration with PORTICO_LIVE_TEST=true. Fails when the
# variable is not set, when the test fails, when it is skipped or when no live test passes: this
# command never exits 0 unless the live test really ran.
#
# Setup (reference Portico 3.0.0, installed in folder portico-2.2.0: TECHNICAL-MEMORY.md, TM-002 and TM-009):
#   1. Central executive, started from ../portico-2.2.0 (the portico-2.2.0 folder next to this
#      repository in the workspace), by ../portico-2.2.0/start-portico.sh, outside this repository:
#        "$JAVA_HOME/bin/java" -jar lib/portico.jar rti
#      (bin/rtiexec.bat of this installation points to jre/, a Java 11 runtime for Linux that does not
#      run on Windows; the command above is the rtiexec command with this machine's JDK). Listens on
#      SITE_LOCAL:52295 (installation RTI.rid). Port 52295 is also the valhalla-crc default: do not run
#      both at the same time.
#   2. Federation ExampleFederation: example federate of the Portico installation, from
#      ../portico-2.2.0/examples/java/ieee1516e, "windows.bat execute Federate1"
#      (or linux.sh; JAVA_HOME points to a JDK of this machine; java-ieee1516e.jar ships compiled and
#      "windows.bat compile" rebuilds it). The federate creates the federation, registers the
#      ReadyToRun point and waits for Enter; do not press Enter before the test finishes.
#   3. VALHALLA_LIVE_PORTICO_ADDR=<SITE_LOCAL address of this machine>:52295 and this script.
#   4. Afterwards: press Enter in the federate (it finishes and destroys the federation) and stop rtiexec.
#
# Exit code: 0 only when the live test ran and passed; 2 without the variable; 1 otherwise.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}/.."

if [ -z "${VALHALLA_LIVE_PORTICO_ADDR:-}" ]; then
	echo "test-live-portico: set VALHALLA_LIVE_PORTICO_ADDR=host:port of the Portico executive (see the header of this script)." >&2
	exit 2
fi

out="$(mktemp)"
trap 'rm -f "$out"' EXIT

set +e
PORTICO_LIVE_TEST=true go test -race -count=1 -v -run '^TestIntegration_LivePortico_' ./test/integration/ 2>&1 | tee "$out"
rc=${PIPESTATUS[0]}
set -e

if grep -q -- '--- SKIP' "$out"; then
	echo "test-live-portico: FAILED: the live test was skipped." >&2
	exit 1
fi
if ! grep -q -- '--- PASS: TestIntegration_LivePortico_' "$out"; then
	echo "test-live-portico: FAILED: no live test passed." >&2
	[ "$rc" -eq 0 ] && rc=1
	exit "$rc"
fi
exit "$rc"
