//go:build !nodb

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// Db: banco SQLite embutido (arquivo único, sem servidor).
//
//	Db.open:"site.db"                       abre (ou cria) dentro da pasta do site
//	Db.exec:"INSERT ... VALUES (?, ?)":[a, b]   -> {changes, last_id}
//	Db.query:"SELECT ... WHERE x = ?":[v]       -> lista de mapas
//	Db.one:"SELECT ...":[v]                     -> um mapa, ou nil
//	Db.begin: / Db.commit: / Db.rollback:       transação

const hasDB = true

const (
	dbMaxRows    = 100000
	dbQueryLimit = 10 * time.Second
)

var (
	dbMu    sync.Mutex
	dbConns = map[string]*sql.DB{} // uma conexão por arquivo, compartilhada entre requisições
)

func openDB(path string) (*sql.DB, error) {
	dbMu.Lock()
	defer dbMu.Unlock()
	if db, ok := dbConns[path]; ok {
		return db, nil
	}
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "foreign_keys(1)")
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite aceita um escritor por vez; uma conexão evita "database is locked"
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	dbConns[path] = db
	return db, nil
}

// dbCloseUnder fecha as conexões abertas dentro de dir (o djo spec apaga a pasta depois).
func dbCloseUnder(dir string) {
	dbMu.Lock()
	defer dbMu.Unlock()
	for p, db := range dbConns {
		if strings.HasPrefix(p, dir+string(os.PathSeparator)) {
			db.Close()
			delete(dbConns, p)
		}
	}
}

// dbHandle é um banco aberto: o valor que Db.open devolve (tipo "Db" na linguagem). É opaco: não
// serializa, não mostra o endereço (nem senha) e vale só na execução que o abriu. O pool de conexões é do
// processo (dbConns); o handle guarda a transação própria, então dois handles têm duas transações.
type dbHandle struct {
	db     *sql.DB
	tx     *sql.Tx
	kind   string // kindSQLite, kindPostgres ou kindMySQL
	label  string // para print: sem usuário nem senha
	owner  *Interp
	closed bool
	forked bool   // cópia de um clone (async): não fecha o banco do pai
	secret string // endereço completo (com a senha), só para tirar a senha de mensagens; nunca é mostrado
}

func (h *dbHandle) String() string { return "<Db " + h.label + ">" }

// forkHandle: o handle que um promise concorrente usa no lugar de h. Mesma conexão, mas sem a
// transação do pai; fechá-lo não fecha o banco (quem abriu é que fecha).
func forkHandle(h *dbHandle, owner *Interp) *dbHandle {
	return &dbHandle{db: h.db, kind: h.kind, label: h.label, owner: owner, closed: h.closed, secret: h.secret, forked: true}
}

func forkTxOpen(h *dbHandle) bool { return h.tx != nil }

// dbLabel: o que o print de um handle mostra. Nunca o usuário, a senha nem a query da URL.
func dbLabel(kind, name string) string {
	if kind == kindSQLite {
		return kind + " " + name
	}
	if u, err := url.Parse(name); err == nil && u.Host != "" {
		return kind + " " + u.Host + u.Path
	}
	return kind
}

func (in *Interp) newHandle(db *sql.DB, kind, name, secret string) *dbHandle {
	h := &dbHandle{db: db, kind: kind, label: dbLabel(kind, name), owner: in, secret: secret}
	in.dbList = append(in.dbList, h)
	return h
}

const dbRecipe = "abra o banco com var db = Db.open:\"arquivo.db\" e passe-o: Db.query:db:\"SELECT ...\""

