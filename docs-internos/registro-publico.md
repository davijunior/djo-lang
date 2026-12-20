# Registro público de boosters: desenho (v1)

Status: **proposta, nada implementado**. Autor: Aurelion. Para aprovação do Vahrok e do usuário.
Base lida no código da v0.8.0: `boosters.go`, `boosters_pack.go`, `boosters_net.go`, `docs/12-boosters.md`, e do site `registro/`, `rotas.djo`, `deploy/`.

## 1. Resumo e recomendações

1. **Dois índices, dois escritores.** `indice.json` continua **só dos oficiais** e idêntico ao de hoje. Os de terceiros vão num arquivo novo, `comunidade.json`, escrito apenas pelo serviço de publicação. Clientes antigos nunca leem o novo; o serviço de publicação nunca escreve nos oficiais.
2. **Nome com dono: `autor/nome`.** O nome local (o que se escreve no código, `nome.funcao:x`) continua sendo um identificador simples. O `autor/` só existe no registro e no `boosters.lock`.
3. **Autor = conta do GitHub** (login por device flow, sem senha nossa). O servidor emite um **token de publicação** revogável; só o hash fica guardado.
4. **Sem assinatura do autor na v1.** Na v1 vale: token, versão imutável, autor fixado no lock (um nome não troca de autor) e SHA256 da árvore. Assinatura ed25519 do autor fica para a v2, com o campo já reservado no formato.
5. **Revisão por versão.** Comunidade sem permissão: publica direto depois da verificação automática. Comunidade com permissão: entra `nao_revisado`; o `add` mostra aviso forte e pede confirmação.
6. **Serviço de publicação separado** do site: outro usuário, outra porta, dados fora da pasta do site. Escrito em **Go, como subcomando `djo registry`** (só no perfil full), porque a verificação precisa do mesmo código do `pack`/`add`. O Job da v0.8.0 não serve para isso (ele roda funções djo, não código Go): a verificação roda numa fila interna do próprio serviço.
7. **O que fica fora da v1:** assinatura do autor, dependências entre boosters, painel web de autor, busca por categoria no site, espelhos oficiais, revisão por pares.

## 2. O que muda no risco (modelo de ameaças curto)

Um booster é **código que roda dentro do site de quem o instala**, com as permissões que declarou. Hoje só o dono do servidor publica; abrir o registro troca "confiança no operador" por "confiança em desconhecidos".

| Ameaça | Exemplo | Defesa na v1 | Risco que sobra |
|---|---|---|---|
| Autor malicioso com permissão | `Http` + `Env` leem segredos e mandam para fora | `nao_revisado` + aviso forte + confirmação; diff de permissões nas atualizações; revisão humana promove | O usuário pode confirmar sem ler. Mitigação só social. |
| Autor malicioso **sem** permissão | devolve HTML com `<script>`; gasta CPU | Limite de tempo da página já existe; a doc diz claramente que "sem permissão" **não** é "seguro" (a saída entra na página) | XSS por saída. Quem usa o booster precisa escapar/confiar. |
| Typosquatting | `markdwon`, `expect_`, `djo-markdown` | Oficiais reservados (sem prefixo); normalização e distância de edição contra oficiais e populares; handle com nome parecido de oficial fica retido | Nomes parecidos entre comunidade (`autor-a/pdf` × `autor-b/pdf`): o `add` mostra o autor |
| Roubo de token | token vaza num log ou CI | Hash no servidor; mostrado uma vez; expira (90 dias); revogável; nunca em URL, nunca em log, só em cabeçalho `Authorization`, só https; revogação pelo operador | Token roubado publica até ser revogado: por isso limites por token e aviso por e-mail/CLI de cada publicação |
| Sequestro de nome | o primeiro a publicar toma um nome bom | Namespace por autor: ninguém "toma" `pdf`, só `autor/pdf` | Autor some: o nome fica parado (operador pode transferir) |
| Atualização maliciosa de um booster bom | autor honesto vira malicioso, ou conta invadida | Diff de permissões com confirmação; versão nova de booster `revisado` volta a `nao_revisado` se mudar permissões; `yank`; o lock pina a árvore | Código que muda sem mudar permissões. Só a revisão ou a assinatura (v2) atacam isso. |
| Registro comprometido | atacante troca arquivo + SHA256 no servidor | `boosters.lock` guarda o SHA da árvore e o autor: quem já instalou percebe | **Primeira instalação** continua em confiança no servidor (TOFU). Assinatura do autor (v2) ou do índice reduz. |
| Abuso do upload | zip bomb, 10.000 versões, disco cheio | Mesmas regras do `pack` reaplicadas, extração em temporário, cotas e rate limit, serviço separado | Ver seção 8 |
| Interceptação | MITM | Só https (já é a regra do cliente) | – |

