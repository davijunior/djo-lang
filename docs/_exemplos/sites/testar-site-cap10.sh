#!/usr/bin/env bash
# Teste do capítulo 10: `djo spec` roda em processo, sem abrir porta nem servidor.
#   ./testar-site-cap10.sh /caminho/do/djo
set -u
bin="${1:?uso: $0 /caminho/do/djo}"; cd "$(dirname "$0")/cap10"; falha=0
ck(){ if [ "$2" == "$3" ]; then echo "OK     $1"; else echo "FALHOU $1: esperado [$2] veio [$3]"; falha=1; fi; }
GOMAXPROCS=2 "$bin" spec >/tmp/cap10.out 2>&1; ck "suite passa (codigo 0)" 0 $?
ck "6 specs" "6 specs, 0 falhas, 0 erros, 0 pulados" "$(grep -o '^[0-9]* specs, [0-9]* falhas, [0-9]* erros, [0-9]* pulados' /tmp/cap10.out)"
GOMAXPROCS=2 "$bin" spec falhas >/tmp/cap10f.out 2>&1; ck "falhas: codigo 1" 1 $?
ck "falhas: 2 falhas, 1 erro, 1 pulado" "5 specs, 2 falhas, 1 erro, 1 pulado" "$(grep -o "^[0-9]* specs, 2 falhas, 1 erro, 1 pulado" /tmp/cap10f.out)"
ck "falhas: esperado/recebido" "esperado: 2 recebido: 1" "$(grep -o 'esperado: 2\|recebido: 1' /tmp/cap10f.out | tr '\n' ' ' | sed 's/ $//')"
GOMAXPROCS=2 "$bin" spec -e vazio >/tmp/cap10e.out 2>&1; ck "-e vazio: 2 specs" "2 specs, 0 falhas, 0 erros, 0 pulados" "$(grep -o '^[0-9]* specs, [0-9]* falhas, [0-9]* erros, [0-9]* pulados' /tmp/cap10e.out)"
ck "banco do projeto intocado" nao "$([ -e tarefas.db ] && echo sim || echo nao)"
rm -f /tmp/cap10.out /tmp/cap10f.out /tmp/cap10e.out
exit $falha
