//go:build !nodb && !noweb

package main

import (
	"bytes"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func runHandle(t *testing.T, src string) (string, error) {
	t.Helper()
	return runPromiseDB(t, src)
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var de *djoError
	if !errors.As(err, &de) || de.Code != code {
		t.Fatalf("queria o código %s: %v", code, err)
	}
}

const hSetup = `var a = Db.open:"a.db"
var b = Db.open:"b.db"
Db.exec:a:"CREATE TABLE IF NOT EXISTS c(id INTEGER, v INTEGER)"
Db.exec:b:"CREATE TABLE IF NOT EXISTS c(id INTEGER, v INTEGER)"
Db.exec:a:"INSERT INTO c VALUES (1, 100)"
Db.exec:b:"INSERT INTO c VALUES (1, 200)"
`

func TestDbHandleDoisBancosETipo(t *testing.T) {
	out, err := runHandle(t, hSetup+`print (Db.one:a:"SELECT v FROM c")["v"]
print (Db.one:b:"SELECT v FROM c")["v"]
print a
print a == a
print a == b
print len:(Db.page:a:"SELECT * FROM c ORDER BY id")["itens"]
`)
	if err != nil || out != "100\n200\n<Db sqlite a.db>\ntrue\nfalse\n1\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestDbHandleEmStructMapEFuncao(t *testing.T) {
	out, err := runHandle(t, `struct Repo{
    db[Db]
    f total
        return (Db.one:self.db:"SELECT COUNT(*) AS n FROM c")["n"]
}
f contar
    params[d[Db]]
    return (Db.one:d:"SELECT COUNT(*) AS n FROM c")["n"]
`+hSetup+`var r = Repo:a
var m = {"banco": b}
print r.total:
print contar:b
print (Db.one:m["banco"]:"SELECT v FROM c")["v"]
`)
	if err != nil || out != "1\n1\n200\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestDbHandleTransacoesIndependentes(t *testing.T) {
	out, err := runHandle(t, hSetup+`Db.begin:a
Db.begin:b
Db.exec:a:"UPDATE c SET v = 1"
Db.exec:b:"UPDATE c SET v = 2"
Db.rollback:a
Db.commit:b
print (Db.one:a:"SELECT v FROM c")["v"]
print (Db.one:b:"SELECT v FROM c")["v"]
`)
	if err != nil || out != "100\n2\n" {
		t.Fatalf("%q %v", out, err)
	}
}

// Duas execuções em paralelo, cada uma com dois bancos e transações abertas ao mesmo tempo; um dá rollback.
func TestDbHandleTransacoesSimultaneasRace(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, err := runHandle(t, hSetup+`Db.begin:a
Db.begin:b
Db.exec:a:"UPDATE c SET v = 1"
Db.exec:b:"UPDATE c SET v = 2"
Db.rollback:b
Db.commit:a
print (Db.one:a:"SELECT v FROM c")["v"]
print (Db.one:b:"SELECT v FROM c")["v"]
`)
			if err != nil || out != "1\n200\n" {
				t.Errorf("%q %v", out, err)
			}
		}()
	}
	wg.Wait()
}