Honestidade sobre o modelo de permissões: ele é a **única** barreira. `Http`/`Env`/`File`/`Db` dão acesso amplo; "sem permissão" só garante que o booster não toca o mundo, não que a saída seja inofensiva.

## 3. Decisões de desenho

### 3.1 Nomes e donos (req. 2)

- Identificador no registro: `autor/nome`.
  - `autor`: `^[a-z][a-z0-9-]{1,38}$` (login do GitHub em minúsculas; logins fora desse formato não entram na v1).
  - `nome`: o mesmo de hoje, `^[a-z][a-z0-9_]{0,31}$`.
- **Nome local sem barra.** `djo booster add fulano/pdf` instala em `boosters/pdf/` e o código usa `pdf.render:x`. Se já existe um `pdf` local (ou um oficial com esse nome), o `add` para e pede `-como outro` (instala em `boosters/outro/`). O `booster.json` não muda; o apelido vive só na pasta e no lock. *(Isto exige que o `main.djo` do booster nunca dependa do próprio nome. Hoje não depende: o nome só vem da pasta e do manifesto. A checagem "a pasta se chama X, o `booster.json` diz Y" precisa aceitar o apelido gravado no lock: pendência de implementação.)*
- **Oficiais** (`markdown`, `expect` e os futuros): sem prefixo, no `indice.json`, só o operador escreve. O prefixo `djo/` é reservado, e `djo/markdown` é sinônimo de `markdown`.
- Handles reservados: `djo`, `official`, `oficial`, `admin`, `root`, `registry`, `registro`, `support`, `security` e os nomes dos oficiais.
- **Anti-typosquatting** (no envio e na criação do handle): normalizar (minúsculas, tirar `_` e `-`, trocar `0→o`, `1→l`, `rn→m`), recusar se a forma normalizada é igual a de um oficial; **reter para o operador** se a distância de edição ao oficial é ≤ 1. Vale para o `nome` e para o `autor`.
- Dono pode **transferir** um nome (`djo booster transfer fulano/pdf beltrano`) com aceite do outro; o operador transfere nos casos de abandono ou disputa.

Alternativa descartada: nomes globais "primeiro que publica leva" (estilo npm clássico). Gera disputa e squatting, e o nome curto é o que vai para o código de todo mundo. Se o usuário preferir, é trocar o `autor/` por reserva simples, ao custo de mais trabalho do operador.

### 3.2 Autenticação (req. 1)

Fluxo `djo booster login`:
1. O CLI chama `POST /api/v1/login`. O serviço inicia um **device flow do GitHub** (só o `client_id` do app OAuth, sem segredo no servidor) e devolve `user_code` + `verification_uri`.
2. A pessoa abre o endereço no navegador, digita o código e autoriza (escopo vazio: só identidade).
3. O CLI consulta `GET /api/v1/login/{id}`; o serviço confirma com o GitHub, cria o autor (handle = login em minúsculas) e emite o token.
4. Token: `djo_` + 32 bytes aleatórios em base32. O servidor guarda **só o SHA-256**. O CLI grava em `~/.config/djo/credenciais.json` (modo 0600; no Windows, na pasta do usuário). Em CI vale a variável `DJO_REGISTRO_TOKEN`.
5. Regras do token: expira em 90 dias (renova com novo login), até 5 por autor, revogável por `djo booster logout --revogar`, `djo booster tokens` (lista pelo apelido e último uso) e pelo operador. **Nunca** vai em URL nem em log: o servidor mascara o cabeçalho `Authorization`, e o CLI não imprime o token (nem em `-v`).

