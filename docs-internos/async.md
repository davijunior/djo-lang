# `async` na linguagem inteira (plano, nada implementado)

Autor: Aurelion. Para o Davi decidir. Pedido: levar à linguagem toda, já na próxima release (v0.13.0), o que o `djo-front` chama de `async`. Base: homologation 4f2ae2c (v0.12.0). Conversei com a sessão `djo-front-05` e li `djo-front/core/script.djo` e `docs/19-front.md`.

## 1. O que o `async` do djo-front é de verdade
- Sintaxe: chamada com prefixo, `async:nome:args`, onde `nome` é uma `f` do mesmo arquivo. Não é bloco nem modificador. Ex.: `async:animar_titulo:20:4096`.
- É **açúcar de compilação para JavaScript**: sai `(async () => { try { await f(args); } catch (e) { console.error(e); } })()`. Nada de goroutine, nada no interpretador Go (código só no booster, `core/script.djo:314-319`).
- Semântica: **dispara e esquece**. Concorrência cooperativa do event loop (uma thread só; nada roda em paralelo de verdade). Sem handle, sem canal, sem espera, sem cancelamento, sem limite. O retorno é descartado e o **erro vai para `console.error`** (some para quem chamou).
- Fora do `async:`, no front toda chamada a função assíncrona ganha `await` sozinha (inferência por ponto fixo).
- Testado só em compilação (2 specs); o JS gerado não foi executado em node nem navegador. Nada commitado (árvore da branch `front-compilador`).
- Conclusão: **só a sintaxe `async:nome:args` é aproveitável.** A semântica do front (erro engolido, nada de espera) é a errada para um servidor.

## 2. O que já existe no servidor (conferido em `promise.go`)
O `promise` da fase 1 já tem o que um `async` precisa, só que sequencial: o handle (`promiseHandle`), a entrega no primeiro uso (`evalValue`) e no fim da função (`runStmtPromise`), as regras de isolamento (variáveis de fora lidas como cópia funda, escrita recusada: `outerMsg`) e o `uniq` (roda ali, em sequência). O `Job` já roda em paralelo de verdade (`go func`, `job.go`).
Falta o que o `docs-internos/promise.md` chama de **fase 2**: `Interp.clone()`, contadores atômicos, cancelamento, limite de simultâneos, SQLite, `-race`. Esse é o item de maior risco do roadmap, que eu tinha na v0.14.

## 3. Proposta de semântica
`async:f:args` **é açúcar de `promise{ return f:args }`**, com o mesmo handle, as mesmas regras de isolamento e a **mesma espera estruturada**:
```
var a = async:buscar_clientes:empresa     // começa agora; a é um handle
var b = async:buscar_pedidos:empresa
print len:a                               // primeiro uso espera; erro sobe aqui
async:enviar_aviso:empresa                // sem var: roda e é esperado no fim da função
```
- **Nada fica solto:** um `async` não sobrevive à função que o criou. Diferença deliberada do front: lá um async sobrevive à função que o chamou; num servidor isso deixaria uma goroutine escrevendo numa resposta e numa transação já fechadas.
- **Erro:** não vai para o log e some (como no front). Sobe no ponto da espera (primeiro uso ou fim da função), com a `line` e o `file` de origem. Para tratar, `var r = promise{ return f:x }error{ [e] return nil }`, ou `Spec.try`.
- **Palavra contextual**, como `promise` e `lock`: `async` só vale seguida de `:`, como primeira coisa de uma instrução ou depois de `=`/`return`. `var async = 1` continua válido. A chamada a uma `f` **do projeto** (do core ou do arquivo); não aceita função nativa nem booster na primeira versão.
- **Isolamento, igual ao `promise`:** o que a função usa de fora vem por **cópia**; a função só devolve por `return`. Estado de página (`Session.set`, `redirect`, cookie, cabeçalho) dentro de um async: erro.
- **Banco:** como o v0.12 passou a handle por valor, o `async` só usa o `Db` que **recebeu por argumento**. Um handle com transação aberta fora do async: erro imediato (já é a regra do promise na seção 6 do `promise.md`). Cada async que abre transação a tem como sua.
- **Limites:** `-async-max N` por página/job (o `-promise-max` do desenho; padrão **4**, **1** nas placas `tiny` e `nano`) e teto do servidor (32). Passou do teto, não falha: o async roda em sequência, no fio de quem espera. Orçamento de passos, tempo e `Http` **somado e atômico** entre todos.
- **`djo spec`:** sempre em sequência (testes determinísticos).
- **Saída:** cada async escreve num buffer próprio, que entra na página na ordem do código, no momento da espera.

