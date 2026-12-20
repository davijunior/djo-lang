## djo v0.11.0 — erros melhores, testes de apoio e concorrência

### ⚠ O que pode quebrar código existente (leia antes de atualizar)

1. **`err["file"]` mudou de significado.** Até a v0.10, o campo `file` do erro (no `error{ [err] }` do `promise` e no `Spec.try`) só trazia valor para erros nascidos num **booster** (`"boosters/nome"`); para erros no `core/` era `nil`. Agora é o **arquivo onde o erro nasceu**: `"core/clientes.djo"` para uma função do `core/`, `"boosters/nome"` num booster, `nil` se foi direto numa página ou script. A `line` é a linha **nesse** arquivo. Quem testava `err["file"] == nil` para reconhecer erro do `core/` precisa rever.
2. **O mapa do erro ganhou a chave `stack`.** Specs que comparam o mapa inteiro do erro (`expect.eq:err:{...}`) passam a falhar; compare os campos (`msg`, `code`, `line`).
3. **`err["stack"]` mostra caminhos do projeto** (`core/clientes.djo`). Quem imprime o `err` inteiro numa página pública expõe esses caminhos. A resposta 500 em produção **não** mostra pilha nem caminhos; a pilha só aparece no log do servidor, em `djo serve -dev` e na saída de `djo arquivo.djo`.
4. **Textos de erro mudaram** (os `code` são o contrato; o texto pode melhorar). Quem comparava mensagens em specs com texto exato precisa ajustar ou passar a comparar `err["code"]`. Mudaram: variável/função/membro inexistente (agora com "quer dizer ...?" quando há nome parecido), número de argumentos errado (mostra a assinatura; a dica de parênteses só aparece quando um argumento é mesmo o nome de uma função), `*`/`+` entre tipos (dica de `Text.repeat`, `push`, `str`), `[ ]` em `nil` (diz qual expressão era `nil`), escape inválido em texto (lista os válidos), palavra reservada como nome de variável, `:` a mais / chamada aninhada sem parênteses, `nil` escrito dentro do SQL, função que o booster não expõe (lista as que expõe), `Json` usado como valor.
5. **Novos códigos de erro** (`err["code"]`, antes sempre `"erro"` nos erros da própria djo): `reserved_name`, `nested_call`, `namespace_as_value`, `invalid_escape`, `operator_types`, `wrong_arity`, `unknown_name`, `unknown_member`, `booster_function`, `nil_index`, `sql_nil_literal`, `lock_*`, `limit_args` e, no `Crypto`, `crypto_key_missing`, `crypto_key_invalid`, `crypto_open_failed`, `crypto_key_unknown`, `crypto_input_invalid`, `crypto_seal_failed`. Quem testava `code == "erro"` para esses casos precisa rever.
6. **Toda resposta ganha o cabeçalho `X-Request-Id`**, e `Http.header:"X-Request-Id"` passa a devolver o id (o do proxy, se válido, ou um `rq_...`).
7. **A fila de jobs ganha duas colunas** (`lock_resched`, `lock_key`), criadas sozinhas na primeira abertura. Voltar para uma djo mais antiga com a mesma fila funciona (as colunas extras são ignoradas), mas o `state` `waiting_lock` só existe na v0.11.
8. **`lock` é uma palavra com sentido novo no começo de um bloco** (`lock{ key[...] wait[...] ... }`). Não é reservada: `var lock = 1` continua valendo.

### Mudança de comportamento da cota de espera

Numa página, a espera de um `lock{ wait[...] }` **e** o `Time.sleep` dividem a **mesma cota de 2 segundos** por página (num job, o `timeout` dele). Uma página que já usava `Time.sleep` e passa a usar `lock` pode estourar a cota antes do que parecia. (`wait` é em segundos; `Time.sleep` é em milissegundos.)

### Só nos builds com web / com rede

`Http.request_id:`, `-log-format`, `-log-ip`, `Limit.enforce` e o `X-Request-Id` existem só nos builds com servidor web (não nos perfis `noweb`); o mock de Http (`Spec.http_mock`) não existe no perfil `nonet`. `lock`, `Limit.take` e os códigos de erro existem em todos os perfis.

### Mock nativo de `Http` no `djo spec`

`Spec.http_mock:"POST":url:{"json_has": {"call": "ListarContas"}}:{"json": {...}}`: respostas simuladas por método e URL (com `*` no fim), com condição opcional de corpo (`body_contains`, `json_has`), sequência de respostas, `{"timeout": true}`, `{"error": "..."}` e `delay_ms` **virtual** (não espera; conta na cota de 25 s da página). Depois do primeiro mock, uma chamada sem mock é um **erro** (nunca vai para a rede). `Spec.http_calls:` lista as chamadas (cabeçalhos sensíveis, senha da URL, `?token=` e campos sensíveis do corpo JSON saem mascarados); `Spec.http_calls_raw:` sai sem máscara. Vale para páginas, jobs e boosters. Veja [Testes](docs/14-testes.md).