Alternativa mais simples para a v1 (sem GitHub): **convite do operador** (`djo registry autor add fulano` imprime um token de uso único). Dá controle total e zero dependência externa, mas o operador vira gargalo. Recomendo GitHub, com o **modo fechado** (`-fechado`: só quem o operador liberou) disponível desde o dia 1, para o caso de abuso.

### 3.3 Categorias, revisão e confirmação (req. 5 e 6)

Campos por versão (seção 5): `categoria` (`oficial` | `comunidade`) e `revisao` (`oficial` | `automatica` | `nao_revisado` | `revisado`).

| Caso | `revisao` | O que o `add` faz |
|---|---|---|
| oficial | `oficial` | como hoje (linha "atenção: pede permissão para…") |
| comunidade, sem permissão | `automatica` | mostra autor e licença; instala |
| comunidade, com permissão, `nao_revisado` | `nao_revisado` | aviso forte (as permissões e o que cada uma permite, em português) e **pede confirmação** (digitar o nome do booster). Sem terminal interativo, falha, a menos que se passe `-sim` |
| comunidade, com permissão, `revisado` | `revisado` | mostra "revisado em DATA por QUEM" e as permissões; confirmação simples |

- A revisão vale **para uma versão** (pelo SHA256). A versão nova nasce `nao_revisado`, salvo se o operador a promover (a promoção rápida na CLI do operador mostra o diff da versão revisada anterior).
- A **verificação automática** confere as permissões **de verdade**: percorre o AST do código em busca de chamadas `Http.`, `File.`, `Db.`, `Env.`, `Mail.`, `Job.`… e recusa o envio se usa um namespace restrito que o `booster.json` não declarou. Isso adianta o erro (hoje ele só aparece quando o código roda). A guarda em tempo de execução continua sendo a barreira real.
- **Atualização que aumenta permissões** (req. 6): comando novo `djo booster update [nome]` (hoje não existe; é `remove` + `add`). Compara a lista do `booster.json` instalado com a nova; se cresceu, mostra o diff (`+ Http`, `+ Env`) e exige confirmação; se não cresceu, só mostra o resumo. O mesmo diff aparece num `add` sobre uma pasta existente. O lock passa a guardar `permissoes` (opcional, `omitempty`; locks antigos usam o `booster.json` da pasta).

### 3.4 Versões, yank e retirada (req. 3)

- Versão imutável: o servidor recusa republicar o mesmo `autor/nome@versao` com conteúdo diferente (como o `pack` já faz). Mesmo conteúdo = idempotente.
- **Yank** (autor ou operador): marca `"retirada": {"motivo": "...", "em": "..."}` na versão. O arquivo **continua baixável** e continua no índice; só deixa de ser a `ultima` e o `add` sem versão a ignora. `add nome@versao` de uma versão yanked avisa e pede confirmação. Reversível (`unyank`).
- **Remoção por abuso** (só operador): apaga o arquivo e marca `"removida": true` com motivo; o `add` recusa. É a saída para malware.
- **Esclarecimento:** hoje o `boosters.lock` **não reinstala** nada (ele só confere a árvore em `boosters/`); então "o lock continua instalando" na prática significa "a pasta já instalada segue funcionando". Quem avisa o projeto é um comando novo, `djo booster status`, que consulta o registro e lista: versão yanked ou removida, versão nova, mudança de revisão. Não roda sozinho (nem no `serve`), para não fazer rede sem pedir.

### 3.5 Verificação no envio (req. 4)

