# Pedidos do Hub: `Crypto.seal`/`Crypto.open` e timeout do `Http` por chamada (desenho curto)

Status: **proposta, nada implementado**. Autor: Aurelion. Para o Vahrok e a Leona. Base: homologation fb9dadc (`env.go`, `client.go`, `boosters.go`, `server.go`).

## 1. `Crypto.seal` / `Crypto.open`

**O que é.** Cifra autenticada AES-256-GCM, para guardar no banco credenciais de ERP por empresa. Só biblioteca padrão do Go (`crypto/aes`, `crypto/cipher`): **funciona em todos os perfis**, inclusive `nano` (não depende de rede, banco nem servidor).

```
var guardado = Crypto.seal:"token-do-omie":"empresa:42"     // texto cifrado, para o banco
var token = Crypto.open:guardado:"empresa:42"                // o texto original
```

**API**

| Chamada | Faz |
|---|---|
| `Crypto.seal:texto` | cifra com a chave atual; devolve um texto seguro para o banco |
| `Crypto.seal:texto:contexto` | o mesmo, **amarrando** o texto a um contexto (`"empresa:42"`) |
| `Crypto.open:cifrado` ou `Crypto.open:cifrado:contexto` | decifra; o contexto tem de ser o mesmo do `seal` |

O **contexto** (dado autenticado, o AAD do GCM) é o que impede copiar o texto cifrado da empresa 7 para a 42 e abri-lo lá. Recomendo que o Hub o use sempre. Não vai dentro do texto; quem abre tem de informá-lo.

**A chave.** Uma variável de ambiente do servidor, `DJO_CRYPTO_KEY`: 32 bytes em hexadecimal (64 letras e números). O `djo crypto newkey` gera uma (aleatória, do sistema) e imprime.

- **Ela nunca vira valor da linguagem.** O `Crypto` lê a variável por dentro, em Go. Para fechar o outro lado, **`Env.get` recusa os nomes que começam com `DJO_CRYPTO_`** (hoje `Env.get` devolve qualquer variável; sem isso um `Env.get:"DJO_CRYPTO_KEY"` mostraria a chave, e um booster com a permissão `Env` também).
- A chave **não aparece** em mensagem de erro, log, `Spec`, nem no `ps` (variável, não argumento de linha de comando).
- **Sem a chave:** `Crypto.seal: defina DJO_CRYPTO_KEY no ambiente do servidor (32 bytes em hexadecimal; gere uma com: djo crypto newkey)`. Chave com tamanho ou formato errado: erro igual, sem mostrar o valor. O `djo serve` **não sobe** com uma `DJO_CRYPTO_KEY` malformada (falha cedo, saída 2); sem a variável ele sobe normalmente (nem todo site usa).

**Formato** (versionado, para poder mudar o algoritmo): `djo1.<id da chave>.<base64url(nonce de 12 bytes + texto cifrado + etiqueta de 16 bytes)>`.

- `djo1` é a versão do formato. Uma versão desconhecida dá "formato não reconhecido".
- O **nonce** é aleatório de 96 bits, novo a cada `seal` (GCM aguenta até ~2^32 cifras por chave com nonce aleatório: sobra por muito).
- O **id da chave** são 8 letras hexadecimais de `sha256("djo-crypto-id" + chave)`: serve só para achar a chave certa na rotação, não revela a chave.
- Tamanho máximo do texto: 64 KB (credenciais cabem folgado; arquivos não são o caso).

**Rotação.** `DJO_CRYPTO_KEY` é a chave **atual** (a única que cifra). `DJO_CRYPTO_KEYS_OLD` guarda as **antigas**, separadas por vírgula (só abrem). O `open` olha o id e usa a chave certa. Rotacionar = pôr a nova em `DJO_CRYPTO_KEY`, mover a velha para `DJO_CRYPTO_KEYS_OLD`, reiniciar, e (quando quiser aposentar a velha) rodar um job que faz `Crypto.seal:(Crypto.open:x:ctx):ctx` em cada linha. Sem o id certo: `Crypto.open: não achei a chave deste texto (rotação?)`.

**Erros do `open`.** Texto adulterado, contexto errado ou chave errada dão o **mesmo** erro curto: `Crypto.open: não consegui abrir (chave errada, contexto diferente ou texto alterado)`. Sem detalhe (não ajuda um atacante). É erro de execução, capturável (`promise`/`error`), não `nil`: ignorar uma falha de cifra em silêncio é pior do que parar.

**Permissão de booster.** `Crypto` entra em `restrictedNS`: um booster precisa declarar `"permissoes": ["Crypto"]`, como `Env`, `Db` e `Http`.

