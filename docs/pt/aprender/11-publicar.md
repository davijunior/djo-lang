---
titulo: Publicar o seu site
trilha: Aprender
capitulo: 11
estado: lançada (v0.12.0)
testado_em: "NÃO testado. Este capítulo só descreve, a partir da documentação original (docs/09-empacotar.md, 04-web.md e 11-releases.md). Nenhum comando foi rodado: nem djo build, nem servidor, nem envio de arquivos."
---

# Capítulo 11: Publicar o seu site

> **Este capítulo não foi testado.** Ele explica o caminho a partir da documentação da djo, mas nenhum dos comandos abaixo foi executado para escrevê-lo. Compare sempre com a saída real do seu computador. **Publicar mexe em um servidor que tem dono**: mande arquivos e abra portas só com a autorização de quem cuida dele.

Nos capítulos anteriores o site rodou no **seu computador**, com `djo serve -dev`. **Publicar** é colocá-lo num computador ligado à internet (um **servidor**) para que outras pessoas o abram. A boa notícia: na djo, o site inteiro vira **um único arquivo**.

## Passo 1: gerar o executável

Na pasta que contém o seu site:

```
djo build
```

Isso gera um **único executável** em `dist/`, com o nome da pasta. Você pode escolher outra pasta ou outro nome:

```
djo build meusite              # empacota outra pasta
djo build -o app meusite       # escolhe o nome do arquivo
```

A documentação mostra uma saída como esta (de outro projeto):

```
app gerado: dist/blog (11.5 MB, 6 arquivos, modo serve)
rode com: ./blog -addr :8080
```

O executável é o próprio `djo` com o seu site compactado colado no fim. **Quem for rodar não precisa ter a djo instalada** nem copiar a pasta do site.

### O que entra, e o que fica de fora

Entra tudo da pasta, **menos**:

- arquivos e pastas que começam com `.` (como `.git` e `.env`);
- bancos de dados (`.db`, `.sqlite`): são dados, não código;
- as pastas `dist/` e `node_modules/`;
- o que estiver listado em um arquivo `.djoignore` (um padrão por linha, `#` para comentário).

Se o seu site tem a pasta `spec/` do capítulo 10, o `djo build` a ignora.

### A conferência antes de gerar

Antes de empacotar, o `djo build` **lê todo o código**. Se houver um erro de sintaxe, ele não gera nada e mostra o arquivo e a linha. Um erro que só aparece quando o código roda (como uma variável que não existe) **não** é pego: por isso os testes do capítulo 10 continuam importantes.

### Para outro tipo de máquina

O executável usa como base o `djo` que rodou o build, então serve para o mesmo sistema e a mesma arquitetura do seu computador. Para gerar para outro (por exemplo um servidor ARM), a documentação descreve a opção `-runtime`, apontando um `djo` daquele sistema. Veja `docs/09-empacotar.md`.

## Passo 2: levar para o servidor

Copie **só o executável** para o servidor. Como fazer a cópia (e qual usuário e pasta usar) depende de como o seu servidor foi montado e de quem manda nele: **peça a autorização e as instruções ao responsável**. Este capítulo não escolhe isso por você.

## Passo 3: rodar

No servidor:

```
./blog -addr :8080
```

Também vale a variável `PORT`: `PORT=8080 ./blog` equivale ao comando acima, e muitos serviços de hospedagem a definem sozinhos. As mesmas opções do `djo serve` valem aqui (`-addr`, `-dev`, `-allow-private`). **Não use `-dev` em produção**: sem ele, um erro de execução mostra só uma página genérica ao visitante (o detalhe vai para o log), que é o que você quer.

### Onde ficam os dados

No primeiro uso, o site é desempacotado numa pasta ao lado do executável (para o `blog`, a pasta `blog.d/`). Por isso o banco SQLite, os arquivos gravados e os envios ficam em pastas comuns, que você vê, copia e guarda em **backup**.

- **Outra pasta de dados:** `./blog -data /var/lib/blog` (ou a variável `DJO_DATA`).
- **Atualizar o site:** gere um executável novo e **troque o arquivo**. Ao iniciar, ele nota a versão nova, substitui os arquivos do site e **mantém os dados** (os `.db`, os envios e os logs).
- **Conferir a versão:** `./blog version`.

## Passo 4: HTTPS e o proxy

Para o endereço começar com `https://`, o comum é pôr na frente um **proxy** (nginx, Caddy, Traefik): um programa que recebe a conexão segura da internet e repassa para a djo em `127.0.0.1:8080`.

Sem ajuda, a djo vê uma conexão comum e **os cookies saem sem `Secure`** (a marca que diz "só mande este cookie por HTTPS"). Para a djo saber que o visitante usa HTTPS, o proxy envia o cabeçalho `X-Forwarded-Proto`, e a djo só o aceita **de um proxy confiável**. No nginx, a documentação usa:

```
proxy_pass http://127.0.0.1:8080;
proxy_set_header Host $host;
proxy_set_header X-Forwarded-Proto $scheme;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Real-IP $remote_addr;
```

Se o proxy está em outra máquina ou contêiner, informe o endereço dele com `-trusted-proxy` (por exemplo `-trusted-proxy 10.0.0.0/8`). Os detalhes, inclusive como o IP real do visitante chega à página, estão em `docs/04-web.md`, na seção "Produção atrás de um proxy".

## Lista antes de abrir ao público

- [ ] Os testes do capítulo 10 passam (`djo spec`).
- [ ] Nenhuma senha, chave ou token dentro do projeto: **o executável carrega o seu código-fonte** (só compactado). Use variáveis de ambiente ou arquivos criados no servidor.
- [ ] Os formulários têm o token CSRF (capítulo 7), e o login usa `Hash.password:` e `Session.renew:` (capítulo 9).
- [ ] Rodando sem `-dev`.
- [ ] Há cópia de segurança da pasta de dados (`blog.d/` ou a que você escolheu com `-data`).
- [ ] O HTTPS está ligado e os cookies saem com `Secure` (isto **não foi verificado** na documentação do Jace: confira no navegador).
- [ ] Você tem a **autorização do dono do servidor**.

## O que este capítulo não cobre

Instalar a djo no servidor a partir de um release (`install.sh`), publicar uma versão da própria djo (`release.sh`), configurar o proxy por completo, certificados, firewall e domínio. Isso é administração de servidor e foge de uma linguagem de programação; fica com quem administra o seu.

## Resumo

| Quero… | Faço |
|--------|------|
| gerar o executável | `djo build` |
| escolher o nome | `djo build -o app pasta` |
| rodar no servidor | `./app -addr :8080` ou `PORT=8080 ./app` |
| mudar a pasta de dados | `./app -data /caminho` |
| atualizar | trocar o executável por um novo |
| HTTPS atrás de proxy | `proxy_set_header X-Forwarded-Proto $scheme;` e `-trusted-proxy` se preciso |

## Exercício

Sem publicar nada: escreva, no papel, o que o seu site guarda em disco (banco? envios? arquivos?) e **onde** você faria o backup disso.

## Fim da trilha

Você foi do primeiro `print` a um site com páginas, formulários, banco, login e testes. O caminho seguinte é a **Referência**: uma página por função, para consultar quando precisar.
