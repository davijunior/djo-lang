---
titulo: Banco de dados (SQLite)
trilha: Aprender
capitulo: 8
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 e homologation 4f2ae2c (= v0.12.0), 2026-12-07; 7 exemplos de SQLite ok nas duas (75 no total). PostgreSQL e MySQL: veja a Referência de Db. NÃO testado aqui: Db.page, o jeito antigo, db dentro de promise"
---

# Capítulo 8: Banco de dados

Um **banco de dados** guarda informação de forma organizada e a mantém depois que o programa termina. O **SQLite**, que vem **dentro** da djo, é um banco que é só um **arquivo** (sem servidor para instalar). Para falar com ele você usa **SQL**, a linguagem dos bancos.

Uma **tabela** é como uma planilha: **colunas** (os campos) e **linhas** (os registros).

## Seu primeiro exemplo

```
var db = Db.open:"loja.db"
Db.exec:db:"DROP TABLE IF EXISTS posts"
Db.exec:db:"CREATE TABLE posts (id INTEGER PRIMARY KEY, titulo TEXT, nota REAL, ativo INTEGER)"
var r = Db.exec:db:"INSERT INTO posts (titulo, nota, ativo) VALUES (?, ?, ?)":["Olá", 4.5, true]
print r
Db.exec:db:"INSERT INTO posts (titulo, nota) VALUES (?, ?)":["Tchau", nil]
var todos = Db.query:db:"SELECT * FROM posts ORDER BY id"
print todos
print todos[0]["titulo"]
print Db.one:db:"SELECT * FROM posts WHERE id = ?":[2]
print Db.one:db:"SELECT * FROM posts WHERE id = ?":[99]
print Db.kind:db
print db
```

Saída:

```
{"changes": 1, "last_id": 1}
[{"id": 1, "titulo": "Olá", "nota": 4.5, "ativo": 1}, {"id": 2, "titulo": "Tchau", "nota": nil, "ativo": nil}]
Olá
{"id": 2, "titulo": "Tchau", "nota": nil, "ativo": nil}
nil
sqlite
<Db sqlite loja.db>
```

Passo a passo:

1. `var db = Db.open:"loja.db"` **abre** (ou **cria**, se não existe) o arquivo e guarda o banco na variável `db`. O arquivo precisa terminar em `.db` ou `.sqlite`.
2. Todas as outras chamadas recebem o `db` **primeiro**: `Db.exec:db:"..."`.
3. `Db.exec` roda um comando que **muda** o banco (criar tabela, inserir, atualizar, apagar). Devolve um mapa: `changes` (quantas linhas mudaram) e `last_id` (o id da linha inserida).
4. `Db.query` roda um `SELECT` e devolve uma **lista de mapas**, um por linha. As colunas viram chaves: `todos[0]["titulo"]`.
5. `Db.one` devolve **só a primeira** linha, ou `nil` se não houver nenhuma (o `id = 99` não existe).
6. `Db.kind:db` diz o tipo do banco (`"sqlite"`) e `print db` mostra qual é, sem nunca mostrar senha.

O `DROP TABLE IF EXISTS` do começo só serve para o exemplo poder rodar várias vezes; em um site de verdade você usaria `CREATE TABLE IF NOT EXISTS`.

## Sempre use `?` nos valores

Nunca monte o SQL juntando texto. Passe os valores numa **lista**, na ordem dos `?`:

```
Db.query:db:"SELECT * FROM posts WHERE autor = ? AND nota > ?":[autor, 3]
```

Isso protege contra **SQL injection**: alguém digitar um pedaço de SQL num campo para fazer o banco obedecer a ele. Os valores aceitos são `Int`, `Float`, `String`, `Bool` e `nil` (que vira `NULL`, "sem valor").

Repare no resultado do exemplo: `true` foi gravado como `1` (o SQLite não tem verdadeiro/falso) e o `nil` voltou como `nil`.

## Transações

Uma **transação** junta vários comandos num pacote **tudo-ou-nada**: ou todos valem (`commit`), ou nenhum (`rollback`). É o que se usa para, por exemplo, tirar dinheiro de uma conta e pôr em outra.

