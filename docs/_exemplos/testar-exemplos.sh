#!/usr/bin/env bash
# Roda cada exemplo .djo desta pasta e compara com a saída esperada.
#
#   ./testar-exemplos.sh /caminho/do/djo [commit-da-homologation] [pasta-de-exemplos]
#
# Formato do exemplo: o código, e no fim um bloco que começa com a linha
# "// saída:" seguido de linhas "// texto" (a saída esperada, stdout + stderr).
# Em template (.djo.html) o bloco é "{# saída:" ... "#}" (comentário do template), com o texto cru.
# Arquivos que começam com _ são pedaços de include e não são rodados.
# O bloco não faz parte do programa (é comentário). Linha vazia esperada: "//".
# Gera relatorio.txt com a versão do djo, o commit e o resultado de cada exemplo.
# Roda scripts e templates; não abre servidor. Exemplos de banco usam SQLite em arquivos .db desta pasta, apagados ao fim.
set -u
pasta="${3:-$(dirname "$0")}"
cd "$pasta"
bin="${1:?uso: $0 /caminho/do/djo [commit]}"
commit="${2:-desconhecido}"
data="$(date +%F)"
versao="$("$bin" version 2>&1 | head -1)"
ok=0; falha=0
{
  echo "djo: $versao"
  echo "commit da homologation: $commit"
  echo "data: $data"
  echo
} > relatorio.txt
rm -f ./*.db ./*.db-shm ./*.db-wal
for f in *.djo *.djo.html; do
  [ -e "$f" ] || continue
  case "$f" in _*) continue ;; esac   # pedaços reutilizáveis (include) não são exemplos
  case "$f" in
    *.djo.html) # template: o esperado fica entre "{# saída:" e "#}"
      esperado="$(awk '/^\{# saída:$/{on=1; next} /^#\}$/{on=0} on' "$f")" ;;
    *) esperado="$(awk '/^\/\/ saída:$/{on=1; next} on' "$f" | sed 's#^// \{0,1\}##')" ;;
  esac
  obtido="$(GOMAXPROCS=2 timeout 20 "$bin" "$f" 2>&1)"
  if [ "$esperado" == "$obtido" ]; then
    echo "OK     $f" >> relatorio.txt; ok=$((ok+1))
  else
    echo "FALHOU $f" >> relatorio.txt; falha=$((falha+1))
    diff <(echo "$esperado") <(echo "$obtido") | sed 's/^/    /' >> relatorio.txt
  fi
done
rm -f ./*.db ./*.db-shm ./*.db-wal   # bancos SQLite criados pelos exemplos
echo >> relatorio.txt; echo "$ok ok, $falha falharam" >> relatorio.txt
cat relatorio.txt
[ "$falha" -eq 0 ]