O servidor reaplica **as mesmas regras do `pack`/`add`**, com o mesmo código Go:
1. `.tar.gz` até 8 MB; até 300 arquivos; 4 MB descompactado; só arquivos comuns; sem `..`, caminho absoluto, links (`unpackBooster`, `hashBooster`).
2. `booster.json` válido; `nome` igual ao da URL; `versao` válida e **maior** que a última do mesmo autor/nome (ou ao menos nova); `licenca` presente e numa lista permitida de identificadores SPDX (`Apache-2.0`, `MIT`, `BSD-2-Clause`, `BSD-3-Clause`, `ISC`, `MPL-2.0`, `CC0-1.0`, `Unlicense`); `permissoes` só entre as conhecidas.
3. `main.djo` obrigatório; fora do `core/` só ele; código só com `f`, `struct`, `interface` (`checkBoosterSource`).
4. Permissões usadas ⊆ declaradas (3.3).
5. Descrição presente (até 200 caracteres), sem controle de terminal.
6. O servidor **recalcula** o SHA256; o cliente manda o dele só para conferir.

Roda extraindo **só em diretório temporário**, num processo filho com limite de tempo (10 s), memória e arquivos, fora do diretório de dados. Falha = `recusada` com o motivo; nada vai para o índice.

Campo novo no `booster.json`: `"licenca": "MIT"` (obrigatório para publicar no registro público; opcional para uso local; os oficiais ganham `Apache-2.0`). Campos opcionais úteis: `"repositorio"`, `"site"`.

### 3.6 Integridade e assinatura (req. 7)

- Hoje: SHA256 do arquivo no índice (mesmo servidor) + SHA256 da árvore no lock. Protege de corrupção e de troca **depois** da instalação; não protege de um servidor comprometido na primeira instalação.
- **Assinatura do autor (ed25519)**: só ajuda se a chave pública for **fixada na primeira instalação** (TOFU) e o autor conseguir guardar a chave com segurança e rotacioná-la. Custos: gestão de chave (perda/rotação), fluxo `keygen`/`sign`, UX para quem nunca usou, e a primeira instalação continua sem prova de identidade. O ganho real (servidor comprometido não consegue forjar nova versão de um autor já instalado) pode ser **quase igualado na v1** fixando o **autor no lock**: o `add`/`update` recusa uma versão cujo autor mudou. Isso não cobre a conta do autor invadida, mas essa assinatura também não cobriria se a chave ficasse no mesmo computador.
- **Recomendação:** não na v1. Reservar `autor_chave` e `assinatura` (opcionais) no formato, para a v2 aceitar sem quebrar nada. Se o usuário quiser algo na v1, o melhor custo-benefício é **assinar o `comunidade.json`** com uma chave do operador (embutida no binário `djo`), que protege contra espelho/CDN adulterado, não contra o operador comprometido.

### 3.7 Abuso (req. 8)

Limites iniciais (configuráveis no serviço; valores são palpite, ajustar com dado real):

| Limite | Valor |
|---|---|
| Arquivo | 8 MB `.tar.gz`; 4 MB descompactado; 300 arquivos |
| Versões por autor por dia | 20 (5 por hora por token) |
| Boosters por autor | 50 |
| Cota de disco por autor | 200 MB |
| Cota total do registro | configurada pelo operador (alerta a 80%) |
| Requisições de escrita por token | 30/min; por IP: 60/min (nginx `limit_req` na frente) |
| Login | 10 tentativas por hora por IP |
| Contas novas | 10 por hora no total (freio contra criação em massa) |

Denúncia: `POST /api/v1/denuncias` (autenticada ou com e-mail), motivo livre ≤ 1000 caracteres, gera uma linha na fila do operador. Operador: suspende o autor (derruba tokens e esconde novas versões), retira/remove versões, transfere nomes. Toda ação do operador vai para um **registro de auditoria** (`eventos`) que o autor vê no que lhe diz respeito.

## 4. Comandos novos da CLI

Já existentes e inalterados: `search`, `add`, `remove`, `verify`, `pack`, `create`. Todos aceitam `-registro endereço` como hoje.

