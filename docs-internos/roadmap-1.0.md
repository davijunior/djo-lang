# Replanejamento das entregas até a djo 1.0.0

## Contexto
A djo saiu de v0.5.0 a v0.11.0 entre 14 e 19/11/2026 (quase um release por dia). Não há roadmap escrito: o plano da 1.0 estava espalhado em conversas e em `docs-internos/`. A homologation está em `125d1f3` (Db por handle já mesclado) e há branches prontas fora dela. O Davi definiu a 1.0.0 como: **"tudo" (inclusive paralelismo real, VS Code, linguist, registro) + GraphQL funcionando**, com **poucas versões temáticas**, **const e enum**, **Postgres/MySQL verificados + `djo check`** obrigatórios, e **Linux amd64/arm64 e macOS** como plataformas garantidas.

**Resposta ao "dá?":** dá, com duas condições: (1) o GraphQL entra com um **escopo fechado** (subconjunto abaixo) e **depois** de `const`/`enum`/structs congelados, porque o schema sai das structs; (2) o paralelismo do `promise` (fase 2) é o item de **maior risco** e ganha uma versão só para ele. Não há GraphQL hoje (nada no código nem nas docs): é trabalho novo do zero.

## Estado de partida (conferido no git)
- Na homologation `125d1f3`: Db por handle, lock, Limit, jobs, promise fase 1, spec.
- Prontas, **fora** dela, sem merge: `lacunas-lissandra` (c4411af), `db-open-env` (9e29893), `interpolacao` (15627a9, sem revisão do Vahrok), `repl-bloco` (da50aee), `lock-teste-fifo` (3311cfa), `enum` (a19e774, sem testes/docs).
- Pendências de decisão: 503+Retry-After para `lock_busy`; `Http.setcookie` com validade (sugestão: 3º arg `{"max_age": n}`); contar/desligar cache por rota; `enum` como palavra reservada.

## Linha do tempo por tema (5 versões + RC)

### v0.12: "Banco e acabamento"
Entra tudo que já está pronto, mais o que fecha o v0.11.
- Mesclar, com OK do Davi e revisão do Vahrok: `lock-teste-fifo` primeiro (estabiliza a matriz), depois `db-open-env`, `lacunas-lissandra`, `repl-bloco`, `interpolacao`.
- Fazer: item 4 da Nissa (doc do `promise` com `Db.rollback`, só texto), `Http.setcookie` com validade (decisão de desenho), mensagem do `Job.status` com id em texto, `lock_busy` → 503 + `Retry-After` (decisão).
- NOTAS da v0.12: `var db = Db.open` x `Db.open` solto, `-db-strict` só em serve/spec, `db_same_file`, aviso de Rollback no log, guia de migração do Db.
- Portão: matriz completa + Postgres 16 e MySQL 8 reais (Vahrok/Nissa) + OK do Davi para push/tag/release.

### v0.13: "Congelamento da linguagem"
Tudo que muda a sintaxe ou quebra, de uma vez, antes de qualquer promessa de estabilidade.
- Remover o Db global: `Db.query:sql` sem banco vira erro permanente (`db_global_removed`); Hub, curso e portfólio migrados **antes** (Leona/Lissandra).
- `const` (constantes; valem também em booster) e `enum` (decidir a palavra reservada; testes, docs, REPL e `match` por tipo já esboçado na branch `enum`).
- `djo check`: prova que o projeto não usa o jeito antigo e acusa erros estáticos óbvios.
- Auditoria de compatibilidade: lista oficial de **códigos de erro estáveis**, funções nativas e sintaxe; REPL com blocos `promise`/`lock`; cache de rota (contar/desligar) se o Davi decidir.
- Portão: nada mais com `deprecated`; doc da linguagem revista por inteiro; Postgres/MySQL reais.

### v0.14: "Concorrência"
- `promise` fase 2 (já desenhada em `docs-internos/promise.md`): `Interp.clone()`, contadores atômicos, cancelamento, `-promise-max`, espera estruturada; `djo spec` continua em sequência.
- Verificar `Job`/`promise` com Postgres e MySQL reais (risco apontado pela Lissandra e pela Nissa).
- Portão: `-race` e testes de estresse em **todos** os perfis (`GOMAXPROCS` baixo), com 50 promises sobre a mesma função.

