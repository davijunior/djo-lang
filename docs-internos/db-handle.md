# Db por handle (v0.12): desenho revisado (proposta, nada implementado)

Autor: Aurelion. Para o Vahrok e a Leona revisarem. Base: homologation 3e31663. Revisa a 1ª versão com as 6 exigências da Leona e os 2 ajustes do Vahrok. Decisão do usuário (2026-11-19): pode quebrar a compatibilidade antes da 1.0; o `Db.open` global fica obsoleto.

## Hoje (confirmado no código)
`Db.open:"x.db"` não devolve nada: grava o banco em `in.dbs` (`db`, `tx`, `kind`), **um por execução**. Todas as chamadas (`Db.query:sql`, `Db.begin`...) usam esse. Reabrir troca o banco e **desfaz a transação**. O pool já é do processo (`dbConns`, por caminho), então abrir de novo é barato. O `promise` desfaz a transação aberta dentro do bloco olhando `in.txOpen()`/`in.closeTx()` (um banco só). 22 usos de `in.dbs` em `db.go` e arredores.

## Proposta

```
var db = Db.open:"app.db"                         // agora DEVOLVE um handle
var audit = Db.open:"postgres://${DB_URL}"        // vários bancos ao mesmo tempo
var rows = Db.query:db:"SELECT * FROM t WHERE id = ?":[1]
Db.begin:db
Db.exec:db:"UPDATE ...":[...]
Db.commit:db
```

### Forma
- O handle é o **1º argumento** das chamadas (`Db.query/one/exec/page/begin/commit/rollback`). Sem mudança de parser. (Forma `db.query:sql` fica fora; reavaliar se a linguagem ganhar método em valor.)
- **Discriminador pelo tipo do 1º argumento:** `Db` = API nova; `String` = API antiga. **`nil` NÃO cai no caminho antigo:** `Db.query:nil:...` dá `Db.query: o primeiro argumento é nil (a variável do banco ou do SQL está vazia?)`, com o `code` `db_first_arg`. Qualquer outro tipo: `Db.query: o primeiro argumento é um banco (var db = Db.open:"app.db") ou um texto SQL (modo antigo), mas recebeu <tipo>`. Todas as mensagens citam a função (`Db.query:`), pedido da Leona.

### O tipo `Db` (valor opaco)
- Implementação: `*dbHandle` (ponteiro) com `kind`, `*sql.DB` (do pool do processo), `tx *sql.Tx`, `execID` (a execução que o criou), nome para exibir.
- `print db` → `<Db sqlite app.db>` / `<Db postgres host/nome>` **sem usuário nem senha**; `Json.encode:db` e uso como **chave** de Map = erro claro; `type:db` = `"Db"`; `db == db` compara o ponteiro.
- **Pode ficar em campo de struct e em valor de Map/Arr e ser passado a funções e a `Spec`** (exigência 1 da Leona): é um valor comum; só não serializa. Struct com campo `db[Db]`: o tipo `Db` entra na lista de tipos aceitos nos campos e `params[db[Db]]`.
- **Dentro de `promise{}`** (exigência 2): o corpo trabalha com **cópia funda** das variáveis de fora (`deepCopy`). O handle é copiado **por referência** (o ponteiro é o mesmo), nunca clonado: o corpo usa a MESMA conexão e a MESMA transação. Teste obrigatório: `recifrar_credenciais` do Hub: `Db.begin:db` fora, escrita dentro do promise, falha → tudo desfeito (tudo ou nada).