| Comando | Faz |
|---|---|
| `djo booster login [-registro url]` | device flow do GitHub; grava o token |
| `djo booster logout [--revogar]` | apaga o token local; com `--revogar`, invalida no servidor |
| `djo booster tokens` | lista os tokens do autor (apelido, criado, último uso) e permite `--revogar id` |
| `djo booster publish [pasta]` | `pack` + verificação local (as mesmas do servidor) + envio; mostra o resultado e o endereço da página |
| `djo booster yank autor/nome@versao [-motivo ...]` / `unyank` | retira/restaura uma versão |
| `djo booster transfer autor/nome novo-autor` | passa o nome (o outro precisa aceitar) |
| `djo booster update [nome]` | busca versão nova; mostra o diff de permissões; confirma |
| `djo booster status` | consulta o registro e avisa de versão yankada/removida, nova versão, revisão alterada |
| `djo booster add autor/nome[@versao] [-como apelido] [-sim]` | como hoje, com os avisos de 3.3 |
| `djo booster search [texto] [-oficiais]` | procura nos dois índices; por padrão mostra a categoria e a revisão |

Operador (`djo registry …`, só no perfil full; seção 7): `serve`, `autor ls|suspender|liberar`, `revisar autor/nome@versao [-sim|-nao]`, `remover autor/nome@versao -motivo`, `fila` (retidos e denúncias), `reconstruir` (refaz o `comunidade.json` do banco).

`djo booster publish` recusa publicar sem `licenca` e avisa, antes do envio, o que ficará público (nome, descrição, permissões, licença, autor).

## 5. Formatos

### 5.1 `booster.json` (campos novos)

```json
{
  "nome": "pdf",
  "versao": "1.2.0",
  "descricao": "Gera PDF simples a partir de texto.",
  "permissoes": ["File"],
  "licenca": "MIT",
  "repositorio": "https://github.com/fulano/djo-pdf"
}
```
`licenca` obrigatório para publicar; `repositorio` opcional (só https). Campos desconhecidos continuam ignorados pelas versões antigas do `djo`.

### 5.2 `indice.json` (oficial): **igual ao de hoje**

Mesmo `formato: "djo-boosters/1"`. Os oficiais ganham, opcionalmente, `licenca` e `categoria: "oficial"` (clientes antigos ignoram campos que não conhecem, pois `json.Unmarshal` os descarta; `readIndex` não usa `DisallowUnknownFields`).

### 5.3 `comunidade.json` (novo, escrito só pelo serviço)

```json
{
  "formato": "djo-boosters-comunidade/1",
  "gerado_em": "2026-12-01T10:00:00Z",
  "boosters": [
    {
      "autor": "fulano",
      "nome": "pdf",
      "descricao": "Gera PDF simples a partir de texto.",
      "licenca": "MIT",
      "permissoes": ["File"],
      "categoria": "comunidade",
      "ultima": "1.2.0",
      "versoes": [
        {
          "versao": "1.2.0",
          "url": "fulano/pdf/1.2.0/pdf-1.2.0.tar.gz",
          "sha256": "…",
          "tamanho": 20481,
          "publicada_em": "2026-12-01T09:58:11Z",
          "revisao": "nao_revisado",
          "revisado_por": "",
          "retirada": null,
          "autor_chave": "",
          "assinatura": ""
        }
      ]
    }
  ]
}
```
- `ultima` é a maior versão **aprovada na verificação automática e não retirada** (simples e previsível); o aviso forte do `add` cuida das `nao_revisado`. Versões `pendente`, `recusada`, `retida`, yankadas ou removidas nunca viram `ultima`. Isso atende ao ponto de não promover a "ultima" de terceiros sem critério.
- `url` é relativa ao índice, como hoje. `autor_chave`/`assinatura` ficam vazios na v1.
- Arquivos dos terceiros: `comunidade/autor/nome/versao/nome-versao.tar.gz`, servidos como estáticos pelo djolang (somente leitura).

