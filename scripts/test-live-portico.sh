#!/usr/bin/env bash
# Teste ao vivo contra um executivo Portico real (decisão D5 da Sprint 0; portões das Sprints 4 e 13).
#
# Uso:
#   VALHALLA_LIVE_PORTICO_ADDR=host:porta scripts/test-live-portico.sh
#
# Roda TestIntegration_LivePortico_* de test/integration com PORTICO_LIVE_TEST=true. Falha se a
# variável não estiver definida, se o teste falhar, se for pulado ou se nenhum teste ao vivo passar:
# este comando nunca termina em 0 sem o teste ter rodado de verdade.
#
# Preparação (Portico de referência 3.0.0, instalado na pasta portico-2.2.0: TECHNICAL-MEMORY.md, TM-002 e TM-009):
#   1. Executivo central, a partir de C:\Magno\Projetos\portico\portico-2.2.0:
#        "$JAVA_HOME/bin/java" -jar lib/portico.jar rti
#      (o bin/rtiexec.bat da instalação aponta para jre/, que é uma JRE 11 para Linux e não roda no
#      Windows; o comando acima é o mesmo do rtiexec, com o JDK da máquina). Escuta em SITE_LOCAL:52295
#      (RTI.rid da instalação). A porta 52295 é também a padrão do valhalla-crc: não rode os dois juntos.
#   2. Federação ExampleFederation: federado de exemplo da instalação do Portico, a partir de
#      C:\Magno\Projetos\portico\portico-2.2.0\examples\java\ieee1516e, "windows.bat execute Federado1"
#      (ou linux.sh; JAVA_HOME aponta para um JDK da máquina; o java-ieee1516e.jar já vem compilado e
#      "windows.bat compile" o refaz). O federado cria a federação, registra o ponto ReadyToRun e espera Enter;
#      não pressione Enter antes de o teste terminar.
#   3. VALHALLA_LIVE_PORTICO_ADDR=<endereço SITE_LOCAL da máquina>:52295 e este script.
#   4. Depois: Enter no federado (ele conclui e destrói a federação) e encerre o rtiexec.
#
# Código de saída: 0 só com o teste ao vivo executado e aprovado; 2 sem a variável; 1 nos demais casos.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}/.."

if [ -z "${VALHALLA_LIVE_PORTICO_ADDR:-}" ]; then
	echo "test-live-portico: defina VALHALLA_LIVE_PORTICO_ADDR=host:porta do executivo Portico (veja o cabeçalho deste script)." >&2
	exit 2
fi

out="$(mktemp)"
trap 'rm -f "$out"' EXIT

set +e
PORTICO_LIVE_TEST=true go test -race -count=1 -v -run '^TestIntegration_LivePortico_' ./test/integration/ 2>&1 | tee "$out"
rc=${PIPESTATUS[0]}
set -e

if grep -q -- '--- SKIP' "$out"; then
	echo "test-live-portico: FALHA: o teste ao vivo foi pulado." >&2
	exit 1
fi
if ! grep -q -- '--- PASS: TestIntegration_LivePortico_' "$out"; then
	echo "test-live-portico: FALHA: nenhum teste ao vivo passou." >&2
	[ "$rc" -eq 0 ] && rc=1
	exit "$rc"
fi
exit "$rc"