**Servidor de teste e `djo spec`.** Sob o `djo spec`, **sem** `DJO_CRYPTO_KEY`, o runner cria uma chave aleatória **só da execução** (os testes cifram e decifram; nada que ficou cifrado vale no teste seguinte). Com a variável definida, ela vale. No `djo serve -dev` a falta da chave **continua sendo erro claro** (uma chave de desenvolvimento escondida deixaria dados que não abrem depois). O exemplo e o teste do Hub definem `DJO_CRYPTO_KEY` num `.env` de desenvolvimento.

**Fora desta versão.** Assinatura/HMAC (`Hash.hmac`, pedido 4: é pequeno, ver o fim), cifrar arquivos, chave por empresa derivada (KDF), integração com cofre/KMS.

**Testes:** vetores conhecidos (chave e nonce fixos num teste interno), ida e volta (vazio, acentos, 64 KB), mesmo texto cifrado duas vezes dá saídas diferentes, adulteração de cada parte, contexto errado, chave errada, rotação (antiga abre, nova cifra), formato desconhecido, `Env.get:"DJO_CRYPTO_KEY"` recusado, chave ausente/malformada, booster sem permissão, `djo spec` com chave efêmera, perfis (todos) e `-race`.
**Docs:** seção `Crypto` em `docs/06-referencia.md` e em `docs/04-web.md` (segredos), `Env.get` em 06 (nomes recusados), novo `djo crypto newkey` no README.
**Tamanho:** pequeno (cerca de um dia com testes e docs).

## 2. Timeout do `Http` por chamada

**Hoje:** `clientTimeout = 8 s` fixo (`client.go:28`), para conexão, TLS e a chamada inteira (inclui redirecionamentos).

**Proposta:** um **último argumento opcional, `timeout`**, depois dos cabeçalhos. Como o `Http` hoje só aceita um `Map` nos cabeçalhos (o `.` de valor padrão só vale para struct), passa a aceitar também **`nil`** no lugar deles (sem cabeçalhos extras):

```
Http.get:url:nil:30                            // sem cabeçalhos, timeout de 30 s
Http.get:url:{"Authorization": "Bearer x"}:"30s"
Http.post:url:corpo:nil:"2m"
```

- **Vale para os quatro** (`get`, `post`, `put`, `delete`): a posição é sempre a **seguinte aos cabeçalhos** (`get`/`delete`: 3º argumento; `post`/`put`: 4º).
- **Valor:** um `Int` em segundos ou um texto de duração (`"30s"`, `"2m"`; o mesmo parser do `timeout` do job). Sem o argumento, **8 s como hoje** (nada muda para o código existente).
- **Piso:** 1 s. **Tetos:** o do contexto onde roda:
  - **job:** no máximo **60 s** por chamada **e nunca além do que resta do `timeout` do job** (hoje a chamada ignora o prazo do job, porque usa um contexto sem prazo; passa a usar o do job). 
  - **página e `action` servidas:** no máximo **20 s** por chamada, e a **soma** das esperas de `Http` da página não passa de **25 s**, porque o servidor corta a resposta em 30 s (`WriteTimeout`). Passou do teto: **erro claro** (`Http.get: o timeout máximo aqui é 20 s`), não ajuste silencioso.
  - `djo spec` e scripts: teto de 60 s.
- O limite de **número** de chamadas (5 por página, 20 por job, `-jobs-http`) continua separado e vale igual.
- **Estouro do timeout:** como hoje, **não é erro**: `{ok: false, status: 0, error: "..."}` com o motivo `tempo esgotado (30 s)`. (Estourar o **prazo do job** no meio da chamada vira o erro fatal de timeout do job.)
- **`-http-timeout-max N` global**? Não recomendo agora: os tetos acima já protegem o servidor.

**Testes:** timeout curto contra um servidor lento (resposta ok:false), longo que passa, tipos inválidos, piso e tetos (job e página), soma da página, prazo do job cortando a chamada, os quatro métodos, `nil` no lugar dos cabeçalhos, compatibilidade (sem o argumento = 8 s).
**Docs:** `docs/04-web.md` (limites do `Http`), `docs/06-referencia.md` (assinaturas), `docs/16-jobs.md`.
**Tamanho:** pequeno (meio dia).

## 3. Os outros pedidos da Leona, em uma linha

- **Hash.hmac** (pedido 4): **trivial** (`crypto/hmac` + SHA-256, `Hash.hmac:chave:texto` em hexadecimal; uma hora com testes e doc). Pode entrar junto do `Crypto`.
- **Http local no `djo spec`** (pedido 5): pequeno (uma opção do runner, `djo spec -allow-private`), não trivial por causa da regra de SSRF; depois.
- **Concorrência por chave na fila** (pedido 3): médio (muda a fila e o motor), depois. Um contorno hoje: `key` única por empresa+método no `Job.run` evita duplicar, mas não serializa.
- **Limite por token** (pedido 6): médio, depois.
