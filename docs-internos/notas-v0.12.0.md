## djo v0.12.0 — banco por handle, texto com interpolação e acabamento

(RASCUNHO local, nunca no git. Base: homologation 4f2ae2c. Nada publicado; push, tag e release dependem do OK do Davi.)

### ⚠ O que pode mudar o seu código (leia antes de atualizar)

1. **`Db.open` agora devolve o banco.** `var db = Db.open:"..."` guarda um valor do tipo `Db`, que se passa como **1º argumento** das chamadas (`Db.query:db:"select ..."`). **`Db.open` solto** (sem `var`) continua funcionando como antes: define o banco padrão, e o **último aberto sobrescreve o anterior**. Esse jeito antigo **sai na v0.13**; migre para o handle. Se o seu projeto abre mais de um banco, é aqui que o "último sobrescreve" deixa de morder.
2. **`-db-strict` só vale em `djo serve` e `djo spec`**, não em script solto. Com ele, o `Db` sem banco no 1º argumento (jeito antigo) vira erro. Também por `DJO_DB_STRICT=1`.
3. **Dois handles do mesmo arquivo SQLite falham na hora** (`db_same_file`) quando um deles já tem transação aberta: antes isso travava ou corrompia a ordem das escritas. Use um handle só por arquivo.
4. **`Db.begin` tem prazo.** Se o banco não entrega a transação a tempo, o erro diz a causa em vez de pendurar.
5. **O `Rollback` automático do fim da execução**, quando falha, agora vai para o log (sem senha) e **não derruba** a execução.
6. **`lock_busy` sem captura numa página vira 503** com `Retry-After` (a espera que a página usou, de 1 a 30 s), não mais 500. Clientes e monitores que tratavam 500 como "trava ocupada" precisam rever. Num job nada muda (reagenda).
7. **Palavra nova com crase:** a crase (`` ` ``) passa a abrir um texto com interpolação. `"..."` **não mudou**. Um programa que usava crase fora de texto e comentário não existia (o lexer a recusava), então nada válido muda de sentido.

### Texto com crase e interpolação

```
print `oi {nome}, são {n * 2} itens`
print `{m["nome"]} tem {len:lista} itens`
```

- `{expr}` aceita qualquer expressão, inclusive chamada com `:` sem parênteses extras (a chave delimita). Números, `nil`, listas e mapas saem como no `print`.
- `\{` e `\}` escrevem chaves; vale também `` \` ``, `\n`, `\t`, `\"` e `\\`. O texto pode ter várias linhas.
- Erros com a linha certa: `interp_unclosed` (`{` ou crase sem fechar), `interp_empty` (`{}`), expressão inválida.
- **Nunca monte SQL com interpolação:** use `?` e parâmetros. Interpolar valor no SQL é injeção de SQL.
- Limitações conhecidas: no REPL, uma crase aberta numa linha ainda não continua na seguinte; dentro de um `{{ }}` de template, um `}}` dentro da expressão pode fechar cedo.

### Banco

- `Db.open:"${DATABASE_URL}"`: a variável inteira agora é expandida **antes** de decidir se o banco é SQLite, PostgreSQL ou MySQL (também em `Ask.db`). Antes, `${DATABASE_URL}` valendo `postgres://...` caía no SQLite.
- `Db.kind:db` devolve `"sqlite"`, `"postgres"` ou `"mysql"`.
- A doc do `promise` com transação foi corrigida (`docs/05-banco.md`): um `promise` **não captura** o erro de SQL de uma transação aberta **fora** dele (no PostgreSQL a transação fica abortada). O padrão que funciona é `begin`, escritas e `commit` **dentro do mesmo** `promise`.

### Web

- `Http.setcookie:"nome":"valor":{"max_age": segundos}`: validade do cookie. `0` apaga. Outra chave, valor que não é Int de 0 em diante ou 3º argumento que não é mapa dá erro. Sem o 3º argumento, nada muda (o cookie dura até fechar o navegador).
- `lock_busy` sem captura: 503 (ver acima).

### Testes e mensagens

- `Spec.try:"booster.funcao"` aceita função de booster; `expect.raises_code` (booster `expect`).
- A mensagem de `len:x * 2` (conta com chamada de 1 argumento que falha por tipo) agora sugere `(len:x) * 2`.
- O teste de FIFO do `lock` deixou de ser instável (só teste).
- Console (REPL): o bloco termina sozinho numa linha sem recuo; `else`, `elif`, `success`, `error`, `finally` e chaves abertas continuam o bloco.

### Fica para a v0.13

Remoção do Db global; `const` e `enum` (palavra reservada decidida); `djo check`; lista oficial de códigos de erro estáveis.

### O que NÃO foi verificado

- Windows, macOS e ARM (só Linux amd64).
- MySQL real com `${DATABASE_URL}` e `Db.kind` (PostgreSQL 16 foi testado pelo Vahrok no `db-open-env`).
- `Job` e `promise` com PostgreSQL **neste commit** (a Nissa testou no 125d1f3).
- `Retry-After` com espera maior que 1 s; `Http.setcookie` com `Secure` atrás de proxy.
- Interpolação: REPL com crase aberta e `}}` dentro de `{{ }}` (limitações acima).
- Revisão independente do Vahrok: homologation 4f2ae2c aprovada, com matriz própria e testes ao vivo (interpolação, `setcookie`, `lock_busy` 503 com espera de 1 s).

Arquivos e SHA256: veja `SHA256SUMS`. Instalação: `install.sh`.
