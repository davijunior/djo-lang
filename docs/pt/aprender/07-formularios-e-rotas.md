---
titulo: Formulários e rotas
trilha: Aprender
capitulo: 7
estado: lançada (v0.12.0)
testado_em: "homologation 4f2ae2c (= djo v0.12.0), 2026-12-07; djo serve em 127.0.0.1 por poucos segundos, 12 verificações ok (docs/_exemplos/testar-site-cap07.sh). NÃO testado: rotas.djo, upload de arquivo, Http.json, produção atrás de proxy"
---

# Capítulo 7: Formulários e rotas

No capítulo 6 você criou páginas. Agora a página vai **receber** o que a pessoa digita e responder a **endereços** diferentes.

A pasta usada neste capítulo está em `docs/_exemplos/sites/cap07/`. Para ver no navegador, entre nela e rode `djo serve -dev`; o site abre em `http://localhost:8080`.

## Endereço vira arquivo

A djo mapeia o endereço para um arquivo da pasta, como o PHP:

| Endereço | Arquivo |
|----------|---------|
| `/` | `index.djo.html` |
| `/sobre` | `sobre.djo.html` |
| `/estilo.css` | `estilo.css` (um arquivo comum, entregue como está) |
| `/posts/ola-mundo` | `posts/[slug].djo` |
| `/_topo` | **404**: arquivos que começam com `_` nunca são servidos |
| `/nada` | **404**: não existe |

O nome entre colchetes (`[slug]`) casa com **qualquer** trecho do endereço. Dentro da página, `param:"slug"` devolve o trecho (sempre como **texto**):

```
Http.setheader:"Content-Type":"text/plain; charset=utf-8"
print "post: " + (param:"slug")
```

Abrindo `/posts/ola-mundo`, a resposta é:

```
post: ola-mundo
```

## Ler o que veio no endereço: Http.query

Tudo depois do `?` no endereço é a **query string**. Em `/?nome=Ana`, `Http.query:"nome"` vale `"Ana"`. Se não veio, vale `nil`.

```
{% var nome = Http.query:"nome" ?? "visitante" %}
<h1>Olá, {{ nome }}!</h1>
```

| Endereço | Resposta |
|----------|----------|
| `/` | `<h1>Olá, visitante!</h1>` |
| `/?nome=Ana` | `<h1>Olá, Ana!</h1>` |
| `/?nome=<b>Ana</b>` (codificado) | `<h1>Olá, &lt;b&gt;Ana&lt;/b&gt;!</h1>` |

Na última linha o `{{ }}` **escapou** o HTML que alguém tentou injetar, como no capítulo 6.

## Qual é o método?

O navegador pede uma página com **GET** e envia um formulário com **POST**. A página sabe qual foi:

```
Http.setheader:"Content-Type":"text/plain; charset=utf-8"
print "método: " + Http.method:
print "caminho: " + Http.path:
```

Em `/metodo`, a resposta é `método: GET` e `caminho: /metodo`; enviando um POST, é `método: POST`.

## Um formulário seguro

Um formulário que **muda algo** (POST) precisa de uma proteção contra o **CSRF**: um site mal-intencionado fazendo o navegador de alguém enviar um formulário seu sem a pessoa saber. A djo resolve com um **token**: um código secreto que vai escondido no formulário e que a página confere ao receber.

`contato.djo.html`:

```
{% if{ cond[Http.method: == "POST"] %}
  {% if{ cond[not (Session.verify:(Http.form:"_token"))] %}
    {% Http.status:403 %}
    <p>token inválido</p>
  {% } else{ %}
    <p>Recebido de {{ Http.form:"nome" }}</p>
  {% } %}
{% } else{ %}
<form method="post">
  <input type="hidden" name="_token" value="{{ Session.token: }}">
  <input name="nome">
  <button>Enviar</button>
</form>
{% } %}
```

Passo a passo:

1. No **GET**, a página mostra o formulário. `Session.token:` gera o token e o põe num campo escondido (`type="hidden"`).
2. No **POST**, `Http.form:"nome"` lê o campo do formulário (`nil` se não veio) e `Http.form:"_token"` lê o token.
3. `Session.verify:` confere o token com o da sessão da pessoa. Se não bater, a página responde **403** (`Http.status:403`) e para.
4. Se bater, a página usa o que veio, **sempre com `{{ }}`**.

Resultados (rodados):

| Envio | Resposta |
|-------|----------|
| POST com o token certo e `nome=<b>Ana</b>` | `200`, `<p>Recebido de &lt;b&gt;Ana&lt;/b&gt;</p>` |
| POST com um token errado | `403`, `token inválido` |
| POST de quem não abriu o formulário antes (sem sessão) | `403`, `token inválido` |

> A **sessão** é a memória do servidor sobre cada visitante, ligada a um cookie. O capítulo 9 explica melhor. Aqui só importa: o token do formulário tem de ser o da **mesma** pessoa que o envia.

## Erros comuns

**Página que dá erro.** Com `djo serve -dev`, a mensagem aparece na página (**só use `-dev` em desenvolvimento**). Para esta página:

```
<p>antes</p>
{{ naoexiste }}
```

a resposta é um `500` com:

```
<h1>Erro na página</h1><pre>erro (linha 2): variável 'naoexiste' não existe</pre>
```

Sem `-dev`, o visitante vê só uma página de erro genérica, e o detalhe vai para o log do servidor.

**Esquecer o token.** Um formulário POST sem o campo `_token`, ou aberto por outra pessoa, volta `403`.

## Rotas declaradas (rotas.djo)

> **Não verificado:** o que segue vem da documentação ([Web](../../04-web.md#rotas-declaradas-rotasdjo)); não foi rodado para este capítulo.

O mapeamento por arquivo deixa **qualquer** `.djo` da pasta acessível. Para ter uma lista fechada, crie um `rotas.djo` na raiz: com ele, **só existe o que foi declarado**.

```
Route.get:"/":"paginas/inicio.djo.html"
Route.post:"/entrar":"paginas/entrar.djo"
Route.get:"/posts/{id}":"paginas/post.djo.html"
Route.static:"/assets":"publico"
```

## Resumo

| Quero… | Escrevo |
|--------|---------|
| um trecho do endereço | arquivo `[nome].djo` e `param:"nome"` |
| um parâmetro `?x=1` | `Http.query:"x"` |
| um campo de formulário | `Http.form:"campo"` |
| saber GET ou POST | `Http.method:` |
| proteger um formulário | `Session.token:` no campo `_token` e `Session.verify:` ao receber |
| responder com um código | `Http.status:403` |

## Exercícios

1. Crie `ola.djo.html` que mostre `Olá, <nome>!` usando `Http.query:"nome"`.
2. Crie `posts/[id].djo` que mostre o `id` e responda 404 (`Http.status:404`) se ele não for um número (dica: `int:`).
3. Mude o `contato.djo.html` para recusar nomes vazios.

## Próximo capítulo

Banco de dados: guardar o que as pessoas enviam.