```
var db = Db.open:"conta.db"
Db.exec:db:"DROP TABLE IF EXISTS posts"
Db.exec:db:"CREATE TABLE posts (id INTEGER PRIMARY KEY, titulo TEXT)"
Db.exec:db:"INSERT INTO posts (titulo) VALUES (?)":["Olá"]
Db.begin:db
Db.exec:db:"UPDATE posts SET titulo = ? WHERE id = 1":["Novo"]
Db.rollback:db
print (Db.one:db:"SELECT titulo FROM posts WHERE id = 1")["titulo"]
Db.begin:db
Db.exec:db:"UPDATE posts SET titulo = ? WHERE id = 1":["Novo"]
Db.commit:db
print (Db.one:db:"SELECT titulo FROM posts WHERE id = 1")["titulo"]
print Db.query:db:"SELECT titulo FROM posts WHERE titulo LIKE ?":["N%"]
Db.close:db
```

Saída:

```
Olá
Novo
[{"titulo": "Novo"}]
```

- `Db.begin:db` abre a transação, `Db.commit:db` confirma e `Db.rollback:db` **desfaz**: depois do primeiro `rollback` o título continuou `Olá`.
- Se a página terminar (ou der erro) sem `commit`, a transação é desfeita sozinha.
- `Db.close:db` fecha o banco. É opcional: ao fim da execução ele fecha sozinho.

## Erros comuns (com a mensagem real)

**1. Arquivo com outra extensão**

```
var db = Db.open:"x.txt"
```

```
erro (linha 1): Db.open: o arquivo precisa terminar em .db ou .sqlite
```

**2. SQL escrito errado.** A mensagem vem do próprio SQLite:

```
var db = Db.open:"erro.db"
Db.query:db:"SELEC 1"
```

```
erro (linha 2): Db.query: SQL logic error: near "SELEC": syntax error (1)
```

**3. Tabela que não existe**

```
erro (linha 2): Db.query: SQL logic error: no such table: nao_existe (1)
```

**4. Menos valores do que `?`**

```
var db = Db.open:"erro3.db"
Db.exec:db:"CREATE TABLE IF NOT EXISTS t (a INTEGER)"
Db.exec:db:"INSERT INTO t VALUES (?)"
```

```
erro (linha 3): Db.exec: missing argument with index 1
```

**5. Esquecer de passar o `db`.** Se você abriu com `var db = ...`, passe o `db` em **toda** chamada:

```
var db = Db.open:"erro4.db"
print Db.query:"SELECT 1 AS um"
```

```
erro (linha 2): Db.query: abra o banco antes: abra o banco com var db = Db.open:"arquivo.db" e passe-o: Db.query:db:"SELECT ..." (um var db = Db.open não define o banco padrão do jeito antigo)
```

## Outros bancos e o jeito antigo

> Os exemplos deste capítulo usam SQLite. Para PostgreSQL e MySQL, o que foi rodado está na [Referência de Db](../referencia/db.md).

- Com a mesma sintaxe, a djo fala com **PostgreSQL** e **MySQL**: muda só o texto do `Db.open:` (`"postgres://..."`, `"mysql://..."`). Para a senha, use uma variável de ambiente (`${DB_SENHA}`), nunca o texto no código.
- Existe um jeito **antigo** (`Db.open:"x.db"` solto, sem `var`, e `Db.query:sql` sem o banco). Ele está **obsoleto** e será removido na v0.13. Use sempre `var db = Db.open:...` como neste capítulo.

## Resumo

| Quero… | Escrevo |
|--------|---------|
| abrir o banco | `var db = Db.open:"arquivo.db"` |
| criar, inserir, mudar, apagar | `Db.exec:db:"SQL":[valores]` |
| ler várias linhas | `Db.query:db:"SELECT ...":[valores]` |
| ler uma linha | `Db.one:db:"SELECT ...":[valores]` |
| tudo-ou-nada | `Db.begin:db` ... `Db.commit:db` / `Db.rollback:db` |
| fechar | `Db.close:db` |

## Exercícios

1. Crie uma tabela `contatos` (nome, telefone), insira 3 e liste os nomes com um `for`.
2. Use `Db.one` com um `id` que não existe e trate o `nil` com `??`.
3. Faça duas atualizações dentro de uma transação e desfaça com `rollback`; confira que nada mudou.

## Próximo capítulo

Sessão e login: lembrar quem é a pessoa entre uma página e outra.
