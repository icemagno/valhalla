#!/usr/bin/env bash
# Inicia o executivo central do Portico 3.0.0 de referência (TECHNICAL-MEMORY.md, TM-008 e TM-009).
#
# Uso:
#   ./start-portico.sh
#   RTI_HOME=/outro/portico JAVA_HOME=/outro/jdk ./start-portico.sh
#
# Variáveis de ambiente (opcionais):
#   RTI_HOME   instalação do Portico (padrão: C:/Magno/Projetos/portico/portico-2.2.0; a pasta tem nome
#              de 2.2.0, mas a versão é a 3.0.0)
#   JAVA_HOME  JDK usado para rodar o Portico (padrão: C:/jdk-22)
#
# O que faz:
#   - Confere RTI_HOME/lib/portico.jar, RTI_HOME/RTI.rid e o java de JAVA_HOME; sai com 2 e mensagem
#     se algum não existir.
#   - Lê a porta do tcp-server no RTI.rid; recusa iniciar (saída 1) se ela já estiver em escuta
#     (outro executivo ou o valhalla-crc, que usa a mesma porta 52295 por padrão).
#   - Executa, a partir de RTI_HOME, "$JAVA_HOME/bin/java" -jar lib/portico.jar rti. É o comando do
#     bin/rtiexec da instalação, que não serve aqui porque aponta para jre/, uma JRE de Linux.
#   - Quando a porta entra em escuta, mostra a linha VALHALLA_LIVE_PORTICO_ADDR=<endereço>:<porta>
#     para usar com scripts/test-live-portico.sh.
#   - O executivo fica em primeiro plano; Ctrl+C encerra. A saída é a do próprio Portico.
set -uo pipefail

RTI_HOME="${RTI_HOME:-C:/Magno/Projetos/portico/portico-2.2.0}"
JAVA_HOME="${JAVA_HOME:-C:/jdk-22}"

fail() { echo "start-portico: $*" >&2; exit 2; }

[ -d "$RTI_HOME" ] || fail "RTI_HOME não existe: $RTI_HOME (defina RTI_HOME com a pasta de instalação do Portico)"
[ -f "$RTI_HOME/lib/portico.jar" ] || fail "não encontrei $RTI_HOME/lib/portico.jar (RTI_HOME aponta para uma instalação do Portico?)"
[ -f "$RTI_HOME/RTI.rid" ] || fail "não encontrei $RTI_HOME/RTI.rid"
JAVA="$JAVA_HOME/bin/java"
if [ ! -f "$JAVA" ] && [ ! -f "$JAVA.exe" ]; then
	fail "não encontrei o java em $JAVA_HOME/bin (defina JAVA_HOME com a pasta de um JDK)"
fi

# Porta do tcp-server, ignorando linhas comentadas com '#'.
PORT="$(grep -E '^[^#]*<tcp-server ' "$RTI_HOME/RTI.rid" | head -n 1 | grep -oE 'port="[0-9]+"' | grep -oE '[0-9]+')"
[ -n "$PORT" ] || fail "não encontrei a porta do <tcp-server> em $RTI_HOME/RTI.rid"

listen_addr() {
	netstat -an 2>/dev/null | grep -E 'LISTEN' | grep -oE "([0-9]{1,3}\.){3}[0-9]{1,3}:$1\b" | head -n 1
}

if busy="$(listen_addr "$PORT")" && [ -n "$busy" ]; then
	echo "start-portico: a porta $PORT já está em escuta em $busy (outro executivo Portico ou o valhalla-crc?)." >&2
	exit 1
fi

echo "start-portico: RTI_HOME=$RTI_HOME"
echo "start-portico: JAVA_HOME=$JAVA_HOME"
echo "start-portico: iniciando o executivo (porta $PORT do RTI.rid); Ctrl+C encerra."

cd "$RTI_HOME" || fail "não consegui entrar em $RTI_HOME"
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
		echo "start-portico: executivo em escuta em $addr"
		echo "start-portico: use  VALHALLA_LIVE_PORTICO_ADDR=$addr"
		echo ""
		announced=1
		break
	fi
	sleep 0.5
done
if [ "$announced" -eq 0 ] && kill -0 "$pid" 2>/dev/null; then
	echo "start-portico: AVISO: a porta $PORT não entrou em escuta em 60 s; veja a saída do Portico acima." >&2
fi

wait "$pid"
rc=$?
echo "start-portico: o executivo terminou (código $rc)."
exit "$rc"