### 5.4 `boosters.lock` (aditivo)

```json
"pdf": { "versao": "1.2.0", "sha256": "…", "origem": "https://…/fulano/pdf/1.2.0/pdf-1.2.0.tar.gz",
         "autor": "fulano", "registro_nome": "fulano/pdf", "permissoes": ["File"], "revisao": "nao_revisado" }
```
Campos novos com `omitempty`; um lock antigo continua válido, e um djo antigo ignora os campos novos. `autor` fixa o dono: um `update` cujo autor mudou é recusado.

## 6. API do serviço de publicação

Base `https://djolang.zfxsoftware.cloud/registro/api/v1` (nginx encaminha para o serviço de publicação). Corpo e respostas em JSON (exceto o upload). Erros: `{"erro": "mensagem em português"}`.

| Método e caminho | Auth | Faz |
|---|---|---|
| `POST /login` → `GET /login/{id}` | – | device flow; devolve o token ao concluir |
| `GET /eu` | token | o autor, os limites e o uso |
| `GET /tokens` / `DELETE /tokens/{id}` | token | lista e revoga |
| `PUT /boosters/{autor}/{nome}/{versao}` | token do `autor` | corpo = o `.tar.gz` (`Content-Type: application/gzip`, cabeçalho `X-Djo-Sha256`). Responde **202** `{estado: "pendente", id}` |
| `GET /boosters/{autor}/{nome}/{versao}/estado` | token | `pendente` \| `aceita` \| `recusada` (+ motivo) \| `retida` (anti-typosquatting) |
| `POST /boosters/{autor}/{nome}/{versao}/yank` e `/unyank` | token do autor | retira/restaura |
| `POST /boosters/{autor}/{nome}/transferir` | token do autor | inicia a transferência |
| `POST /denuncias` | opcional | `{booster, motivo}` |
| `GET /boosters/…` | – | leitura (espelha o `comunidade.json`; o CLI usa o JSON estático) |

Regras: o `PUT` é idempotente por `(autor, nome, versao, sha256)`. Corpo máximo 8 MB (o serviço também limita, além do nginx). O `PUT` grava em **quarentena** (`dados/quarentena/<id>`), a verificação roda numa fila interna com 2 trabalhadores e prazo de 30 s por item, e só depois do `aceita` o arquivo vai para `comunidade/...` e o índice é regerado: **arquivo temporário + `rename`**, com trava de arquivo (`flock`) contra dois uploads ao mesmo tempo. O CLI espera o estado por até 60 s.

## 7. O servidor e a operação

Composição (levantamento da Lissandra, só de arquivos locais):

- Hoje `/registro` é `Route.static` dentro da pasta do site; o `deploy-release.sh` **substitui a pasta inteira** (só preserva `releases/`). **Uploads dentro do site seriam apagados no deploy.**
- O serviço `djolang` roda com um usuário dono de `/opt/djo-lang` inteiro. Receber arquivos de terceiros nele é risco.

Proposta:

```
/opt/djo-lang/            site (djolang) — leitura apenas do registro
/srv/djo-registro/        dados do registro (fora do deploy do site)
    oficiais/indice.json + <nome>/<versao>/*.tar.gz     (escrito só pelo operador/deploy)
    comunidade/comunidade.json + <autor>/…              (escrito só pelo serviço de publicação)
    privado/registro.db   SQLite: autores, tokens (hash), versões, eventos, denúncias
    privado/quarentena/
```