// pick separa o banco do resto dos argumentos. O 1º argumento pode ser o banco (jeito novo) ou, nas
// chamadas que levam SQL (sqlFirst), o próprio SQL (jeito antigo, com o banco padrão da execução).
func (in *Interp) pick(a []any, fn string, line int, sqlFirst bool) (*dbHandle, []any) {
	if len(a) > 0 {
		switch x := a[0].(type) {
		case *dbHandle:
			if x.owner != in {
				failc(line, codeDBStale, "%s: este banco foi aberto por outra execução (um job ou página abre o próprio banco no começo: var db = Db.open:...)", fn)
			}
			if x.closed {
				failc(line, codeDBClosed, "%s: este banco já foi fechado (Db.close)", fn)
			}
			if in.promOuter[x] {
				fail(line, "'%s': há uma transação aberta (Db.begin) fora do promise; use o Db antes do begin ou depois do commit", fn)
			}
			if fn != "Db.close" && fn != "Db.rollback" && fn != "Db.commit" {
				in.sameFileTx(x, fn, line)
			}
			return x, a[1:]
		case string:
			if !sqlFirst {
				failc(line, codeDBFirstArg, "%s: o primeiro argumento é o banco (var db = Db.open:\"arquivo.db\"), mas recebeu String", fn)
			}
		case nil:
			failc(line, codeDBFirstArg, "%s: o primeiro argumento é nil (a variável do banco ou do SQL está vazia? %s)", fn, dbRecipe)
		default:
			failc(line, codeDBFirstArg, "%s: o primeiro argumento é um banco (var db = Db.open:\"arquivo.db\") ou um texto SQL (modo antigo), mas recebeu %s", fn, typeName(a[0]))
		}
	}
	if dbStrict {
		failc(line, codeDBGlobalGone, "%s: sem o banco no 1º argumento (modo -db-strict): %s", fn, dbRecipe)
	}
	h := in.dbDefault
	if h == nil {
		fail(line, "%s: abra o banco antes: %s (um var db = Db.open não define o banco padrão do jeito antigo)", fn, dbRecipe)
	}
	if in.promOuter[h] {
		fail(line, "'%s': há uma transação aberta (Db.begin) fora do promise; use o Db antes do begin ou depois do commit", fn)
	}
	return h, a
}

// sqlFor ajusta o SQL ao banco aberto: o "?" do djo vira $1, $2... no PostgreSQL.
func (h *dbHandle) sqlFor(q string) string {
	if h.kind == kindPostgres {
		return pgPlaceholders(q)
	}
	return q
}

type dbRunner interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func (h *dbHandle) runner() dbRunner {
	if h.tx != nil {
		return h.tx
	}
	return h.db
}

// sameFileTx: no SQLite há uma conexão só por arquivo (dbConns), então dois handles do MESMO arquivo
// não têm transações independentes: com uma aberta em um, o outro esperaria para sempre. Falha na hora,
// com a causa, em vez de travar até o prazo.
func (in *Interp) sameFileTx(h *dbHandle, fn string, line int) {
	if h.kind != kindSQLite || h.tx != nil {
		return
	}
	for _, o := range in.dbList {
		if o != h && o.tx != nil && o.db == h.db && !o.closed {
			failc(line, codeDBSameFile, "%s: outro banco aberto deste mesmo arquivo tem uma transação aberta; dois handles no mesmo arquivo SQLite não têm transações independentes (use um só handle, ou termine a transação com Db.commit/Db.rollback antes)", fn)
		}
	}
}

// beginTx abre a transação com prazo para conseguir a conexão (o contexto vive até o commit/rollback,
// então não dá para cancelá-lo ao voltar: um temporizador o cancela só se a espera estourar).
func beginTx(db *sql.DB) (*sql.Tx, error) {
	ctx, cancel := context.WithCancel(context.Background())
	t := time.AfterFunc(dbQueryLimit, cancel)
	tx, err := db.BeginTx(ctx, nil)
	if !t.Stop() { // o prazo estourou
		if tx != nil {
			tx.Rollback()
		}
		cancel()
		return nil, context.DeadlineExceeded
	}
	if err != nil {
		cancel()
	}
	return tx, err
}