### Transação por handle (exigência 3)
- `Db.begin:db` abre a transação **nesse handle**; `commit`/`rollback` fecham. Funções que recebem outro handle não atrapalham. Transação **entre dois handles não é atômica** (documentar).
- A execução mantém a lista dos handles que **ela** criou/tocou (`in.handles`). `closeTx` do fim da página/job/spec passa a desfazer **todas** as transações abertas.
- **Comportamento ATUAL do `promise` com transação (lido em `promise.go:228-262` e `:393`; corrige o que eu havia escrito):** NÃO há savepoint e NÃO há rollback total. São duas regras: (a) se há `Db.begin` aberto **fora** do promise, qualquer `Db.*` **dentro** do bloco é **recusado** com erro (`'Db.query': há uma transação aberta (Db.begin) fora do promise; use o Db antes do begin ou depois do commit`), porque a conexão é do pai; (b) se o bloco **abriu** uma transação e **falhou**, ela é desfeita (`closeTx`) e as escritas dela somem; se o bloco teve sucesso e não deu commit, a transação segue aberta para o pai. **Mantenho exatamente isso, por handle:** a recusa vale para o handle que tem transação aberta fora (`promOuterTx` passa a ser o conjunto de handles com transação aberta ao entrar no promise); handles SEM transação fora podem ser usados no bloco; o bloco que abre transação num handle e falha desfaz só as dos handles que ele abriu.
- **Consequência para o teste do Hub (`recifrar_credenciais`):** "begin fora, escrita dentro do promise" HOJE é erro, não "desfeito"; e continuará sendo. O caso tudo-ou-nada que funciona é: o `begin`, as escritas e o `commit` **dentro do mesmo bloco** (falha → tudo desfeito, nada gravado), ou o `begin` e as escritas **fora** de qualquer promise com `rollback`/`commit` explícito. Testes: (1) begin fora + Db dentro do promise → erro com a mensagem acima e **nada gravado** depois do rollback de fora; (2) begin+escrita+falha dentro do bloco → nada gravado; (3) begin+escrita+sucesso dentro e commit fora → gravado; (4) o mesmo com 2 handles, só um com transação aberta fora: o outro é usável dentro. Se a Leona precisar de savepoint ("escrita dentro do promise desfeita sem desfazer o resto da transação de fora"), é **recurso novo** (`SAVEPOINT` por promise), fora da v0.12 salvo decisão contrária.
- `lock{}` dentro de transação continua erro (`lock_in_transaction`): a checagem passa a olhar **qualquer** handle com transação aberta na execução.

### Fim da execução, jobs, outras execuções (exigência 4)
- O pool é do processo: não há `Db.close` obrigatório. `Db.close:db` (opcional; só se alguém pedir) desfaz a transação e invalida o handle.
- **Handle vindo de outra execução** (guardado em global e usado numa página/job diferente) = erro `db_stale`: `Db.query: este banco foi aberto por outra execução (um job abre o próprio banco no começo: var db = Db.open:...)`. A mensagem diz exatamente isso (exigência 4). O Hub não guarda handle em global; um job abre o seu.

### Permissões, erros, segredos
- Permissão de booster `Db`: igual; o handle só existe para quem tem a permissão.
- `${VAR}` na URL e `Env` reservado: sem mudança. `Db.open` falha como hoje, com a URL redigida (`redact`). **O handle nunca expõe a URL** (print, erro, log, `stack`).