- **djolang** (existente) passa a servir `/registro/` desta pasta, **somente leitura** (`Route.static`). Uma queda do upload não derruba a documentação.
- **djo-registro** (novo, `djo registry serve -dados /srv/djo-registro -addr 127.0.0.1:8432`): usuário próprio (`djo-registro`), `ReadWritePaths=/srv/djo-registro/comunidade /srv/djo-registro/privado`, sem acesso a `/opt/djo-lang` nem a `oficiais/`. `NoNewPrivileges`, `ProtectSystem=strict`, `PrivateTmp`, `MemoryMax`, `TasksMax`.
- **nginx**: `location /registro/api/` → `127.0.0.1:8432`, com `client_max_body_size 9m` **só nessa rota** (o resto continua em 2 MB), `limit_req` por IP e logs que **não registram o cabeçalho `Authorization`**. O resto de `/registro/` continua estático.
- **Por que Go e não um site djo:** a verificação é o mesmo código do `pack`/`add` (`unpackBooster`, `checkBoosterSource`, `hashBooster`); duplicá-lo em djo ou expô-lo por uma permissão nova seria pior. O `djo registry` é compilado só no perfil full (`!nodb && !noweb && !nonet`), então `tiny` e `nano` não crescem.
- **Sem dependência externa** além do GitHub no login (e o modo `-fechado` dispensa até isso com convites).

Dia a dia do operador:
1. `djo registry fila`: versões retidas (nome parecido com oficial, handle suspeito) e denúncias.
2. `djo registry revisar autor/nome@versao`: mostra o diff contra a versão revisada anterior e as permissões; `-sim` promove a `revisado`.
3. `djo registry remover …` para malware; `djo registry autor suspender`.
4. Backup do `privado/registro.db` e de `comunidade/` (diário); alerta de disco a 80%.
5. Rotação do `client_id` do GitHub, se necessário. Nenhum segredo de autor fica no servidor (só hashes).

**Desconhecido (depende da VPS; precisa de autorização do usuário para olhar):** espaço em disco livre, rotina de backup do `/opt/djo-lang`, versão do nginx e se há `limit_req` configurado, `systemd` (versão e `ProtectSystem` disponíveis), e como o `deploy-release.sh` preserva diretórios fora do site. Sem isso o plano de cotas e de backup é palpite.

## 8. Plano em fases

**Fase 0: preparar (sem expor nada)**
- Mover os dados do registro para fora da pasta do site e ajustar o `deploy-release.sh` (a mudança útil por si só). Campo `licenca` nos manifestos oficiais.
- `djo booster update`, `status`, diff de permissões no `add`/`update`, e `permissoes`/`autor` no lock. **Já valem para o registro de hoje** e não dependem do serviço novo. Teste de compatibilidade: um `djo` v0.8.0 contra o `indice.json` novo.

**Fase 1 (v1): publicar**
- `djo registry serve` (login GitHub, tokens, `PUT`, verificação, quarentena, `comunidade.json`, cotas e limites, auditoria), serviço separado, nginx, backup.
- CLI: `login`, `logout`, `tokens`, `publish`, `yank`, `unyank`, `add autor/nome` (com `-como`), `search` dos dois índices.
- Operador: `fila`, `revisar`, `remover`, `autor suspender`.
- Anti-typosquatting básico; categorias e avisos.
- Modo `-fechado` para a abertura gradual (começar com um grupo pequeno).

**Fase 2 (v2):** assinatura do autor (ed25519, chave no índice, fixada no lock), `transfer` completo, notificação de publicação por e-mail (via `Mail.send`), painel web do autor no site, estatísticas de download, espelho.

**Fora do escopo por enquanto:** dependências entre boosters, execução do booster num sandbox de processo/WASM para a categoria "sem revisão", pagamento/patrocínio, busca textual no site.

## 9. Pontos em que discordo ou ajusto os requisitos

