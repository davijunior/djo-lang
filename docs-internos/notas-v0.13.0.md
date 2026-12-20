## djo v0.13.0 — congelamento da linguagem

(RASCUNHO local, nunca no git. Base: homologation 7c23815, a partir da v0.12.0. Nada publicado; push, tag e release dependem do OK do Davi. Itens marcados PENDENTE ainda não entraram.)

### ⚠ O que pode mudar o seu código (leia antes de atualizar)

1. **`const` e `enum` são palavras reservadas.** Uma variável, função ou parâmetro chamado `const` ou `enum` deixa de funcionar (erro de sintaxe: "é palavra reservada da djo"). `async` e `drop` **não** são reservadas: `async` só é palavra quando vem como `async:nome:args`, e `drop` é uma função nativa (testei: `var drop = 1` e `var async = 2` continuam valendo).
2. **Nomes de tipo não se repetem.** Duas structs, interfaces, enums ou variantes com o mesmo nome dão `type_duplicate` (antes a segunda substituía a primeira em silêncio). Só o REPL continua aceitando redeclarar.
3. **`const_shadow`:** uma variável, parâmetro, variável de laço (`each[x in ...]`, o `eng[...]` do `until`) ou parâmetro de `success`/`error` com o nome de uma `const` do `core/` é erro.
4. **O banco global foi removido.** `Db.open` solto e `Db.query:"sql"` (ou `exec`, `one`, `begin` etc.) sem o banco no 1º argumento são erro permanente (`db_global_removed`); `Db.query:nil:...` é `db_first_arg`. O jeito certo: `var db = Db.open:...` e passar o `db` adiante (`Db.query:db:"..."`, e como parâmetro das suas funções). `-db-strict` continua sendo aceito, mas é obsoleto e não faz nada. Rode `djo check` antes de atualizar: ele acusa o jeito antigo (`db_open_global`, `db_global_call`), mas **não** confere se as suas funções passam o banco corretamente.
5. **`f` solta repetida no `core/` é erro** (`function_duplicate`), no mesmo arquivo ou em arquivos diferentes; antes valia a última, em silêncio. A mensagem diz o arquivo e a linha da primeira. Uma `f` de página que repete uma do `core/` continua valendo só para a página. A convenção recomendada é um arquivo por struct (veja `docs/04-web.md`). Rode `djo check` no projeto antes de atualizar.
6. **Em `djo serve` sem `-dev`,** editar um arquivo do `core/`, ou criar ou apagar um, vale em até **1 segundo** (antes valia na hora). Com `-dev`, em scripts e nos testes, continua a cada uso.

### Constantes: `const`

```
const LIMITE = 5
const URL = "https://exemplo.com"
```

Valor fixo (sem chamada de função), sem reatribuir (`const_assign`) nem alterar por dentro (`push`, `del`, `drop`, `lista[0] = x`). Uma `const` em `core/` vale no projeto todo, em qualquer ordem; num booster ela é privada. Erros: `const_not_constant`, `const_duplicate`, `const_shadow`, `const_cycle`.

### Enum

```
enum Forma
    Circulo
        raio[Float]
    Quadrado
        lado[Float]
    Ponto
    f descreve
        return "forma"
```

Cada variante é uma struct filha do enum; o enum em si não se instancia. `match` casa por tipo (`case[Circulo]`, `case[Forma]`). Vale em `core/` e em boosters.

### `async` e concorrência real

- `async:f:args` começa uma função do projeto como um `promise{ return f:args }`; o erro sobe na espera. Só funções do projeto (`async_not_function`, `async_unknown_function`).
- **`djo serve -async-max N`** (1 a 32; também `DJO_ASYNC_MAX`, que vale para scripts e jobs) deixa até N `async`/`promise` rodarem de verdade ao mesmo tempo por página ou job. O padrão é **1: tudo em sequência, como sempre foi.** A saída entra no lugar onde o promise foi escrito; cada banco de fora ganha um handle próprio; o que passa do limite roda em sequência.
- Limites atuais: o orçamento de passos é por clone (o teto efetivo pode chegar a N vezes); um banco de fora com transação aberta não pode ser usado dentro do `async`.

