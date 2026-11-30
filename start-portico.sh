#!/usr/bin/env bash
# Starts the central executive of the reference Portico 3.0.0 (TECHNICAL-MEMORY.md, TM-008 and TM-009).
#
# Usage:
#   ./start-portico.sh
#   RTI_HOME=/other/portico JAVA_HOME=/other/jdk ./start-portico.sh
#
# Environment variables (optional):
#   RTI_HOME   Portico installation (default: ../portico-2.2.0, relative to the folder of this script,
#              that is, the portico-2.2.0 folder next to this repository in the workspace; the folder
#              is named 2.2.0, but the version is 3.0.0)
#   JAVA_HOME  JDK used to run Portico (default: C:/jdk-22)
#
# What it does:
#   - Checks RTI_HOME/lib/portico.jar, RTI_HOME/RTI.rid and the java of JAVA_HOME; exits with 2 and a
#     message if any of them is missing.
#   - Reads the tcp-server port from RTI.rid; refuses to start (exit 1) if it is already listening
#     (another executive or valhalla-crc, which uses the same port 52295 by default).
#   - Runs, from RTI_HOME, "$JAVA_HOME/bin/java" -jar lib/portico.jar rti. It is the command of the
#     installation bin/rtiexec, which does not work here because it points to jre/, a Linux runtime.
#   - When the port starts listening, prints the line VALHALLA_LIVE_PORTICO_ADDR=<address>:<port>
#     to use with scripts/test-live-portico.sh.
#   - The executive runs in the foreground; Ctrl+C stops it. The output is Portico's own.
set -uo pipefail

RTI_HOME="${RTI_HOME:-$(cd "$(dirname "$0")/.." && pwd)/portico-2.2.0}"
JAVA_HOME="${JAVA_HOME:-C:/jdk-22}"

fail() { echo "start-portico: $*" >&2; exit 2; }

[ -d "$RTI_HOME" ] || fail "RTI_HOME does not exist: $RTI_HOME (set RTI_HOME to the Portico installation folder)"
[ -f "$RTI_HOME/lib/portico.jar" ] || fail "$RTI_HOME/lib/portico.jar not found (does RTI_HOME point to a Portico installation?)"
[ -f "$RTI_HOME/RTI.rid" ] || fail "$RTI_HOME/RTI.rid not found"
JAVA="$JAVA_HOME/bin/java"
if [ ! -f "$JAVA" ] && [ ! -f "$JAVA.exe" ]; then
	fail "java not found in $JAVA_HOME/bin (set JAVA_HOME to a JDK folder)"
fi

# tcp-server port, ignoring lines commented with '#'.
PORT="$(grep -E '^[^#]*<tcp-server ' "$RTI_HOME/RTI.rid" | head -n 1 | grep -oE 'port="[0-9]+"' | grep -oE '[0-9]+')"
[ -n "$PORT" ] || fail "<tcp-server> port not found in $RTI_HOME/RTI.rid"

listen_addr() {
	netstat -an 2>/dev/null | grep -E 'LISTEN' | grep -oE "([0-9]{1,3}\.){3}[0-9]{1,3}:$1\b" | head -n 1
}

if busy="$(listen_addr "$PORT")" && [ -n "$busy" ]; then
	echo "start-portico: port $PORT is already listening on $busy (another Portico executive or valhalla-crc?)." >&2
	exit 1
fi

echo "start-portico: RTI_HOME=$RTI_HOME"
echo "start-portico: JAVA_HOME=$JAVA_HOME"
echo "start-portico: starting the executive (port $PORT from RTI.rid); Ctrl+C stops it."

cd "$RTI_HOME" || fail "could not enter $RTI_HOME"
"$JAVA" -jar lib/portico.jar rti &
pid=$!
trap 'kill "$pid" 2>/dev/null' INT TERM

announced=0
for _ in $(seq 1 120); do
	if ! kill -0 "$pid" 2>/dev/null; then
		break
	fi
	addr="$(listen_addr "$PORT")"
	if [ -n "$addr" ]; then
		echo ""
		echo "start-portico: executive listening on $addr"
		echo "start-portico: use  VALHALLA_LIVE_PORTICO_ADDR=$addr"
		echo ""
		announced=1
		break
	fi
	sleep 0.5
done
if [ "$announced" -eq 0 ] && kill -0 "$pid" 2>/dev/null; then
	echo "start-portico: WARNING: port $PORT did not start listening within 60 s; see the Portico output above." >&2
fi

wait "$pid"
rc=$?
echo "start-portico: the executive finished (exit code $rc)."
exit "$rc"
