---
titulo: Sua primeira página web
trilha: Aprender
capitulo: 6
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; templates rodados pela linha de comando (djo pagina.djo.html), 68 exemplos ok nas duas. NÃO testado: djo serve, o mapeamento de URL, Http.query e formulários"
---

# Capítulo 6: Sua primeira página web

Até aqui seus programas escreviam no terminal. Agora eles vão escrever **HTML**, a linguagem das páginas web.

Dois termos:
- **HTML**: o texto com marcas (`<h1>`, `<p>`, `<li>`) que o navegador transforma numa página.
- **Template**: um arquivo HTML com **pedaços de código djo** no meio. A djo roda os pedaços e entrega o HTML pronto. Os templates têm a extensão `.djo.html`.

## Seu primeiro template

Salve como `lista.djo.html`:

```
{% var itens = ["pão", "<b>leite</b>", "café"] %}
<ul>
{% for{ each[item in itens] %}
  <li>{{ item }}</li>
{% } %}
</ul>
<p>Total: {{ len:itens }}</p>
{% if{ cond[len:itens > 2] %}
  <p>Vários itens.</p>
{% } else{ %}
  <p>Poucos.</p>
{% } %}
<p>Sem escapar: {{! "<b>negrito</b>" }}</p>
{# isto é um comentário #}
```

Rode `djo lista.djo.html`. Ele **imprime o HTML** no terminal:

```
<ul>
  <li>pão</li>
  <li>&lt;b&gt;leite&lt;/b&gt;</li>
  <li>café</li>
</ul>
<p>Total: 3</p>
  <p>Vários itens.</p>
<p>Sem escapar: <b>negrito</b></p>
```

## As quatro marcas do template

| Escreva | O que faz |
|---------|-----------|
| `{{ expressão }}` | imprime o valor, com o HTML **escapado** |
| `{{! expressão }}` | imprime **sem** escapar (cuidado, veja abaixo) |
| `{% código %}` | executa código djo, sem imprimir nada |
| `{# nota #}` | comentário: some do resultado |

**Escapar** é trocar `<`, `>` e `&` por códigos (`&lt;`, `&gt;`, `&amp;`) para o navegador **mostrar** o texto em vez de o ler como HTML. Repare no `<b>leite</b>`: na saída virou `&lt;b&gt;leite&lt;/b&gt;`, e o navegador mostra o texto `<b>leite</b>`. Já o `{{! ... }}` deixou `<b>negrito</b>` passar como HTML de verdade.

> **Regra de ouro:** texto que veio de uma pessoa (um comentário, um nome digitado) **sempre** com `{{ }}`. Use `{{! }}` só para HTML que **você** escreveu. Texto de usuário sem escapar permite que alguém injete código na sua página.

Nos templates, os blocos (`for`, `if`) **precisam de chaves** `{ }`, e `{% } else{ %}` fecha e abre num passo só.

## Reaproveitar pedaços: include

Um arquivo que começa com `_` (como `_rodape.djo.html`) **nunca é servido sozinho**: é um pedaço para reaproveitar.

`_rodape.djo.html`:

```
<footer>fim</footer>
```

`pagina.djo.html`:

```
<p>corpo</p>
{% include:"_rodape.djo.html" %}
```

Saída:

```
<p>corpo</p>
<footer>fim</footer>
```

## Erros comuns (com a mensagem real)

Variável que não existe. Repare que o HTML escrito **antes** do erro já saiu:

```
<p>{{ nome }}</p>
```

```
<p>erro (linha 1): variável 'nome' não existe
```

Bloco sem chaves num template:

```
{% if cond[1 > 0] %}
<p>x</p>
{% %}
```

```
erro (linha 1): em templates, o bloco 'if' precisa de chaves { }
```

`include` de um arquivo que não existe:

```
{% include:"_nao_existe.djo.html" %}
```

```
erro (linha 1): include '_nao_existe.djo.html': arquivo não encontrado
```

## Colocar no ar: djo serve

> **Não verificado:** esta seção e a seguinte vêm da documentação ([Web](../../04-web.md)); ainda não foram executadas para este capítulo.

Para ver as páginas no navegador, crie uma pasta com seus arquivos e rode:

```
djo serve -dev
```

O servidor liga em `localhost:8080`. O mapeamento de endereço para arquivo funciona como no PHP:

| Endereço | Arquivo executado |
|----------|-------------------|
| `/` | `index.djo.html`, `index.djo` ou `index.html` |
| `/sobre` | `sobre.djo.html` ou `sobre.djo` |
| `/estilo.css` | o arquivo, como está |

Arquivos e pastas que começam com `.` ou `_` **nunca** são servidos. Num template servido, você lê o que o navegador enviou, por exemplo `Http.query:"nome"` (o `?nome=Ana` do endereço); fora do servidor ele dá erro (`'query' só funciona em páginas servidas por 'djo serve'`), por isso o exemplo deste capítulo não o usa.

## Resumo

| Quero… | Escrevo |
|--------|---------|
| imprimir um valor (seguro) | `{{ valor }}` |
| imprimir HTML meu | `{{! html }}` |
| rodar código | `{% código %}` |
| repetir | `{% for{ each[x in lista] %} ... {% } %}` |
| decidir | `{% if{ cond[...] %} ... {% } else{ %} ... {% } %}` |
| reaproveitar | `{% include:"_pedaço.djo.html" %}` |
| ver rodando | `djo serve -dev` |

## Exercícios

1. Faça um template com uma lista de 3 itens seus e um `<h1>` com o título.
2. Ponha `<script>` dentro de um item e veja como o `{{ }}` o escapa.
3. Separe o título num `_topo.djo.html` e use `include`.

## Próximo capítulo

Formulários e rotas: receber o que a pessoa digita.