// txOpen diz se alguma transação está aberta (Db.begin sem commit).
func (in *Interp) txOpen() bool {
	for _, h := range in.dbList {
		if h.tx != nil {
			return true
		}
	}
	return false
}

// txSnapshot: os bancos que têm transação aberta agora.
func (in *Interp) txSnapshot() map[*dbHandle]bool {
	m := map[*dbHandle]bool{}
	for _, h := range in.dbList {
		if h.tx != nil {
			m[h] = true
		}
	}
	return m
}

// txRollbackSince desfaz as transações abertas depois do snapshot (o que um promise que falhou abriu).
func (in *Interp) txRollbackSince(before map[*dbHandle]bool) {
	for _, h := range in.dbList {
		if h.tx != nil && !before[h] {
			h.rollbackQuiet("promise que falhou")
		}
	}
}

// closeTx desfaz as transações esquecidas abertas (fim da página ou erro).
func (in *Interp) closeTx() {
	for _, h := range in.dbList {
		if h.tx != nil {
			h.rollbackQuiet("fim da execução")
		}
	}
}

// dbRollback e dbWarn são pontos de troca para os testes.
var (
	dbRollback = func(tx *sql.Tx) error { return tx.Rollback() }
	dbWarn     = func(msg string) { log.Printf("djo: aviso: %s", msg) }
)

// rollbackQuiet desfaz a transação do handle sem nunca falhar a execução. Se o Rollback der erro (que
// não seja "já terminou"), deixa um aviso no log do servidor (stderr), sem senha, para o diagnóstico: uma
// transação que não se desfaz segura locks no servidor até a conexão morrer. Não escreve na saída do programa.
func (h *dbHandle) rollbackQuiet(onde string) {
	tx := h.tx
	h.tx = nil
	if tx == nil {
		return
	}
	if err := dbRollback(tx); err != nil && !errors.Is(err, sql.ErrTxDone) {
		dbWarn(fmt.Sprintf("%s: o rollback da transação aberta de <Db %s> falhou: %s", onde, h.label, redact(err.Error(), h.secret)))
	}
}

// dbDate converte Date e DateTime para o que o banco recebe. No SQLite vão como texto, que
// ordena e compara certo: "2025-01-31" e "2025-01-31 14:05:00" (o formato de banco, em UTC). No
// PostgreSQL e no MySQL vão como time.Time em UTC, para as colunas DATE e TIMESTAMP.
// dbDateFor converte Date/DateTime para o que o banco recebe (veja Interp.dbDate).
func dbDateFor(kind string, v any) any {
	remote := kind != kindSQLite
	switch x := v.(type) {
	case Date:
		if remote {
			return x.time()
		}
		return x.String()
	case DateTime:
		if remote {
			return x.time()
		}
		return x.time().Format(sqlDateTime)
	}
	return v
}

func (h *dbHandle) date(v any) any { return dbDateFor(h.kind, v) }

func (h *dbHandle) args(params []any) []any {
	for i, v := range params {
		params[i] = h.date(v)
	}
	return params
}

func dbParams(a []any, i int, fn string, line int) []any {
	if len(a) <= i {
		return nil
	}
	arr, ok := a[i].(*Array)
	if !ok {
		fail(line, "%s: os parâmetros vão numa lista, como [nome, 3], mas recebeu %s", fn, typeName(a[i]))
	}
	out := make([]any, len(arr.Items))
	for j, v := range arr.Items {
		switch x := v.(type) {
		case nil, int64, float64, string, bool, Date, DateTime:
			out[j] = x
		default:
			fail(line, "%s: parâmetro %d: %s não pode ir para o banco", fn, j+1, typeName(v))
		}
	}
	return out
}

