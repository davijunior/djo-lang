# Interpolação de texto (proposta, nada implementado)

Autor: Aurelion. Para o Davi e o Vahrok decidirem. Base: homologation 3e31663.

## Problema (confirmado no interpretador v0.11.0-dev)
Não existe interpolação. `"oi ${nome}"`, `"oi {nome}"`, `"oi #{nome}"` e `"oi $nome"` saem literais. Hoje se concatena com `+`, e número exige `str:`:

```
print "total: " + (str:n) + " itens"
```

Os parênteses são obrigatórios: `str:n + " itens"` é lido como `str:(n + " itens")` e dá `não dá para usar '+' entre Int e String`. É o tropeço mais comum de quem chega (curso, Hub). O `${VAR}` que existe é só do `Db.open` (variável de ambiente na URL), não é interpolação.

## Fatos do código que limitam o desenho
- O lexer (`lexer.go:185-222`) lê `"..."` inteiro como um token STRING já com os escapes resolvidos (`\n \t \" \\`; qualquer outro é erro `invalid_escape`). Nada dentro do texto é interpretado.
- **Colisão:** qualquer texto atual que contenha `{x}` ou `${x}` de propósito (JSON escrito à mão, modelos de e-mail, SQL com `{}`, HTML/CSS inline) mudaria de sentido se `"..."` passasse a interpolar. Esse é o risco que decide o desenho.
- A crase (backtick) **não é usada** pelo lexer: está livre.
- `f` é palavra reservada (definição de função), então o prefixo estilo Python `f"..."` é ambíguo com `f "texto"` e fica descartado.

## Opções

### A. Texto com crase: `` `oi {nome}, são {n} itens` ``  (recomendada)
- `"..."` continua **exatamente como hoje** (zero quebra, zero migração). A crase é um texto novo que interpola.
- Dentro: `{expr}` avalia a expressão e converte para texto; `\{` e `\}` escrevem as chaves literais; mesmos escapes do `"..."` mais `` \` ``.
- Pode atravessar linhas (resolve também o texto longo, que hoje não existe); decisão a confirmar.
- Prós: não colide com nada; leitura óbvia; implementação isolada no lexer (novo token) e no parser (desugar). Contras: duas formas de escrever texto; a pessoa precisa saber da crase (docs e erro de dica resolvem: ao ver `"oi {nome}"` literal numa chamada, nada a fazer, é texto válido).

### B. Interpolar em `"..."` com `${expr}` (descartada por ora)
- Prós: uma forma só, parecida com JS/Kotlin/Shell.
- Contras: **quebra** todo texto que hoje tenha `${`; precisa de varredura do Hub/curso/portfólio e de `\$` para escapar; e `${VAR}` do `Db.open` passaria a ter dois sentidos. Só valeria antes da 1.0 e com `djo check`, que fica para a v0.13.

### C. Só açúcar para número, sem interpolação
Corrigir só a ergonomia do `+` (ex.: `+` entre texto e número converte sozinho). Prós: pequeno. Contras: converte sem avisar, esconde erro de tipo (`"1" + 2`), e não resolve montar frases com várias partes. Descartada.

## Semântica proposta (opção A)
1. `` `...{expr}...` `` vira, no parser, uma concatenação: partes literais e `Text` de cada expressão. Sem custo novo no interpretador além de um nó `Interp{Parts}`.
2. Conversão de cada `{expr}`: Int/Float/Bool/String como `print`; `nil` vira `nil`; Arr/Map/struct como `print` mostra hoje (mesma função de formatação). **Segredos:** nenhum tratamento especial novo; o `Db` handle imprime sem credencial (já é assim).
3. Dentro de `{ }` vale qualquer expressão, **inclusive chamadas com `:`** sem parênteses extras, porque o `}` delimita: `` `total: {str:n}` `` nem precisa de `str:`, a conversão é automática: `` `total: {n}` ``. Sem a armadilha do `:` ávido.
4. Texto dentro da expressão: `` `oi {m["nome"]}` `` deve funcionar (o lexer entra em modo expressão até o `}` casado, contando chaves e respeitando textos aninhados).
5. Erros: `{` sem fechar, expressão vazia `{}` e erro dentro da expressão mostram a **linha do texto** e a coluna dentro da crase. Código novo `interp_unclosed`/`interp_empty`.
6. Escape: `\{` e `\}` para chaves literais; `{{`/`}}` **não** (evita ambiguidade com mapa literal `{ ... }` dentro da expressão).
7. Valores sensíveis: igual ao `+` hoje (nada novo). Em `Db.query`, interpolar valor no SQL continua sendo injeção de SQL: a doc deve dizer **use `?` e parâmetros**, e o log/`-dev` pode avisar quando o 1º argumento do `Db.query` for texto de crase com `{}` (opcional, v0.13).

## Fora da proposta
Formato (`{n:2f}`, `{x:>8}`): depois, se pedirem. Interpolação em `"..."` (opção B): reavaliar na 1.0. Texto bruto/multilinha sem interpolação: a crase com `\{` já cobre.

## Plano e tamanho
Pequeno/médio. Lexer (token novo + recursão de expressão), parser (nó `Interp`), interpretador (concat com a formatação do `print`), `format`/`djo fmt` (se existir formatador, ele precisa preservar a crase), REPL (`multiline()` não é afetado se a crase fecha na linha; se aceitar várias linhas, precisa contar crase aberta), extensão VS Code e linguist (realce da crase: **Lissandra/extensão são de outros donos; só avisar**), docs `01`/`06`, ~25 testes (literal, número, nil, mapa/arr, aninhado, escape, erros com linha, `-race` nada novo, perfis de build iguais pois não mexe em tags).

## Decisões para o Davi
1. Opção A (crase) ou B (`"..."` com `${}`)? Recomendo A.
2. A crase pode ter várias linhas?
3. Entra na v0.12 (junto do Db por handle) ou numa v0.13?
4. Quem avisa a Lissandra (docs do site/exemplos) e a extensão do VS Code.