func TestDbHandlePromiseCom(t *testing.T) {
	// begin fora + Db dentro do promise: recusado, e nada fica gravado depois do rollback de fora
	out, err := runHandle(t, hSetup+`Db.begin:a
Db.exec:a:"UPDATE c SET v = 1"
promise{
    Db.exec:a:"UPDATE c SET v = 2"
}error{
    [e]
    print e["msg"]
}
Db.rollback:a
print (Db.one:a:"SELECT v FROM c")["v"]
`)
	if err != nil || !strings.Contains(out, "transação aberta (Db.begin) fora do promise") || !strings.HasSuffix(out, "100\n") {
		t.Fatalf("%q %v", out, err)
	}
	// begin + escrita + falha dentro do bloco: nada gravado
	out, err = runHandle(t, hSetup+`uniq promise{
    Db.begin:a
    Db.exec:a:"UPDATE c SET v = 0"
    reject:"falhou":"no meio"
}error{
    [e]
    print "erro"
}
print (Db.one:a:"SELECT v FROM c")["v"]
`)
	if err != nil || out != "erro\n100\n" {
		t.Fatalf("%q %v", out, err)
	}
	// sucesso dentro, commit fora: gravado
	out, err = runHandle(t, hSetup+`uniq promise{
    Db.begin:a
    Db.exec:a:"UPDATE c SET v = 7"
}success{
    [v]
    print "ok"
}
Db.commit:a
print (Db.one:a:"SELECT v FROM c")["v"]
`)
	if err != nil || out != "ok\n7\n" {
		t.Fatalf("%q %v", out, err)
	}
	// dois bancos: só a tem transação fora; b é usável dentro do bloco
	out, err = runHandle(t, hSetup+`Db.begin:a
uniq promise{
    Db.exec:b:"UPDATE c SET v = 9"
}success{
    [v]
    print "b ok"
}
Db.rollback:a
print (Db.one:b:"SELECT v FROM c")["v"]
`)
	if err != nil || out != "b ok\n9\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestDbHandleCompatibilidadeAntigoENovo(t *testing.T) {
	// instrução solta: banco padrão, e a transação do padrão anterior é desfeita (como sempre foi)
	out, err := runHandle(t, `Db.open:"a.db"
Db.exec:"CREATE TABLE IF NOT EXISTS c(id INTEGER, v INTEGER)"
Db.exec:"INSERT INTO c VALUES (1, 100)"
Db.begin:
Db.exec:"UPDATE c SET v = 5"
Db.open:"b.db"
Db.exec:"CREATE TABLE IF NOT EXISTS c(id INTEGER, v INTEGER)"
Db.open:"a.db"
print (Db.one:"SELECT v FROM c")["v"]
`)
	if err != nil || out != "100\n" {
		t.Fatalf("%q %v", out, err)
	}
	// var db = Db.open NÃO define o padrão: o jeito antigo dá o erro com a receita
	_, err = runHandle(t, "var db = Db.open:\"a.db\"\nDb.query:\"SELECT 1\"\n")
	if err == nil || !strings.Contains(err.Error(), "não define o banco padrão") || !strings.Contains(err.Error(), "var db = Db.open") {
		t.Fatalf("%v", err)
	}
	// e abrir b com var não mexe na transação de a
	out, err = runHandle(t, hSetup+`Db.begin:a
Db.exec:a:"UPDATE c SET v = 1"
var c = Db.open:"c.db"
Db.commit:a
print (Db.one:a:"SELECT v FROM c")["v"]
`)
	if err != nil || out != "1\n" {
		t.Fatalf("%q %v", out, err)
	}
	// Db.open solto não imprime nada no REPL e não devolve handle
	var buf bytes.Buffer
	in := NewInterp(&buf)
	in.Echo = true
	in.dbRoot = t.TempDir()
	prog, _ := Parse("Db.open:\"x.db\"\n")
	if err := in.Run(prog); err != nil || buf.Len() != 0 {
		t.Fatalf("%q %v", buf.String(), err)
	}
}

func TestDbHandleErrosDoPrimeiroArgumento(t *testing.T) {
	_, err := runHandle(t, "var d = nil\nDb.query:d:\"SELECT 1\"\n")
	wantCode(t, err, "db_first_arg")
	if !strings.Contains(err.Error(), "Db.query:") || !strings.Contains(err.Error(), "nil") {
		t.Fatalf("%v", err)
	}
	_, err = runHandle(t, "Db.query:5:\"SELECT 1\"\n")
	wantCode(t, err, "db_first_arg")
	_, err = runHandle(t, hSetup+"Db.begin:\"x\"\n")
	wantCode(t, err, "db_first_arg")
	// Db.close e db_closed
	_, err = runHandle(t, hSetup+"Db.begin:a\nDb.close:a\nDb.close:a\n")
	wantCode(t, err, "db_closed")
	_, err = runHandle(t, hSetup+"Db.close:a\nDb.query:a:\"SELECT 1\"\n")
	wantCode(t, err, "db_closed")
}