func dbSQL(a []any, fn string, line int) string {
	if len(a) == 0 || len(a) > 2 {
		fail(line, "%s espera (sql) ou (sql, [parâmetros])", fn)
	}
	s, ok := a[0].(string)
	if !ok {
		fail(line, "%s espera o SQL como String, mas recebeu %s", fn, typeName(a[0]))
	}
	return s
}

func dbFail(fn string, line int, err error) {
	if strings.Contains(err.Error(), "no such column: nil") {
		failc(line, codeSQLNil, "%s: %v (em SQL o vazio é null, não nil; para passar nil use um parâmetro: Db.exec:\"... values (?)\":[nil])", fn, err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		fail(line, "%s: passou do prazo de %v esperando o banco (uma transação aberta, aqui ou em outra requisição, segura a conexão do arquivo?)", fn, dbQueryLimit)
	}
	fail(line, "%s: %v", fn, err)
}

func dbValue(v any) any {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case time.Time:
		return x.Unix()
	}
	return v
}

func (in *Interp) dbRows(h *dbHandle, a []any, fn string, line int, limit int) []*Map {
	q, params := dbSQL(a, fn, line), h.args(dbParams(a, 1, fn, line))
	ctx, cancel := context.WithTimeout(context.Background(), dbQueryLimit)
	defer cancel()
	rows, err := h.runner().QueryContext(ctx, h.sqlFor(q), params...)
	if err != nil {
		dbFail(fn, line, err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var out []*Map
	for rows.Next() {
		if len(out) >= limit {
			if limit == dbMaxRows {
				fail(line, "%s: mais de %d linhas; use LIMIT", fn, dbMaxRows)
			}
			break
		}
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			dbFail(fn, line, err)
		}
		m := newMap()
		for i, c := range cols {
			m.set(c, dbValue(vals[i]))
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		dbFail(fn, line, err)
	}
	return out
}

func init() {
	natives["Db"] = map[string]builtin{
		"open": {1, func(in *Interp, env *Env, line int, a []any) any {
			name := argStr(a, 0, line, "Db.open")
			kind, full, ok, rerr := remoteKind(name)
			if rerr != nil {
				fail(line, "Db.open: %s", redact(rerr.Error(), name))
			}
			if ok {
				db, err := openRemote(kind, name)
				if err != nil {
					fail(line, "Db.open: %s", redact(err.Error(), name))
				}
				if full == "" {
					full = name
				}
				return in.newHandle(db, kind, full, full)
			}
			if !strings.HasSuffix(name, ".db") && !strings.HasSuffix(name, ".sqlite") {
				fail(line, "Db.open: o arquivo precisa terminar em .db ou .sqlite")
			}
			if strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
				fail(line, "Db.open: o caminho precisa ficar dentro da pasta do site")
			}
			path, err := safeJoinNew(in.dbBase(), name)
			if err != nil {
				fail(line, "Db.open '%s': %v", name, err)
			}
			db, err := openDB(path)
			if err != nil {
				dbFail("Db.open", line, err)
			}
			return in.newHandle(db, kindSQLite, name, "")
		}},
		// Db.kind:db devolve "sqlite", "postgres" ou "mysql" (um ORM gera o DDL por dialeto).
		"kind": {1, func(in *Interp, env *Env, line int, a []any) any {
			h, ok := a[0].(*dbHandle)
			if !ok {
				failc(line, codeDBFirstArg, "Db.kind: o argumento é o banco (var db = Db.open:\"arquivo.db\"), mas recebeu %s", typeName(a[0]))
			}
			return h.kind
		}},
		"close": {-1, func(in *Interp, env *Env, line int, a []any) any {
			h, rest := in.pick(a, "Db.close", line, false)
			if len(rest) > 0 {
				fail(line, "Db.close espera só o banco")
			}
			if h.tx != nil {
				h.tx.Rollback()
				h.tx = nil
			}
			h.closed = true
			return nil
		}},
		"exec": {-1, func(in *Interp, env *Env, line int, a []any) any {
			h, a := in.pick(a, "Db.exec", line, true)
			q, params := dbSQL(a, "Db.exec", line), h.args(dbParams(a, 1, "Db.exec", line))
			ctx, cancel := context.WithTimeout(context.Background(), dbQueryLimit)
			defer cancel()
			res, err := h.runner().ExecContext(ctx, h.sqlFor(q), params...)
			if err != nil {
				dbFail("Db.exec", line, err)
			}
			m := newMap()
			n, _ := res.RowsAffected()
			m.set("changes", n)
			if id, err := res.LastInsertId(); err == nil {
				m.set("last_id", id)
			} else {
				m.set("last_id", nil) // PostgreSQL não tem: use INSERT ... RETURNING id com Db.one
			}
			return m
		}},
		"query": {-1, func(in *Interp, env *Env, line int, a []any) any {
			h, a := in.pick(a, "Db.query", line, true)
			rows := in.dbRows(h, a, "Db.query", line, dbMaxRows)
			arr := &Array{Items: make([]any, len(rows))}
			for i, r := range rows {
				arr.Items[i] = r
			}
			return arr
		}},
		"one": {-1, func(in *Interp, env *Env, line int, a []any) any {
			h, a := in.pick(a, "Db.one", line, true)
			rows := in.dbRows(h, a, "Db.one", line, 1)
			if len(rows) == 0 {
				return nil
			}
			return rows[0]
		}},
		"begin": {-1, func(in *Interp, env *Env, line int, a []any) any {
			h, rest := in.pick(a, "Db.begin", line, false)
			if len(rest) > 0 {
				fail(line, "Db.begin espera só o banco (ou nada, no jeito antigo)")
			}
			if h.tx != nil {
				fail(line, "Db.begin: já existe uma transação aberta")
			}
			tx, err := beginTx(h.db)
			if err != nil {
				dbFail("Db.begin", line, err)
			}
			h.tx = tx
			return nil
		}},
		"commit": {-1, func(in *Interp, env *Env, line int, a []any) any {
			h, rest := in.pick(a, "Db.commit", line, false)
			if len(rest) > 0 {
				fail(line, "Db.commit espera só o banco (ou nada, no jeito antigo)")
			}
			if h.tx == nil {
				fail(line, "Db.commit: não há transação aberta")
			}
			tx := h.tx
			h.tx = nil
			if err := tx.Commit(); err != nil {
				dbFail("Db.commit", line, err)
			}
			return nil
		}},
		"rollback": {-1, func(in *Interp, env *Env, line int, a []any) any {
			h, rest := in.pick(a, "Db.rollback", line, false)
			if len(rest) > 0 {
				fail(line, "Db.rollback espera só o banco (ou nada, no jeito antigo)")
			}
			if h.tx == nil {
				fail(line, "Db.rollback: não há transação aberta")
			}
			tx := h.tx
			h.tx = nil
			tx.Rollback()
			return nil
		}},
	}
}

// legacyOpen: Db.open como instrução solta (resultado descartado) é o jeito antigo: o banco vira o padrão
// da execução e a transação do padrão anterior é desfeita, como sempre foi. Com var db = Db.open:... (modo
// novo) nada disso acontece.
func (in *Interp) legacyOpen(v any, line int) any {
	h, ok := v.(*dbHandle)
	if !ok {
		return v
	}
	if dbStrict {
		failc(line, codeDBGlobalGone, "Db.open solto (modo -db-strict): guarde o banco, var db = Db.open:... e passe-o às chamadas (Db.query:db:sql)")
	}
	if prev := in.dbDefault; prev != nil {
		if in.promOuter[prev] {
			fail(line, "'Db.open': há uma transação aberta (Db.begin) fora do promise; use o Db antes do begin ou depois do commit")
		}
		if prev.tx != nil {
			prev.tx.Rollback()
			prev.tx = nil
		}
	}
	in.dbDefault = h
	return nil
}
