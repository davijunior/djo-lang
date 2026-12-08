---
titulo: Decisões e repetição
trilha: Aprender
capitulo: 3
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; 11 exemplos ok nas duas. Não coberto: for sobre mapa, each[i, x in ...], return dentro do for"
---

# Capítulo 3: Decisões e repetição

Até aqui o programa fazia tudo, sempre, de cima para baixo. Agora ele vai **decidir** (fazer algo só se uma condição for verdadeira) e **repetir** (fazer algo várias vezes).

Uma **condição** é uma pergunta que dá `true` ou `false`, como `idade >= 18`. Na djo ela vem entre colchetes depois da palavra `cond`.

## if, elif e else

```
var idade = 15
if
    cond[idade >= 18]
    print "adulto"
elif
    cond[idade >= 12]
    print "jovem"
else
    print "criança"
```

Saída:

```
jovem
```

A djo testa **de cima para baixo** e executa só o **primeiro** bloco cuja condição for verdadeira. Aqui `15 >= 18` é falso, `15 >= 12` é verdadeiro: imprime `jovem` e ignora o resto. O `else` roda se nenhuma condição for verdadeira. Os blocos são marcados pelo **recuo** (os espaços no começo da linha).

## match: escolher entre valores

Quando você compara **um** valor com vários, o `match` fica mais limpo que muitos `elif`:

```
var nota = 9
match
    val[nota]
    case[10] print "perfeito"
    case[8, 9] print "ótimo"
    else print "continue estudando"
var cor = "azul"
match
    val[cor]
    case["verde"] print "é verde"
    else print "outra: " + cor
var n = 2
match
    val[n]
    case[1] print "um"
print "fim"
```

Saída:

```
ótimo
outra: azul
fim
```

- `val[...]` é o valor a comparar. Cada `case[...]` lista um ou mais valores (`case[8, 9]` vale para 8 **ou** 9).
- O `else` é opcional. No último `match`, nada bateu e não havia `else`: **nada foi impresso** e o programa seguiu para o `fim`, sem erro.

## Repetir: while, until e for

```
while{
    cond[i < 3]
    params[var i = 0]
    print i
    i++
}
until{
    eng[j = 0 ; j == 3 ; j++]
    print j
}
for{ each[fruta in ["maçã", "uva"]] print fruta }
for{ each[letra in "ação"] print letra }
```

Saída:

```
0
1
2
0
1
2
maçã
uva
a
ç
ã
o
```

- **`while`** repete **enquanto** a condição for verdadeira. O `params[var i = 0]` cria a variável `i` **uma vez, antes do laço** (sem isso ela seria recriada a cada volta). O `i++` soma 1, e sem ele o laço **nunca terminaria**.
- **`until`** repete **até** a condição ficar verdadeira. O `eng[início ; condição ; passo]` traz tudo numa linha: começa em `j = 0`, para quando `j == 3`, e a cada volta faz `j++`.
- **`for`** percorre uma lista, um texto (letra por letra) ou um mapa. `each[fruta in lista]` dá um item de cada vez. No texto `"ação"` são **4 letras**, e o `ç` e o `ã` contam como uma cada.

## Erros comuns (com a mensagem real)

Os erros param o programa na linha indicada. Ler a mensagem costuma bastar.

**1. Esquecer o `cond[...]`**

```
var a = 1
if
    a == 1
    print "x"
```

```
erro (linha 2): 'if' precisa começar com cond[...]
```

**2. Escrever `=` onde queria `==`.** Um `=` guarda um valor; dois `==` comparam.

```
var a = 1
if
    cond[a = 1]
    print "x"
```

```
erro (linha 3): esperava ']' para fechar cond, encontrei '='
```

**3. Condição que não é verdadeiro/falso.** Em `cond[a]` o `a` vale `1`, um `Int`. Escreva `cond[a == 1]`.

```
var a = 1
if
    cond[a]
    print "x"
```

```
erro (linha 2): a condição do if precisa ser Bool, mas é Int
```

**4. Escrever `else if`.** Na djo é `elif`, numa palavra só.

```
var n = 5
if
    cond[n > 3]
    print "a"
else if
    cond[n > 1]
    print "b"
```

```
erro (linha 5): 'if' precisa começar com cond[...]
```

**5. `match` sem `val[...]`**

```
match
    case[1] print "a"
```

```
erro (linha 1): o match precisa começar com val[...]
```

**6. Laço sem criar a variável.** Se você usa `i` no `while` sem o `params[var i = 0]`, ela não existe:

```
while{
    cond[i < 3]
    print i
    i++
}
```

```
erro (linha 2): variável 'i' não existe
```

**7. `for` sobre um número.** O `for` percorre listas, mapas e textos. Para repetir N vezes, use `range`:

```
for{
    each[x in 5]
    print x
}
```

```
erro (linha 1): o for percorre Arr, Map ou String, mas isso é Int
```

(O certo é `each[x in range:0:5]`, veja a [referência de lista e mapa](../referencia/lista-e-mapa.md#range).)

**8. Usar `f` como nome de variável.** `f` é uma palavra reservada (serve para declarar funções):

```
for{ each[f in ["a"]] print f }
```

```
erro (linha 1): esperava nome da variável do for, mas 'f' é palavra reservada da djo (declara função); escolha outro nome para a variável (ex.: fn1)
```

## Resumo

| Quero… | Escrevo |
|--------|---------|
| fazer só se for verdade | `if` + `cond[...]`, com `elif` e `else` |
| escolher entre valores | `match` + `val[...]` + `case[...]` |
| repetir enquanto for verdade | `while{ cond[...] params[...] }` |
| repetir até ficar verdade | `until{ eng[início ; condição ; passo] }` |
| percorrer lista, texto ou mapa | `for{ each[x in ...] }` |

## Exercícios

1. Escreva um `if` com `elif` que mostre "par" ou "ímpar" para um número (dica: `%`).
2. Use um `match` para mostrar o nome de um dia da semana a partir de um número de 1 a 7.
3. Use um `for` com `range:1:11` para imprimir de 1 a 10.
4. Provoque de propósito os erros 2 e 4 acima e compare as mensagens.

## Próximo capítulo

Funções: dar nome a um pedaço de código para usar várias vezes.
