//go:build !nodb && !noweb

package main

import "testing"

// Vários async escrevendo e lendo no mesmo SQLite, cada um com a sua transação.
func TestConcDbTransacaoPorAsync(t *testing.T) {
	withAsyncMax(t, 6)
	out, err := runPromiseDB(t, `var db = Db.open:"p.db"
Db.exec:db:"CREATE TABLE c(id INTEGER, v INTEGER)"
f grava
    params[db, n]
    Db.begin:db
    Db.exec:db:"INSERT INTO c VALUES (?, ?)":[n, n * 10]
    Db.commit:db
    return (Db.one:db:"SELECT COUNT(*) AS c FROM c")["c"]
f falha
    params[db, n]
    Db.begin:db
    Db.exec:db:"INSERT INTO c VALUES (?, ?)":[n, 0]
    reject:"boom":"desfaz"
var hs = []
var i = 1
while{
    cond[i <= 20]
    push:hs:(async:grava:db:i)
    i++
}
var ruins = []
var j = 100
while{
    cond[j < 106]
    push:ruins:(promise{ async:falha:db:j }error{ [e] return e["code"] })
    j++
}
for{
    each[h in hs]
    var k = h
}
for{
    each[r in ruins]
    print r
}
print (Db.one:db:"SELECT COUNT(*) AS c FROM c")["c"]
print (Db.one:db:"SELECT SUM(v) AS s FROM c")["s"]
`)
	if err != nil {
		t.Fatal(err)
	}
	want := "boom\nboom\nboom\nboom\nboom\nboom\n20\n2100\n"
	if out != want {
		t.Fatalf("saída %q, esperado %q", out, want)
	}
}

// Uma transação aberta fora continua proibida dentro do async, mesmo em outra goroutine.
func TestConcDbTransacaoDeForaRecusada(t *testing.T) {
	withAsyncMax(t, 4)
	_, err := runPromiseDB(t, `var db = Db.open:"p.db"
Db.exec:db:"CREATE TABLE c(id INTEGER)"
f usa
    params[db]
    return (Db.one:db:"SELECT COUNT(*) AS c FROM c")["c"]
Db.begin:db
var a = async:usa:db
print a
Db.commit:db
`)
	if err == nil {
		t.Fatal("esperava erro: o banco tem transação aberta fora do async")
	}
}

// Os testes de promise com banco, de novo, com os promises em outras goroutines.
func TestConcEquivalenciaComBanco(t *testing.T) {
	withAsyncMax(t, 4)
	for nome, f := range map[string]func(*testing.T){
		"BeginDentroEDesfeito":           TestPromiseDbBeginDentroEDesfeito,
		"BeginDentroEConfirmado":         TestPromiseDbBeginDentroEConfirmado,
		"TransacaoDeForaFicaAberta":      TestPromiseDbTransacaoDeForaFicaAberta,
		"RecusadoComTransacaoAbertaFora": TestPromiseDbRecusadoComTransacaoAbertaFora,
	} {
		t.Run(nome, f)
	}
}