### `drop`

`drop:lista:i` tira o item da posição `i` e o devolve; `drop:mapa:chave` tira a chave e devolve o valor (`nil` se não existia). Posição fora da lista é erro. Não vale em `const`.

### Reflexão de tipos

`Carro.fields` (`[{"name","type"}]`), `Carro.methods` (`[{"name","params"}]`, com herdados e promovidos) e `Forma.variants`. Só com o **nome** do tipo; numa interface vale só `methods`. Os tipos embutidos (`Arr`, `Map`, `String`) não têm isso.

### `djo check`

```
djo check [--json] [pasta]
```

Confere o projeto sem executá-lo: sintaxe de todos os `.djo` (inclusive `spec/`), `core/`, boosters, `rotas.djo`, `ask.djo`, `agenda.djo` e nomes. Acusa o jeito antigo do Db (`db_open_global`, `db_global_call`). Sai com 1 se houver erro. Rode antes de atualizar.

### Códigos de erro estáveis

A lista oficial está em `docs/01-basico.md` (43 códigos). **Um código nunca muda de nome nem some**; só se acrescentam novos. O texto da mensagem pode melhorar. Erro da linguagem sem código próprio chega como `"erro"` (reservado: `reject:"erro"` é recusado). Um teste do projeto trava isso a cada versão.

### Web

- **Mais rápido (medido, ver abaixo).** O `core/` é lido com bem menos trabalho por requisição, e os escopos do interpretador ficaram mais baratos.
- **Cache de rota:** toda resposta de rota com `"cache"` traz `X-Djo-Cache` (`hit`, `miss`, `bypass`, `off`), que aparece também no log (`cache=hit`; campo `cache` no JSON). `djo serve -no-route-cache` (ou `DJO_ROUTE_CACHE=off`) desliga o cache sem mexer nas rotas.

### Desempenho (medido nesta máquina, em Linux amd64; ordem de grandeza)

| | antes | depois |
|---|---|---|
| carga do `core/` com 200 arquivos, por requisição | 1,35 ms | 0,26 ms |
| laço de 1000 voltas com chamada de função | 2,19 ms | 0,56 ms |
| recursão `fib(18)` | 9,8 ms | 4,3 ms |
| agente JSON mínimo, 4 conexões | 3.394 req/s | 6.176 req/s |
| agente com SQLite, 4 conexões | 2.483 req/s | 3.405 req/s |

Em cálculo puro a djo continua bem atrás de Python (cerca de 6 a 7 vezes), Node e Go: é um interpretador de árvore. O `djo build` gera um executável que é o interpretador com o seu site dentro; **não** compila o programa.

### Front-end

Booster oficial `front`: `.djo.script` e `.djo.style` compilados em djo (veja `docs/19-front.md`). Aceita `drop`, struct, interface e `is`. A semântica do `async` do servidor **não** é a do `.djo.script`.

### Fica para depois da 1.0

Lambda/função anônima e `Arr.map`/`filter` por nome; `access_denied` como código da linguagem; `const` local escondida por variável de laço em bloco interno.

### O que NÃO foi verificado

- Windows, macOS e ARM (só Linux amd64).
- Desempenho: os números de carga vêm de uma máquina compartilhada (variam 30% entre rodadas); não medi Postgres, MySQL, mais de 200 arquivos no `core/`, disco lento nem o `djo build`; a rota de cálculo não escalou além de cerca de 2 núcleos e não investiguei por quê.
- `-async-max` com servidor real, `Job.run` dentro de async concorrente, `Http` real em paralelo.
- PostgreSQL e MySQL reais com o `async` concorrente e com esta versão.
- Booster com `enum` no `core/` próprio; REPL com enum; `fields`/`methods` de struct dentro de booster.
- `djo check` nos projetos do Hub, do curso e do portfólio (PENDENTE: medir a migração do Db; as sessões dessas equipes ainda não migraram).
- Cache de rota atrás de proxy ou CDN.
- Revisão independente do Vahrok de tudo o que entrou desde a v0.12 (PENDENTE).

Arquivos e SHA256: veja `SHA256SUMS`. Instalação: `install.sh`.