- **Req. 2 (namespace)**: vale, mas o nome **local** não pode ter `/` (é um identificador no código), então o desenho separa nome do registro e apelido local (3.1). É mudança no `add` e no lock.
- **Req. 3 ("lock continua instalando")**: o lock hoje só verifica; reformulei como `status` (3.4). Se o usuário quer `djo booster install` (reinstalar tudo do lock), é recurso novo, pequeno e útil, mas fora da v1.
- **Req. 4 (verificação)**: a checagem de "permissões usadas ⊆ declaradas" por AST é **boa, não perfeita** (chamadas dinâmicas em tempo de execução não existem na linguagem hoje, então o AST cobre o caso; se isso mudar, a guarda de execução continua). Mantém-se como filtro, não como garantia.
- **Req. 5 ("sem permissão publica direto")**: concordo, com a ressalva do XSS pela saída (documentar). Sugiro, ainda assim, **retenção para o operador** no primeiro envio de cada autor novo, na fase de lançamento, para pegar abuso cedo (desligável).
- **Req. 7 (assinatura)**: fica para a v2 (3.6), com a justificativa lá.
- **Req. 10**: o serviço **não** é um site djo e **não** usa o Job (a verificação é código Go); é um subcomando do próprio `djo` (7).
- A `ultima` na v1 não espera revisão (5.3): a proteção é o aviso forte no `add`, não esconder versões.

## 10. Perguntas abertas para o usuário

1. **Login:** GitHub (recomendado) ou convites do operador no início? Aceita exigir conta do GitHub?
2. **Abertura:** começar `-fechado` (lista de autores liberados) e abrir depois, ou aberto desde o dia 1?
3. **Quem revisa** os boosters com permissão, e em que prazo? Sem isso, tudo fica `nao_revisado` para sempre (aceitável na v1?).
4. **Licenças aceitas:** a lista SPDX da seção 3.5 serve? Aceita código sem licença permissiva (proprietário)?
5. **Nomes:** `autor/nome` com apelido local (recomendado), ou prefere nomes globais, primeiro que publica?
6. **Limites** da seção 3.7 (20 versões/dia, 200 MB por autor, 50 boosters): ajustar? Qual o teto total de disco que o registro pode usar?
7. **Contato do operador** para denúncias e abuso (e-mail público) e **política de remoção** (prazo, quem decide).
8. **Autorização para a Lissandra/Aurelion lerem a VPS** (disco, nginx, systemd, backup) antes da fase 1.
9. **Domínio:** manter `djolang.zfxsoftware.cloud/registro/api` ou separar (ex.: `registro.…`)?
10. A **marca "revisado"** vale como endosso do projeto djo? (Implica responsabilidade: o texto precisa dizer o que foi revisado.)

## 11. O que eu perguntaria à Lissandra

1. O `deploy-release.sh` pode passar a **preservar** `/srv/djo-registro` (ou outra pasta fora do site) e fazer o `djolang` servi-la em `/registro/`? Como ficam as pastas `registro/` e `boosters/` do site hoje no deploy atual?
2. Um segundo serviço `systemd` (usuário `djo-registro`, porta 8432) cabe no padrão da VPS? Há `ProtectSystem=strict`/`MemoryMax` disponíveis?
3. nginx: versão, e dá para ter `client_max_body_size 9m` só em `/registro/api/` e `limit_req` por IP? Como mascarar `Authorization` no log?
4. Backup: onde, com que frequência, e ele alcança `/srv/…`? Quem restaura?
5. Disco livre e crescimento esperado; há alerta de espaço?
6. O site já tem uma página `/boosters`: ela lê `registro/indice.json`. Para mostrar os de comunidade (categoria, revisão, autor, licença), prefere que eu entregue o formato e você adapta o `boosters.djo.html`/`boosters_lista`, ou combinamos antes?
7. O DNS/TLS permite um subdomínio (`registro.…`) se o usuário preferir separar?

## 12. Não verificado

- Nada foi implementado nem testado; os valores de limites são estimativas.
- Não li o servidor (VPS), o `deploy-release.sh` linha a linha nem a config real do nginx; só os arquivos locais, e o resumo da Lissandra.
- Não testei se um `djo` antigo aceita um `indice.json` com campos extras (pelo código de `readIndex`, sim; falta o teste de compatibilidade da fase 0).
- Não avaliei o device flow do GitHub na prática (limites de taxa, apps OAuth de organização).
- A lista de permissões usadas por AST precisa de um levantamento dos nós de chamada antes de prometer 100% de cobertura.