## 4. Plano por etapas (v0.13.0), com portão em cada uma
Cada etapa é uma branch a partir da homologation, com matriz completa e `-race` antes do merge, e **só avança com o portão verde**.

1. **Etapa A: sintaxe e semântica sequencial (baixo risco).** Parser: `async:f:args` vira o mesmo nó do `promise` com corpo `return f:args`. Handle, espera estruturada e isolamento já existem; só se reaproveita. Docs `01` e `06`; códigos `async_unknown_function`, `async_not_project_function`. ~20 testes. Roda sequencial: o resultado final é o que a fase 2 dará.
2. **Etapa B: `Interp.clone()` e `-race` verde (o miolo do risco).** Um interpretador por async: global copiado fundo, mapa de funções clonado, `dbs` sem transação, lista de jobs própria, `webState` só de leitura. Contadores do orçamento (`steps`, `outCalls`, `slept`, `wrote`) atômicos num `budget` compartilhado; cancelamento conferido no `tick`. Teste que roda a mesma função em **50 async**, com `-race` em **todos** os perfis e `GOMAXPROCS=2`. **Portão:** `-race` limpo no estresse. Se não passar, a v0.13.0 sai só com a etapa A (sintaxe sequencial, "ainda sem paralelismo real") e o resto vai para a v0.14.
3. **Etapa C: ligar a concorrência.** `-async-max` e o teto do servidor, **padrão 1 no começo** (sequencial) até o operador ligar; testes de SQLite (uma conexão, escritas se enfileiram) e de Postgres e MySQL reais (Vahrok e Nissa); `Job` e `promise` com banco real. **Portão:** testes ao vivo do Vahrok com carga real.
4. **Etapa D: docs, NOTAS, avisos.** `docs/06`/`01`, guia "quando async ajuda" (espera de rede ajuda; SQLite não), diferenças para o `djo-front` (erro sobe; nada sobrevive à função), tabela de códigos de erro, aviso para a extensão VS Code e o linguist (realce de `async`; outros donos).

## 5. Riscos e o que NÃO se promete
- **O maior risco continua sendo o `-race`**: 3 a 4 vezes o risco da fase 1 do `promise`. Já a v0.13.0 carrega `const`, `enum`, `djo check` e a remoção do Db global; somar concorrência real aumenta a chance de a release atrasar. A etapa A sozinha é segura de entregar.
- SQLite abre uma conexão só: async que escrevem no mesmo `.db` se enfileiram, sem ganho. O ganho vem de espera de rede (`Http`) e de Postgres/MySQL.
- A semântica do `async` do front e a do servidor **são diferentes** (erro e vida útil). A doc dos dois precisa dizer isso; senão quem migra do front espera "erro some no console".
- Não verificado: nada foi implementado nem executado; o `djo-front` não foi rodado em node nem em navegador.

## 5b. Fora da v0.13.0 (reavaliar depois)
- **Canais (`chan`) e `select`** (esperar o primeiro de vários resultados). Não há desenho. Como o `async` devolve um handle, um `first:a:b` poderia vir depois; é ideia, não plano. O `async` e o `promise` copiam os valores de fora e devolvem só por `return`, então não há canal nem memória compartilhada.
- Cancelamento por quem chamou (`context`), `async` de função nativa ou de booster, e `async` que sobrevive à função que o criou (o `go` solto do Go).

## 6. Decisões para o Davi
1. `async:f:args` como **açúcar de `promise` com espera estruturada** (recomendo), em vez de fogo e esquecimento como no front?
2. Erro **sobe** na espera (recomendo), em vez de ir para o log?
3. `async` como **palavra contextual** (recomendo), como `lock` e `promise`?
4. Primeira versão aceita só **função do projeto** (recomendo), sem nativa nem booster?
5. Padrão do `-async-max`: **1 (sequencial)** na 0.13.0 até o operador ligar (recomendo), ou 4 ligado?
6. A v0.13.0 só sai com a concorrência real se o **portão do `-race` passar**; senão sai a etapa A e a B vai para a v0.14 (recomendo esse portão)?
7. Quem avisa o `djo-front` (diferenças de semântica) e a extensão do VS Code.

## Paralelos com o Go (para a doc)
`go f(x)` = `async:f:x` (proposto) | `go func(){}()` = `promise{}` | `defer` = `finally{}` (não roda nas falhas fatais) | `recover` = `error{ [e] }` | `panic` = `reject:` | `sync.Mutex` = `lock{}` (só no mesmo `djo serve`) | `sync.WaitGroup` = espera estruturada no fim da função | fila de workers = `Job.run` (paralelo de verdade) | `chan` e `select` = não há (ver 5b).
