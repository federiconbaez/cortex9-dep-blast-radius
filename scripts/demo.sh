#!/usr/bin/env bash
# Demo de aceptación: ranking de riesgo de pasar money v1 → v2 en el monorepo de ejemplo y verificación contra
# los tests que se rompen de verdad (criterio: Spearman por paquete ≥ 0,7).
set -euo pipefail
bin="$(realpath "${1:?uso: demo.sh BIN}")"
cd "$(dirname "$0")/.."
echo "## blast verify (VTA), monorepo examples/shop, money v1 → v2"
(cd examples/shop && "$bin" verify -dep example.com/money -new ../money-v2 -churn none -top 8)
echo
echo "## aceptación y comparaciones (CHA, sin distinguir refactors)"
go test -count=1 -v -run TestRankingCorrelatesWithRealBreakage ./internal/acceptance/ | tee /tmp/blast-acceptance.txt | grep -E 'Spearman|^(--- |ok|FAIL)'
grep -q '^ok' /tmp/blast-acceptance.txt
