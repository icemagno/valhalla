#!/usr/bin/env bash
# Suíte em quarentena conformance_pending (PLANO-HLA-EVOLVED.md, seção 6.6).
#
# Uso: scripts/test-conformance-pending.sh [-v]
#   -v  mostra em stderr a saída bruta do go vet e do go test
#
# Executa a ferramenta interna scripts/tools/pendingsuite com "go run" (nenhum binário é gerado).
# Código de saída: 0 quando as regras da 6.6 valem e tudo compila (falhas dos testes em quarentena
# são esperadas; teste que passa inesperadamente é destacado no relatório); diferente de 0 em
# violação de regra, erro de compilação, falha do go vet, teste pulado ou sem resultado.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}/.."

exec go run ./scripts/tools/pendingsuite "$@"
