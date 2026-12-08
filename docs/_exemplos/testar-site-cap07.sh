#!/usr/bin/env bash
# Teste do capítulo 7 (precisa de servidor): abre `djo serve` em 127.0.0.1, porta alta, por poucos segundos.
#   ./testar-site-cap07.sh /caminho/do/djo [porta]
# Só rode com o OK do Davi para abrir o servidor.
set -u
bin="${1:?uso: $0 /caminho/do/djo [porta]}"; porta="${2:-18082}"
cd "$(dirname "$0")/sites/cap07"
B="http://127.0.0.1:$porta"; falha=0
GOMAXPROCS=2 "$bin" serve -dev -addr "127.0.0.1:$porta" . >/dev/null 2>&1 & pid=$!
trap 'kill $pid 2>/dev/null' EXIT; sleep 2
ck(){ if [ "$2" == "$3" ]; then echo "OK     $1"; else echo "FALHOU $1: esperado [$2] veio [$3]"; falha=1; fi; }
ck "/ visitante"   '<h1>Olá, visitante!</h1>' "$(curl -s $B/ | grep h1)"
ck "?nome=Ana"     '<h1>Olá, Ana!</h1>'       "$(curl -s "$B/?nome=Ana" | grep h1)"
ck "escapa"        '<h1>Olá, &lt;b&gt;Ana&lt;/b&gt;!</h1>' "$(curl -s "$B/?nome=%3Cb%3EAna%3C%2Fb%3E" | grep h1)"
ck "/sobre"        '<h1>Sobre</h1>' "$(curl -s $B/sobre)"
ck "/_topo 404"    404 "$(curl -s -o /dev/null -w '%{http_code}' $B/_topo)"
ck "/nada 404"     404 "$(curl -s -o /dev/null -w '%{http_code}' $B/nada)"
ck "css"           'body { color: #333; }' "$(curl -s $B/estilo.css)"
ck "[slug]"        'post: ola-mundo' "$(curl -s $B/posts/ola-mundo)"
ck "método POST"   'método: POST' "$(curl -s -X POST $B/metodo | head -1)"
jar="$(mktemp)"; TOK=$(curl -s -c "$jar" -b "$jar" $B/contato | sed -n 's/.*name="_token" value="\([^"]*\)".*/\1/p')
ck "token válido"  '<p>Recebido de &lt;b&gt;Ana&lt;/b&gt;</p>' "$(curl -s -b "$jar" -d "_token=$TOK&nome=%3Cb%3EAna%3C%2Fb%3E" $B/contato | grep -o '<p>.*</p>')"
ck "token errado"  403 "$(curl -s -o /dev/null -w '%{http_code}' -b "$jar" -d '_token=errado&nome=Ana' $B/contato)"
ck "sem sessão"    403 "$(curl -s -o /dev/null -w '%{http_code}' -d 'nome=Ana' $B/contato)"
rm -f "$jar"; exit $falha