### v0.15: "GraphQL e ferramentas"
- **GraphQL nativo** (`Route.graphql`): schema gerado das structs; `query` e `mutation` chamando funções/actions do projeto; variáveis, alias, fragmentos simples, `__typename` e introspecção básica; erros no formato GraphQL; limites de profundidade/tamanho/tempo; autenticação e CORS como as outras rotas. **Fora da 1.0:** subscriptions, federação, `@defer`/`@stream`, upload.
- Ferramentas (outros donos, em paralelo): extensão do VS Code publicada, PR do linguist, registro público de boosters (`docs-internos/registro-publico.md`).
- Portão: suíte de conformidade contra consultas reais de cliente (ex.: curl e um cliente GraphQL comum), `-race`.

### v1.0.0-rc.1 e v1.0.0: "Congelar e provar"
- Só correção de bug, doc e verificação; **nenhuma funcionalidade nova**.
- Plataformas garantidas: Linux amd64/arm64 e macOS (Intel e Apple Silicon), com testes; Windows, FreeBSD e placas (tiny/nano) em "melhor esforço", declarado na doc.
- Revisão final de segurança (sessões, cookies, SQL, segredos), de desempenho, de docs, de exemplos; guia de migração 0.x → 1.0; política de versão (semver) escrita.
- Portão: matriz completa + servidores reais + macOS + RC usado por Hub, curso, portfólio e loja da Nissa por um período combinado sem regressão.

## Dependências (ordem importa)
`db-handle` → remoção do Db global (v0.13) → promise concorrente (v0.14, precisa de handle por conexão) → GraphQL (v0.15, precisa de structs/const/enum estáveis) → 1.0.

## Responsáveis
Aurelion: núcleo e testes. Vahrok: revisão e matriz independente. Leona: migração do Hub e do curso. Lissandra: site, docs publicadas, extensão e linguist. Nissa: loja em Postgres como cliente de prova. **Davi: toda decisão de desenho e todo push/tag/release/deploy.**

## Riscos
1. **Promise concorrente**: 3 a 4 vezes o risco da fase 1; se estourar, a 1.0 sai com o paralelismo marcado "experimental" (decisão do Davi, não minha).
2. **GraphQL**: o maior risco é o escopo crescer; o subconjunto acima é o limite.
3. **macOS sem máquina**: não há macOS aqui; precisa de CI (GitHub Actions) ou de uma máquina; a garantia depende disso.
4. **Máquina com pouca RAM**: a matriz leva minutos; GraphQL e `-race` pesam mais.
5. **Compatibilidade**: tudo que quebra precisa entrar até a v0.13; depois só se acrescenta.

## Decisões que ainda dependem do Davi
`enum` como palavra reservada; 503 para `lock_busy`; `Http.setcookie` com `max_age`; cache de rota (contar/desligar); se a 1.0 espera pelo paralelismo ou o marca experimental; como testar macOS.

## Verificação do plano (por versão)
`gofmt`, `go vet`, `go test` nos 7 perfis e `-race` (`~/.local/bin/djo-matriz.sh`); testes com servidor real (`DJO_TEST_PG`, `DJO_TEST_MYSQL`); revisão do Vahrok; `release.sh` só gera; publicação manual com OK explícito do Davi (push, tag, release, conferência de `main` = tag e `SHA256SUMS`).

## Primeiros passos após a aprovação
1. Gravar este roadmap em `docs-internos/roadmap-1.0.md` (nunca no git).
2. Pedir ao Davi o OK para mesclar `lock-teste-fifo` e as demais branches da v0.12, uma de cada vez, com matriz entre elas.
3. Fazer o item 4 (doc) e levar ao Davi as decisões de `setcookie` e `lock_busy`.

## Decisão do Davi (2026-12-07)
- `const` entra na **v0.13.0** (junto de `enum` como palavra reservada, `djo check` e a remoção do Db global). Confirmado por ele, não é só plano.
