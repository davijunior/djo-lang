---
titulo: Instalar e rodar
trilha: Aprender
capitulo: 1
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07. Rodados: djo version, os 3 exemplos, djo new, download do tar.gz Linux amd64 e sha256sum -c (OK). Não rodados: extração e cópia, install.sh, REPL, djo serve com o site do djo new, Windows e macOS"
---

# Capítulo 1: Instalar e rodar

Neste capítulo você instala a **djo** (uma linguagem de programação para sites e sistemas pequenos), roda seu primeiro programa e cria um site pronto.

Antes de tudo, dois termos:
- **Terminal**: a janela onde você digita comandos (no Linux e no macOS, "Terminal"; no Windows, "PowerShell").
- **Programa** (ou *script*): um arquivo de texto com instruções que a djo executa, de cima para baixo.

## 1. Instalar

> **Parcialmente verificado:** o endereço, o download e a conferência SHA256 do `.tar.gz` do Linux foram conferidos. A extração, a cópia, o `install.sh` e os outros sistemas (macOS, Windows, ARM) ainda não foram executados.

A djo é **um arquivo executável só**, sem nada mais para instalar. Você **não precisa** ter a linguagem Go.

Cada versão publicada traz um arquivo por sistema e processador. O nome tem a forma `djo-<versão>-<perfil>-<sistema>-<processador>`. O perfil `full` (o padrão: servidor web, SQLite, tudo) e o sistema mais comum rendem, por exemplo:

| Sistema | Arquivo da v0.12.0 |
|---------|--------------------|
| Linux (PC, 64 bits) | `djo-v0.12.0-full-linux-amd64.tar.gz` |
| Linux (ARM 64 bits) | `djo-v0.12.0-full-linux-arm64.tar.gz` |
| macOS (Apple Silicon / Intel) | `djo-v0.12.0-full-darwin-arm64.tar.gz` / `...-darwin-amd64.tar.gz` |
| Windows (64 bits) | `djo-v0.12.0-full-windows-amd64.zip` |

Placas e roteadores pequenos usam os perfis `tiny` ou `nano` (veja [Builds e IoT](../../07-builds.md)).

**Jeito 1: baixar o arquivo.** Baixe o arquivo do seu sistema e o `SHA256SUMS` da pasta da versão, `https://djolang.zfxsoftware.cloud/releases/v0.12.0/`, confira a soma e extraia o `djo` para uma pasta que esteja no seu `PATH`. No Linux (PC, 64 bits):

```
curl -O https://djolang.zfxsoftware.cloud/releases/v0.12.0/djo-v0.12.0-full-linux-amd64.tar.gz
curl -O https://djolang.zfxsoftware.cloud/releases/v0.12.0/SHA256SUMS
grep "full-linux-amd64.tar.gz" SHA256SUMS | sha256sum -c -
tar -xzf djo-v0.12.0-full-linux-amd64.tar.gz
mkdir -p ~/.local/bin
cp djo-v0.12.0-full-linux-amd64/djo ~/.local/bin/djo
```

O terceiro comando deve responder `djo-v0.12.0-full-linux-amd64.tar.gz: OK`. Se não responder `OK`, **não instale** o arquivo.

**Jeito 2: o instalador (`install.sh`).** Ele escolhe o arquivo pelo seu sistema, **confere o SHA256** e só então instala em `~/.local/bin` (se a soma não bater, não instala nada):

```
curl -fsSL https://djolang.zfxsoftware.cloud/releases/v0.12.0/install.sh -o install.sh
DJO_BASE_URL=https://djolang.zfxsoftware.cloud/releases/v0.12.0 DJO_VERSION=v0.12.0 sh install.sh
```

`DJO_BASE_URL` e `DJO_VERSION` são obrigatórias. Opcionais: `DJO_PROFILE` (`full`, `tiny` ou `nano`) e `DJO_DIR` (onde instalar).

> `PATH` é a lista de pastas onde o terminal procura programas. Se `~/.local/bin` não estiver nela, o comando `djo` não será encontrado: acrescente essa pasta à lista.

### Conferir

```
djo version
```

Você verá uma linha como esta (a versão e o sistema mudam conforme a sua máquina):

```
djo v0.12.0 (perfil full) linux/amd64 — servidor web: sim, banco SQLite: sim, Http.get/post: sim
```

Se apareceu algo assim, está instalado.

## 2. Seu primeiro programa

Crie um arquivo chamado `ola.djo` com este conteúdo:

```
print "Olá, mundo!"
```

No terminal, na pasta onde salvou:

```
djo ola.djo
```

Saída:

```
Olá, mundo!
```

`print` escreve na tela o que vem depois dele. O texto fica entre aspas.

## 3. Uma variável

Uma **variável** é um nome que guarda um valor. Crie `ola-variavel.djo`:

```
var nome = "Ana"
var anos = 30
print "Olá, " + nome
print anos + 1
```

Saída:

```
Olá, Ana
31
```

- `var nome = "Ana"` cria a variável `nome` guardando o texto `"Ana"`.
- O `+` junta textos (`"Olá, " + nome`) e soma números (`anos + 1`).

## 4. Quando dá erro

Se você usar uma variável que não existe, a djo diz **em que linha** foi:

```
print "começo"
print nome_que_nao_existe
```

```
começo
erro (linha 2): variável 'nome_que_nao_existe' não existe
```

O programa roda até a linha com problema e **para ali**. O `começo` saiu porque estava antes do erro. Ler a mensagem com calma costuma resolver.

## 5. Criar um site pronto

```
djo new meusite
```

A djo cria a pasta `meusite` com um site de exemplo e escreve na tela o que criou:

```
projeto 'meusite' criado em meusite (modelo site)

  README.md
  agentes/nota.djo
  agentes/notas.djo
  core/notas.djo
  paginas/inicio.djo.html
  paginas/nota.djo.html
  paginas/notas.djo.html
  publico/estilo.css
  rotas.djo

próximos passos:
  cd meusite
  djo serve -dev
  djo agent localhost:8080     # o site como um agente o vê
```

O `djo new` **recusa** uma pasta que já tem arquivos, para não sobrescrever nada.

### Ver o site no navegador

> **Não verificado:** o que segue descreve o servidor segundo a documentação ([Web](../../04-web.md)); ainda não foi conferido com o site criado por `djo new`.

```
cd meusite
djo serve -dev
```

`djo serve` liga um servidor na sua máquina, por padrão em `localhost:8080` (abra `http://localhost:8080` no navegador). O `-dev` faz os erros aparecerem na página, o que ajuda enquanto você aprende. Para parar, aperte `Ctrl+C` no terminal.

## Outros jeitos de rodar

> **Não verificado:** os dois jeitos abaixo vêm da documentação e ainda não foram rodados para este capítulo.

- `djo` sozinho abre o **REPL**, onde você digita uma linha e vê o resultado na hora.
- `djo pagina.djo.html` roda um modelo de página e imprime o HTML.

## Resumo

| Quero… | Comando |
|--------|---------|
| ver a versão | `djo version` |
| rodar um programa | `djo arquivo.djo` |
| criar um site pronto | `djo new nome` |
| ver o site no navegador | `djo serve -dev` |

## Exercícios

1. Crie `eu.djo` que mostre seu nome e sua idade somada a 10.
2. Provoque um erro de propósito (use uma variável que não criou) e leia a mensagem.
3. Rode `djo new teste` duas vezes e veja o que acontece na segunda.

## Próximo capítulo

[Capítulo 2: valores e variáveis](02-valores-e-variaveis.md) (a escrever).