func TestDbHandleDeOutraExecucao(t *testing.T) {
	a := NewInterp(&bytes.Buffer{})
	a.dbRoot = t.TempDir()
	prog, _ := Parse("var db = Db.open:\"a.db\"\n")
	if err := a.Run(prog); err != nil {
		t.Fatal(err)
	}
	h := a.dbList[0]
	b := NewInterp(&bytes.Buffer{})
	b.global.vars["velho"] = h
	prog, _ = Parse("Db.query:velho:\"SELECT 1\"\n")
	err := b.Run(prog)
	wantCode(t, err, "db_stale")
	if !strings.Contains(err.Error(), "abre o próprio banco") {
		t.Fatalf("%v", err)
	}
}

func TestDbHandleModoEstrito(t *testing.T) {
	dbStrict = true
	defer func() { dbStrict = false }()
	_, err := runHandle(t, "Db.open:\"a.db\"\n")
	wantCode(t, err, "db_global_removed")
	_, err = runHandle(t, "var d = Db.open:\"a.db\"\nDb.query:\"SELECT 1\"\n")
	wantCode(t, err, "db_global_removed")
	if !strings.Contains(err.Error(), "-db-strict") || !strings.Contains(err.Error(), "var db = Db.open") {
		t.Fatalf("%v", err)
	}
	out, err := runHandle(t, "var d = Db.open:\"a.db\"\nprint len:(Db.query:d:\"SELECT 1 AS x\")\n")
	if err != nil || out != "1\n" {
		t.Fatalf("o jeito novo não pode errar no estrito: %q %v", out, err)
	}
}

func TestDbHandleNaoVaiEmJobNemJson(t *testing.T) {
	h := &dbHandle{label: "sqlite a.db"}
	m := newMap()
	m.set("x", &Array{Items: []any{h}})
	func() {
		defer func() {
			r := recover()
			de, ok := r.(*djoError)
			if !ok || de.Code != "db_job_arg" || !strings.Contains(de.Msg, "abra o banco dentro do job") {
				t.Errorf("%v", r)
			}
		}()
		jobData(m, 0, 1)
	}()
	_, err := runHandle(t, hSetup+"print Json.encode:a\n")
	if err == nil || !strings.Contains(err.Error(), "Db") {
		t.Fatalf("%v", err)
	}
}

func TestDbHandleNaoMostraSegredo(t *testing.T) {
	l := dbLabel(kindPostgres, "postgres://app:SENHA123@db.exemplo.com:5432/loja?sslmode=require&password=x")
	if strings.Contains(l, "SENHA123") || strings.Contains(l, "app") || strings.Contains(l, "password") || l != "postgres db.exemplo.com:5432/loja" {
		t.Errorf("%q", l)
	}
	if l := dbLabel(kindMySQL, "mysql://%zz"); l != kindMySQL {
		t.Errorf("%q", l)
	}
}

