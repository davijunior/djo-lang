#!/usr/bin/env bash
# Teste do capítulo 9 (precisa de servidor): `djo serve -dev` em 127.0.0.1, porta alta, por poucos segundos.
#   ./testar-site-cap09.sh /caminho/do/djo [porta]
# Só rode com o OK do Davi para abrir o servidor. Cria e apaga sites/cap09/usuarios.db.
set -u
bin="${1:?uso: $0 /caminho/do/djo [porta]}"; porta="${2:-18083}"
cd "$(dirname "$0")/cap09"; rm -f usuarios.db
B="http://127.0.0.1:$porta"; falha=0
GOMAXPROCS=2 "$bin" serve -dev -addr "127.0.0.1:$porta" . >/dev/null 2>&1 & pid=$!
trap 'kill $pid 2>/dev/null; rm -f usuarios.db usuarios.db-*; rm -f "$jar"' EXIT; sleep 2
ck(){ if [ "$2" == "$3" ]; then echo "OK     $1"; else echo "FALHOU $1: esperado [$2] veio [$3]"; falha=1; fi; }
code(){ curl -s -o /dev/null -w '%{http_code}' --max-time 30 "$@"; }
# cl: UMA requisição; imprime "código Location" (repetir um POST usaria um token já gasto)
cl(){ curl -s -o /dev/null -D - -w 'CODE=%{http_code}\n' --max-time 30 "$@" | awk -F'[: ]+' '/^CODE=/{c=substr($0,6)} tolower($1)=="location"{l=$2} END{print c, l}' | tr -d '\r'; }
tok(){ sed -n 's/.*name="_token" value="\([^"]*\)".*/\1/p'; }
sid(){ awk '$6=="djo_sid"{print $7}' "$jar"; }
jar="$(mktemp)"
ck "instalar"             pronto "$(curl -s --max-time 30 $B/instalar)"
ck "painel sem login"     "302 /login" "$(cl $B/painel)"
curl -s -c "$jar" -b "$jar" $B/login >/dev/null; T=$(curl -s -c "$jar" -b "$jar" $B/login | tok); S1=$(sid)
ck "login sem token"      403 "$(code -b "$jar" -d 'nome=ana&senha=senha-de-teste' $B/login)"
ck "senha errada"         401 "$(code -b "$jar" -c "$jar" -d "_token=$T&nome=ana&senha=errada" $B/login)"
ck "usuario inexistente"  401 "$(code -b "$jar" -c "$jar" -d "_token=$T&nome=zé&senha=x" $B/login)"
ck "login certo"          "302 /painel" "$(cl -b "$jar" -c "$jar" -d "_token=$T&nome=ana&senha=senha-de-teste" $B/login)"
S2=$(sid); [ -n "$S1" ] && [ "$S1" != "$S2" ] && ck "cookie trocou (renew)" sim sim || ck "cookie trocou (renew)" sim "não (antes=[$S1] depois=[$S2])"
ck "painel logado"        "<h1>Olá, ana</h1>" "$(curl -s -b "$jar" $B/painel | grep -o '<h1>.*</h1>')"
T2=$(curl -s -b "$jar" -c "$jar" $B/painel | tok)
ck "sair sem token"       403 "$(code -b "$jar" -X POST $B/sair)"
ck "sair"                 "302 /login" "$(cl -b "$jar" -c "$jar" -d "_token=$T2" $B/sair)"
ck "painel depois de sair" "302 /login" "$(cl -b "$jar" $B/painel)"
exit $falha