## Compatibilidade e quebra planejada
1. **v0.12:** API nova entra. O jeito antigo **continua funcionando**. Regra que separa os dois modos sem ambiguidade: **`Db.open` usado como instrução solta (resultado descartado) = modo antigo: grava o "banco padrão" da execução e, como hoje, DESFAZ a transação do padrão anterior**; **`var db = Db.open:...` (resultado usado) = modo novo: não mexe no padrão nem em nenhuma transação.** Assim o código antigo se comporta byte a byte como hoje (decisão minha, diverge da preferência do Vahrok de "manter aberta": no modo antigo o handle antigo fica inalcançável, então manter a transação aberta deixaria uma transação de escrita órfã segurando o banco, e no SQLite reabrindo o MESMO arquivo travaria a própria execução; e no modo novo a pergunta não existe, pois cada handle tem a sua). Teste: instrução solta troca o padrão e desfaz a transação (como hoje); `var a`/`var b` com begin em `a` e open de `b`: a transação de `a` continua aberta.
2. **Modo estrito (ajuste 1 do Vahrok):** `djo serve -db-strict` (ou `DJO_DB_STRICT=1`) e `djo spec -db-strict`: `Db.query:sql` sem handle vira **erro** (`code db_global_removed`) com a receita. Serve para o Hub, o curso e o portfólio **provarem** que não sobrou chamada antiga ANTES da v0.13. Sem a flag, só um aviso no log (uma vez por rota, só em `-dev`). No modo estrito, `Db.open` como instrução solta também é erro.
3. **`djo check`: FORA da v0.12** (decisão do Vahrok): só o `-db-strict`, que é a prova real. Um `djo check` geral entra na v0.13 e pode incluir a checagem do Db.
4. **v0.13 (congelamento):** remover o padrão global: `Db.query:sql` sem handle vira erro permanente com a receita de migração; `Db.open` segue devolvendo o handle.
5. **Migração:** Hub (~65 usos em core + ~42 em specs; `abrir_controle`/`abrir_empresa` passam a devolver o handle e `garantir_empresa` vira conferência do handle), curso (4 arquivos, 6 `Db.open`) e portfólio. Receita no docs (`Db.query:` → `Db.query:db:`).
6. **Spec:** o spec abre o banco com `var db = Db.open:...` dentro do próprio teste (já é o que a Leona faz). **Sem handle implícito.**

## Erros novos (fechados com o Vahrok)
- `db_first_arg` (1º argumento nil ou tipo errado), `db_global_removed` (modo estrito e, na v0.13, sempre), `db_stale` (handle de outra execução), `db_closed` (`Db.close:db` ou uso de um handle já fechado: `Db.close: este banco já foi fechado`).
- **Handle em `Job.run`/`Job.later` (serialização):** erro claro `Job.run: um Db não vai num job; abra o banco dentro do job (var db = Db.open:...)`, com o `code` `db_job_arg`, seja o Db argumento direto, seja dentro de lista/mapa/struct. Idem `Json.encode` e outras serializações (sessão, cache).

## Testes
Obrigatório extra: **dois handles SQLite com transações abertas ao mesmo tempo, um dando rollback sem afetar o outro, sob `-race`.** Mais os de promise e de compatibilidade listados acima.

Dois bancos ao mesmo tempo (SQLite + SQLite; SQLite + Postgres no perfil com Postgres); transação em um sem afetar o outro; handle em campo de struct, valor de Map e parâmetro; `promise` com o handle de fora (mesma transação) e falha desfazendo só os handles tocados no bloco; handle de outra execução (`db_stale`, mensagem do job); `print`/`Json.encode`/log/`err["stack"]` sem a senha; 1º argumento `nil` e de tipo errado (mensagem cita a função); caminho antigo (todos os testes atuais passam sem mudança); `-db-strict` (erro com receita; e **não** erra para chamada com handle); `lock` em transação com handle; perfis `nodb`/`nopg`/`nomysql` (`db_off.go` ganha os mesmos nomes); `-race` com handles distintos no mesmo pool; Hub: spec de rotação (`recifrar_credenciais`).

## Docs
`docs/` do banco reescrito com o handle; seção "Migrando do Db.open global" (receita + `-db-strict` + `djo check`); referência (06). **Tamanho:** médio/grande (a parte mecânica do código é `in.dbs` → handle; o difícil é o `promise` e o registro de handles).

## Dúvidas abertas (para vocês)
Fechadas pelo Vahrok: `djo check` fora; `db_stale` = erro; nomes dos códigos ok; `max_conns` fora. **Em aberto:** (a) a regra de compatibilidade do item 1 (instrução solta = antigo e desfaz; `var` = novo) diverge da preferência dele; (b) savepoint por promise é recurso novo, fora da v0.12 salvo decisão contrária.

## Fora desta proposta
Pool configurável por handle, `Db.close` obrigatório, método no valor (`db.query`), transação distribuída.
