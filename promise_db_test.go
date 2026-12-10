//go:build !nodb && !noweb

package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func runPromiseDB(t *testing.T, src string) (string, error) {
	t.Helper()
	root := t.TempDir()
	var out bytes.Buffer
	in := NewInterp(&out)
	in.root = root
	in.dbRoot = root
	prog, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	err = in.Run(prog)
	_ = filepath.Join
	return out.String(), err
}

const dbSetup = `var db = Db.open:"p.db"
Db.exec:db:"CREATE TABLE IF NOT EXISTS c(id INTEGER, v INTEGER)"
Db.exec:db:"DELETE FROM c"
Db.exec:db:"INSERT INTO c VALUES (1, 100)"
`

func TestPromiseDbBeginDentroEDesfeito(t *testing.T) {
	out, err := runPromiseDB(t, dbSetup+`
uniq promise{
    Db.begin:db
    Db.exec:db:"UPDATE c SET v = 0 WHERE id = 1"
    reject:"falhou":"no meio"
}error{
    [e]
    print "erro: " + e["msg"]
}
print (Db.one:db:"SELECT v FROM c WHERE id = 1")["v"]
Db.begin:db
Db.exec:db:"UPDATE c SET v = 5 WHERE id = 1"
Db.commit:db
print (Db.one:db:"SELECT v FROM c WHERE id = 1")["v"]
`)
	if err != nil {
		t.Fatal(err)
	}
	if out != "erro: no meio\n100\n5\n" {
		t.Fatalf("saída %q", out)
	}
}

func TestPromiseDbBeginDentroEConfirmado(t *testing.T) {
	out, err := runPromiseDB(t, dbSetup+`
uniq promise{
    Db.begin:db
    Db.exec:db:"UPDATE c SET v = 7 WHERE id = 1"
    Db.commit:db
}success{
    print "ok"
}
print (Db.one:db:"SELECT v FROM c WHERE id = 1")["v"]
`)
	if err != nil || out != "ok\n7\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestPromiseDbTransacaoDeForaFicaAberta(t *testing.T) {
	out, err := runPromiseDB(t, dbSetup+`
Db.begin:db
Db.exec:db:"UPDATE c SET v = 1 WHERE id = 1"
uniq promise{
    var x = 1 / 0
}error{
    [e]
    print "capturado"
}
Db.rollback:db
print (Db.one:db:"SELECT v FROM c WHERE id = 1")["v"]
`)
	if err != nil || out != "capturado\n100\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestPromiseDbRecusadoComTransacaoAbertaFora(t *testing.T) {
	out, err := runPromiseDB(t, dbSetup+`
Db.begin:db
uniq promise{
    Db.exec:db:"UPDATE c SET v = 2"
}error{
    [e]
    print e["msg"]
}
Db.rollback:db
`)
	if err != nil || !strings.Contains(out, "há uma transação aberta") {
		t.Fatalf("%q %v", out, err)
	}
}
