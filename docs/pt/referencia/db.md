---
titulo: Db (banco de dados)
modulo: Db
desde: "Db.open, exec, query, one: v0.3.0; Db.page: v0.6.0; Db por handle (var db = Db.open:) e Db.kind: v0.12.0"
estado: lançada (v0.12.0)
testado_em: "SQLite: djo v0.12.0 e homologation 4f2ae2c (= v0.12.0), 2026-12-07. PostgreSQL 16: homologation 4f2ae2c, 2026-12-07, container local descartável. MySQL 8.0: homologation 4f2ae2c, 2026-12-07, container local descartável. MariaDB: NÃO testado"
---

# Db

`Db` é o conjunto de funções que conversa com um banco de dados: **SQLite** (um arquivo, já dentro da djo), **PostgreSQL** e **MySQL/MariaDB**. As funções são as mesmas nos três; muda só o argumento do `Db.open:`.

Este texto usa o jeito atual: `var db = Db.open:...` e o `db` como **primeiro argumento** de cada chamada. (O jeito antigo, sem o banco no primeiro argumento, está obsoleto e será removido na v0.13.) Para uma introdução passo a passo, veja o [capítulo 8](../aprender/08-banco-de-dados.md).

## Resumo

| Chamada | Devolve |
|---------|---------|
| [`Db.open:endereço`](#open) | o banco (um valor do tipo `Db`) |
| [`Db.exec:db:sql:[valores]`](#exec) | mapa `{"changes": n, "last_id": id}` |
| [`Db.query:db:sql:[valores]`](#query) | lista de mapas, um por linha |
| [`Db.one:db:sql:[valores]`](#one) | o primeiro mapa, ou `nil` |
| [`Db.page:db:sql:[valores]:{opções}`](#page) | uma página de resultados |
| [`Db.begin:db`](#transacoes) `Db.commit:db` `Db.rollback:db` | transação |
| [`Db.kind:db`](#kind) | `"sqlite"`, `"postgres"` ou `"mysql"` |
| `Db.close:db` | fecha o banco (opcional) |

## open

```
var db = Db.open:"loja.db"
print Db.kind:db
print db
```

```
sqlite
<Db sqlite loja.db>
```

| Endereço | Banco |
|----------|-------|
| `"arquivo.db"` ou `"arquivo.sqlite"` | SQLite: abre ou **cria** o arquivo |
| `"postgres://usuario:senha@servidor:5432/banco"` | PostgreSQL (também `postgresql://`) |
| `"mysql://usuario:senha@servidor:3306/banco"` | MySQL (também `mariadb://`) |

- **Senha fora do código.** `${NOME}` no endereço é trocado pelo valor da variável de ambiente `NOME`: `Db.open:"postgres://app:${DB_SENHA}@localhost:5432/loja"`. Se o texto inteiro é só `${NOME}`, a variável traz o endereço completo: `Db.open:"${DATABASE_URL}"`. Variável que não existe é erro, e **a senha nunca aparece** nas mensagens nem no `print db`.
- No PostgreSQL, `sslmode=require` é o padrão; num servidor local sem TLS use `?sslmode=disable`. No MySQL, `?tls=true` liga o TLS.
- O banco só vale na execução que o abriu (uma página, um job); abra-o em cada página.
- **SQLite:** dois `Db.open` do **mesmo arquivo** dividem uma conexão e não têm transações independentes. Use **um** valor por arquivo.

Erro de extensão: `Db.open: o arquivo precisa terminar em .db ou .sqlite`. Variável ausente: `Db.open: a variável de ambiente NAO_EXISTE_XYZ não está definida`.

## exec

Roda um comando que **muda** o banco (`CREATE`, `INSERT`, `UPDATE`, `DELETE`). Devolve `{"changes": n, "last_id": id}`.

```
var db = Db.open:"loja.db"
Db.exec:db:"CREATE TABLE posts (id INTEGER PRIMARY KEY, titulo TEXT, nota REAL, ativo INTEGER)"
var r = Db.exec:db:"INSERT INTO posts (titulo, nota, ativo) VALUES (?, ?, ?)":["Olá", 4.5, true]
print r
```

```
{"changes": 1, "last_id": 1}
```

- **`last_id` no PostgreSQL vem `nil`** (rodado: `{"changes": 1, "last_id": nil}`). Use `RETURNING` com `Db.one`:

```
var i = Db.one:db:"INSERT INTO posts (titulo) VALUES (?) RETURNING id":["Tchau"]
print i
```

```
{"id": 2}
```

## query

`Db.query` roda um `SELECT` e devolve uma **lista de mapas**; as colunas viram chaves.

```
var todos = Db.query:db:"SELECT * FROM posts ORDER BY id"
print todos[0]["titulo"]
```

Limites: 10 segundos por consulta e no máximo 100 mil linhas (use `LIMIT`).

## one

Devolve **só a primeira** linha (um mapa) ou `nil` se não houver nenhuma: `Db.one:db:"SELECT * FROM posts WHERE id = ?":[99]` dá `nil`.

## Os valores: sempre `?`

Nunca monte o SQL juntando texto. Passe os valores numa lista, na ordem dos `?` (isso evita **SQL injection**). Aceitos: `Int`, `Float`, `String`, `Bool`, `nil` (vira `NULL`), `Date` e `DateTime`. O djo troca o `?` pelo formato de cada banco (no PostgreSQL, `$1`, `$2`...); para o operador `?` do `jsonb`, escreva `??`.

Menos valores do que `?` é erro: `Db.exec: missing argument with index 1`.

## Tipos que voltam

| Coluna | Volta como |
|--------|------------|
| inteiro | `Int` |
| decimal de ponto flutuante | `Float` |
| texto | `String` |
| `NULL` | `nil` |
| `BOOLEAN` (PostgreSQL) | `Bool` (rodado: `true`) |
| `BOOLEAN` (MySQL) | `1` ou `0` (rodado) |
| `NUMERIC` (PostgreSQL), `DECIMAL` (MySQL) | `String` (rodado: `"4.5"`) |
| `DATE`, `TIMESTAMP` (PostgreSQL); `DATE`, `DATETIME` (MySQL) | `Int`, segundos desde 1970 em UTC (rodado: `1738281600` e `1738332300`) |
| SQLite | `true` vira `1` e `false`, `0` (o SQLite não tem `Bool`) |

**Datas como parâmetro.** No SQLite, um `Date` é gravado como texto `"2025-01-31"` e um `DateTime` como `"2025-01-31 14:05:00"` (UTC). Esse texto ordena e compara certo. Na leitura, converta com `Date.parse:`:

```
var db = Db.open:"ev.db"
Db.exec:db:"CREATE TABLE ev (id INTEGER PRIMARY KEY, dia TEXT, inicio TEXT)"
Db.exec:db:"INSERT INTO ev (dia, inicio) VALUES (?, ?)":[Date.make:2025:1:31, DateTime.make:2025:1:31:14:5:0]
print Db.query:db:"SELECT * FROM ev"
print Db.query:db:"SELECT id FROM ev WHERE dia >= ? AND inicio <= ?":[Date.make:2025:1:1, DateTime.make:2025:2:1]
```

```
[{"id": 1, "dia": "2025-01-31", "inicio": "2025-01-31 14:05:00"}]
[{"id": 1}]
```

No PostgreSQL, as mesmas chamadas, com colunas `DATE` e `TIMESTAMP`, funcionaram (rodado) e a leitura volta como `Int`: converta com `DateTime.from_unix:`.

## page

`Db.page` devolve **uma página** de uma consulta grande e diz se há mais.

```
var r = Db.page:db:"SELECT id, v FROM n ORDER BY id":[]:{"limite": 3, "pagina": 2, "total": true}
print r
```

```
{"itens": [{"id": 4, "v": "item4"}, {"id": 5, "v": "item5"}, {"id": 6, "v": "item6"}], "pagina": 2, "limite": 3, "proxima": 3, "anterior": 1, "total": 7, "paginas": 3}
```

| Opção | O que faz |
|-------|-----------|
| `"limite"` | tamanho da página (1 a 1000; padrão 20) |
| `"pagina"` | fixa a página (em scripts; num site ela vem de `?pagina=2`) |
| `"total"` | `true` conta as linhas e acrescenta `total` e `paginas` |
| `"max"` | maior tamanho que o visitante pode pedir (padrão 100) |

- O SQL **precisa** ter `ORDER BY` e **não pode** ter `LIMIT` nem `OFFSET` (o `Db.page` os acrescenta).
- Na última página, `proxima` é `nil`. Uma página além do fim devolve `"itens": []`, sem erro (rodado: página 9 → `{"itens": [], ..., "proxima": nil, "anterior": 8}`).
- Em um site, `?pagina=2&limite=20` na URL escolhe a página; valores inválidos voltam a um valor seguro (não testado aqui).

## Transações

```
Db.begin:db
Db.exec:db:"UPDATE contas SET saldo = saldo - ? WHERE id = ?":[10, 1]
Db.exec:db:"UPDATE contas SET saldo = saldo + ? WHERE id = ?":[10, 2]
Db.commit:db
```

`Db.rollback:db` desfaz tudo. Se a página terminar sem `commit`, a transação é desfeita sozinha. Cada banco tem a sua transação; entre dois bancos o tudo-ou-nada **não** é garantido.

**Dentro de um `promise`** (rodado no PostgreSQL 16): o tudo-ou-nada é **abrir a transação, escrever e dar `commit` dentro do mesmo `promise`**. Se algo falha ali dentro, a transação é desfeita antes do `error{}`:

```
uniq promise{
    Db.begin:db
    Db.exec:db:"UPDATE contas SET saldo = saldo - ? WHERE id = ?":[10, 1]
    reject:"limite":"acima do limite"
    Db.commit:db
}error{
    [err]
    print "nada mudou: " + err["msg"]
}
```

```
nada mudou: acima do limite
```

(o saldo continuou `100`). Já um `promise` que tenta **usar o banco enquanto há um `Db.begin` aberto fora dele** é recusado: `'Db.exec': há uma transação aberta (Db.begin) fora do promise; use o Db antes do begin ou depois do commit`.

## kind

`Db.kind:db` diz o tipo do banco (`"sqlite"`, `"postgres"`, `"mysql"`), para gerar SQL específico de cada um.

## Erros

| Mensagem (exemplos) | Quando |
|---------------------|--------|
| `Db.query: SQL logic error: near "SELEC": syntax error (1)` | SQL errado (SQLite) |
| `Db.query: pq: syntax error at or near "SELEC" at column 1 (42601)` | SQL errado (PostgreSQL) |
| `Db.query: SQL logic error: no such table: nao_existe (1)` | tabela inexistente (SQLite) |
| `Db.query: abra o banco antes: ...` | chamada sem o `db` depois de `var db = Db.open:...` |

## Observações

- O arquivo do banco SQLite (`.db`, `.sqlite`, `-wal`, `-shm`) **nunca é servido** pelo `djo serve`.
- No SQLite há um escritor por vez: é de sobra para sites pequenos. Para muito acesso de escrita, ou vários servidores, use PostgreSQL ou MySQL.
- **MySQL 8.0** (rodado na homologation, container local): `last_id` vem preenchido (`{"changes": 1, "last_id": 1}`); `DECIMAL` volta como `String` (`"4.5"`); `BOOLEAN` volta como `1` ou `0`; `DATE` e `DATETIME` voltam como `Int` (segundos desde 1970, UTC) e aceitam `Date` e `DateTime` como parâmetro; `Db.begin`/`Db.rollback` desfazem. Erro de SQL: `Db.query: Error 1064 (42000): You have an error in your SQL syntax; ...`. Do que a documentação diz e **não foi testado**: MariaDB, `?tls=true`, e o fato de comandos `CREATE`/`DROP`/`ALTER` encerrarem a transação.

## Veja também

- [Capítulo 8: Banco de dados](../aprender/08-banco-de-dados.md)
- [Date e DateTime](data-e-hora.md)
- [Banco de dados (documentação original)](../../05-banco.md)

## Os exemplos desta página

Em `docs/_exemplos/`: `banco-basico.djo`, `banco-transacao.djo`, `banco-datas.djo`, `banco-pagina.djo`, os de erro `banco-erro-*.djo` e, para PostgreSQL e MySQL, as pastas `postgres/` e `mysql/` (precisam de um servidor de teste e das variáveis `DB_SENHA` e, no PostgreSQL, `DATABASE_URL`).