// Dois handles do MESMO arquivo SQLite dividem a única conexão: com transação em um, o outro falha na
// hora, com a causa (antes: Db.begin travava para sempre e Db.query esperava 10 s).
func TestDbHandleMesmoArquivoSQLite(t *testing.T) {
	pre := `var a = Db.open:"x.db"
var b = Db.open:"x.db"
Db.exec:a:"CREATE TABLE IF NOT EXISTS c(id INTEGER)"
Db.begin:a
Db.exec:a:"INSERT INTO c VALUES (1)"
`
	for _, fn := range []string{`Db.begin:b`, `Db.query:b:"SELECT * FROM c"`, `Db.exec:b:"INSERT INTO c VALUES (2)"`, `Db.one:b:"SELECT 1"`, `Db.page:b:"SELECT * FROM c ORDER BY id"`} {
		t.Run(fn, func(t *testing.T) {
			done := make(chan error, 1)
			go func() { _, err := runHandle(t, pre+fn); done <- err }()
			select {
			case err := <-done:
				wantCode(t, err, "db_same_file")
				if !strings.Contains(err.Error(), "mesmo arquivo") {
					t.Fatalf("a mensagem deve dizer a causa: %v", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("travou: devia falhar na hora")
			}
		})
	}
	// terminada a transação, o outro handle volta a funcionar; commit/rollback/close nunca são barrados
	out, err := runHandle(t, pre+"Db.commit:a\nDb.begin:b\nDb.exec:b:\"INSERT INTO c VALUES (3)\"\nDb.rollback:b\nprint len:(Db.query:b:\"SELECT * FROM c\")")
	if err != nil || strings.TrimSpace(out) != "1" {
		t.Fatalf("depois do commit: %q %v", out, err)
	}
	// arquivos diferentes não se atrapalham (já coberto), e dois handles sem transação convivem
	if _, err := runHandle(t, pre+"Db.rollback:a\nprint len:(Db.query:b:\"SELECT * FROM c\")"); err != nil {
		t.Fatal(err)
	}
}

// Se o Rollback do fim da execução falhar, deixa um aviso (sem senha) e NÃO falha a execução nem escreve
// na saída do programa; "transação já terminada" não avisa.
func TestDbHandleRollbackComErroAvisa(t *testing.T) {
	var avisos []string
	oldRB, oldW := dbRollback, dbWarn
	t.Cleanup(func() { dbRollback, dbWarn = oldRB, oldW })
	dbWarn = func(m string) { avisos = append(avisos, m) }

	// 1) execução que esquece a transação aberta, com o rollback falhando
	dbRollback = func(tx *sql.Tx) error { tx.Rollback(); return errors.New("driver: bad connection") }
	out, err := runHandle(t, `var a = Db.open:"rb.db"
Db.exec:a:"CREATE TABLE IF NOT EXISTS c(id INTEGER)"
Db.begin:a
Db.exec:a:"INSERT INTO c VALUES (1)"
print "fim"`)
	if err != nil || out != "fim\n" {
		t.Fatalf("a execução não pode falhar nem mudar a saída: %q %v", out, err)
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0], "bad connection") || !strings.Contains(avisos[0], "<Db sqlite rb.db>") {
		t.Fatalf("esperava 1 aviso com a causa e o banco: %q", avisos)
	}

	// 2) a senha nunca aparece no aviso
	avisos = nil
	h := &dbHandle{kind: kindPostgres, label: "postgres host/banco", secret: "postgres://app:s3nh4-secreta@host/banco"}
	h.tx = &sql.Tx{}
	dbRollback = func(*sql.Tx) error { return errors.New("write tcp: s3nh4-secreta falhou") }
	h.rollbackQuiet("fim da execução")
	if len(avisos) != 1 || strings.Contains(avisos[0], "s3nh4-secreta") || !strings.Contains(avisos[0], "***") || h.tx != nil {
		t.Fatalf("senha vazou ou tx não zerada: %q tx=%v", avisos, h.tx)
	}

	// 3) transação já terminada (ErrTxDone) não é motivo de aviso
	avisos = nil
	h.tx = &sql.Tx{}
	dbRollback = func(*sql.Tx) error { return sql.ErrTxDone }
	h.rollbackQuiet("fim da execução")
	if len(avisos) != 0 {
		t.Fatalf("ErrTxDone não deve avisar: %q", avisos)
	}

	// 4) rollback normal: nada de aviso
	dbRollback = oldRB
	if _, err := runHandle(t, `var a = Db.open:"rb.db"
Db.exec:a:"CREATE TABLE IF NOT EXISTS c(id INTEGER)"
Db.begin:a
Db.exec:a:"INSERT INTO c VALUES (2)"`); err != nil || len(avisos) != 0 {
		t.Fatalf("rollback normal: %v avisos=%q", err, avisos)
	}
}

func TestDbKind(t *testing.T) {
	out, err := runHandle(t, "var a = Db.open:\"k.db\"\nprint Db.kind:a")
	if err != nil || out != "sqlite\n" {
		t.Fatalf("Db.kind: %q %v", out, err)
	}
	for _, src := range []string{"print Db.kind:\"k.db\"", "print Db.kind:nil"} {
		_, err := runHandle(t, src)
		wantCode(t, err, "db_first_arg")
	}
}
