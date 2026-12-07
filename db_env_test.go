//go:build !nodb

package main

import (
	"strings"
	"testing"
)

// Db.open:"${DATABASE_URL}": o texto inteiro é uma variável que traz o endereço completo, então o tipo
// do banco (arquivo, postgres://, mysql://) só se sabe DEPOIS de trocar a variável.
func TestRemoteKindComVariavelInteira(t *testing.T) {
	t.Setenv("DJO_T_PG", "postgres://app:s3nh4@host:5432/loja?sslmode=disable")
	t.Setenv("DJO_T_MY", "mysql://app:s3nh4@host:3306/loja")
	t.Setenv("DJO_T_ARQ", "dados.db")
	casos := []struct {
		nome, in, kind string
		remote, erro   bool
	}{
		{"postgres inteiro", "${DJO_T_PG}", kindPostgres, true, false},
		{"mysql inteiro", "${DJO_T_MY}", kindMySQL, true, false},
		{"literal postgres com variável", "postgres://app:${DJO_T_PG}@h/b", kindPostgres, true, false},
		{"variável com nome de arquivo: segue SQLite", "${DJO_T_ARQ}", "", false, false},
		{"arquivo comum", "site.db", "", false, false},
		{"literal mysql", "mysql://u@h/b", kindMySQL, true, false},
		{"variável inteira que não existe", "${DJO_T_NAO_EXISTE}", "", false, true},
		{"arquivo com variável que não existe", "x_${DJO_T_NAO_EXISTE}.db", "", false, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			kind, full, ok, err := remoteKind(c.in)
			if (err != nil) != c.erro {
				t.Fatalf("erro = %v, esperava erro=%v", err, c.erro)
			}
			if ok != c.remote || kind != c.kind {
				t.Fatalf("kind=%q ok=%v, esperava %q %v", kind, ok, c.kind, c.remote)
			}
			if c.remote && strings.Contains(c.in, "${") && strings.Contains(full, "${") {
				t.Fatalf("o endereço devia vir expandido: %q", full)
			}
		})
	}
	if _, _, _, err := remoteKind("${DJO_T_NAO_EXISTE}"); err == nil || !strings.Contains(err.Error(), "DJO_T_NAO_EXISTE") {
		t.Fatalf("o erro devia nomear a variável: %v", err)
	}
}

// Num programa: a variável inteira vira banco de rede (a conexão falha porque a porta é falsa, o que
// prova o caminho; o erro nunca mostra a senha) e a ausente diz qual é.
func TestDbOpenDatabaseURL(t *testing.T) {
	t.Setenv("DJO_T_URL", "postgres://app:SEGREDO-123@127.0.0.1:1/loja?sslmode=disable")
	for _, src := range []string{"Db.open:\"${DJO_T_URL}\"", "var db = Db.open:\"${DJO_T_URL}\""} {
		_, err := run(t, src)
		if err == nil {
			t.Fatalf("%s: esperava erro de conexão", src)
		}
		msg := err.Error()
		if strings.Contains(msg, ".db ou .sqlite") {
			t.Fatalf("%s: tratou o endereço como arquivo SQLite (o bug): %s", src, msg)
		}
		if strings.Contains(msg, "SEGREDO-123") {
			t.Fatalf("%s: a senha vazou: %s", src, msg)
		}
		if !strings.Contains(msg, "conectar") && !strings.Contains(msg, "não está incluído") {
			t.Fatalf("%s: erro inesperado: %s", src, msg)
		}
	}
	_, err := run(t, "Db.open:\"${DJO_T_AUSENTE}\"")
	if err == nil || !strings.Contains(err.Error(), "DJO_T_AUSENTE") || strings.Contains(err.Error(), ".db ou .sqlite") {
		t.Fatalf("variável ausente deve ser nomeada: %v", err)
	}
	// o jeito antigo continua igual
	if _, err := run(t, "Db.open:\"x.txt\""); err == nil || !strings.Contains(err.Error(), ".db ou .sqlite") {
		t.Fatalf("arquivo sem .db: %v", err)
	}
}