**Novos recursos de spec:** `Spec.http_mock`, `Spec.http_calls`, `Spec.http_calls_raw`, `Spec.http_mock_clear`, `Spec.lock_hold`, `Spec.lock_release` e `Spec.limit_reset` (cada teste já começa com mocks, travas seguradas e contadores do `Limit` zerados).

### `Limit`: limite de uso por chave (token, empresa)

`Limit.enforce:chave:quantas:janela` responde 429 com `Retry-After` (corpo e cabeçalhos configuráveis) e `Limit.take` só conta. Janela deslizante, chave guardada como SHA-256, tabela de 50.000 chaves que **nunca expulsa uma chave viva** (cheia: `reason: "cheio"` / 503). **Contadores na memória do processo: somem no reinício e não valem entre instâncias.** Use chaves de quem já foi autenticado. Veja [Web](docs/04-web.md#limite-de-uso-por-chave-limit).

### `lock`: trava por chave

```
lock{
    key["omie:" + empresa + ":ListarContas"]
    wait[2]
    ...
}
```

Mesma chave uma de cada vez (fila FIFO), chaves diferentes em paralelo. Não deu a vez em `wait`: erro `lock_busy` (capturável). A trava tem prazo (30 s na página, o timeout do job num job); passou disso, é cedida e a execução antiga recebe `lock_revoked` no passo seguinte. **Janela residual:** uma chamada `Http`/`Db` já em andamento pode terminar depois da cessão, e o que já foi gravado não é desfeito. **Só vale dentro do mesmo `djo serve`** (script solto e outras instâncias não são excluídos). Num job, `lock_busy` sem captura **reagenda o job sem gastar a tentativa** (máx. 20×) e o job **reexecuta do começo**: ponha o `lock` no início da função. A mensagem de estouro da cota do `Time.sleep` agora lembra que o valor é em **milissegundos**. `lock_busy` sem captura numa página vira 500 (a 0.12 pode responder 503). Veja [Web](docs/04-web.md#trava-por-chave-lock) e [Jobs](docs/16-jobs.md).

### Erros melhores

Pilha de chamadas com arquivo e linha (`err["stack"]`, até 8 quadros), códigos estáveis, "quer dizer ...?" (só com nomes que você já enxerga; não sugere para nomes de até 2 letras) e dicas para os tropeços comuns. Tabela de códigos em [Erros e promises](docs/01-basico.md).

### Log estruturado sem segredos

`djo serve -log-format json` (uma linha por requisição: `ts`, `level`, `request_id`, `method`, `route`, `status`, `ms`, `bytes`, `ip`, `error_code`) e `-log-ip trunc|full|off` (padrão `trunc`). Só campos de uma lista fechada; `route` é o padrão da rota ou o arquivo (nunca a URL); query, cabeçalhos, cookies e corpo nunca entram. As mensagens passam por um depurador de segredos (rede de segurança, **não uma garantia**: o que o seu código imprime com `print` não é depurado). `Http.request_id:` devolve o id da requisição. O formato `text` continua igual (e registra o caminho da URL, sem a query).

### Fica para a v0.12 (pendências conhecidas)

- `lock_busy` sem captura numa página hoje vira **500 genérico**; a ideia é responder 503 com `Retry-After` curto (decisão a confirmar com o usuário).
- Erros: `Db.open` global vazando (resolve com o Db por handle), `until` com a condição invertida, `Time.sleep` solto em script que não espera, mensagem de caminho recusado em `File.read`/`Db.open`, `code` nos erros do `promise` sem cláusulas, `reject:err` que preserve a pilha.

### O que NÃO foi verificado

- Windows, macOS e ARM (só Linux amd64).
- Postgres e MySQL com `lock` (só SQLite), com o mock de Http e com os códigos novos.
- `lock`: a revogação por prazo ao vivo (30 s) só tem teste automatizado; um pânico Go real de código nativo dentro do bloco (simulado); a janela residual de uma chamada `Http`/`Db` em andamento (só documentada); job com `lock_busy` reagendado num servidor real.
- Log: atrás de um proxy real; `-log-ip trunc` com IPv6 só em teste de unidade; carga.
- `Limit`: 100.000 chaves vivas só pelo teste automatizado; uso em rota com `cache` (a doc manda não usar).
- Pilha de erro cruzando `promise` ou `job` (só testada dentro de função); `reject:err` relançado não preserva a pilha.
- Mock de Http: concorrência dirigida a vários mocks ao mesmo tempo só com `-race` em teste de unidade.

Arquivos e SHA256: veja `SHA256SUMS`. Instalação: `install.sh`.
