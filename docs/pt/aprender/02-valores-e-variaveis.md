---
titulo: Valores e variáveis
trilha: Aprender
capitulo: 2
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; 6 exemplos ok nas duas. Não coberto: Date, DateTime, interpolação com crase, tipos de parâmetro"
---

# Capítulo 2: Valores e variáveis

No capítulo 1 você criou `var nome = "Ana"`. Aqui você vê **que tipos de valor existem**, como fazer contas e o que acontece quando os tipos não combinam.

## Seu primeiro exemplo

```
var nome = "Ana"
var idade = 30
var preco = 9.5
var ativo = true
var nada = nil
print nome
print idade
print preco
print ativo
print nada
```

Saída:

```
Ana
30
9.5
true
nil
```

Cada linha cria uma **variável** (um nome que guarda um valor) com `var`. Os valores têm **tipos**:

| Tipo | O que guarda | Exemplo |
|------|--------------|---------|
| `String` | texto, entre aspas | `"Ana"` |
| `Int` | número inteiro | `30` |
| `Float` | número com vírgula (escreve-se com ponto) | `9.5` |
| `Bool` | verdadeiro ou falso | `true`, `false` |
| `nil` | "nada", ausência de valor | `nil` |

(Existem ainda listas e mapas, que têm capítulos próprios: veja [Listas](05-listas.md).)

Comentários começam com `//` e a djo os ignora. Cada instrução termina no fim da linha.

## Fazendo contas

```
print 7 / 2
print 7 % 2
print 7.0 / 2
print 1 + 0.5
print 10 == 10.0
var idade = 30
idade = idade + 1
idade++
print idade
print idade > 30 and true
print not true
print pick[idade >= 18 ; "maior" ; "menor"]
```

Saída:

```
3
1
3.5
1.5
true
32
true
false
maior
```

O que cada linha mostra:

- `7 / 2` dá `3`: a divisão entre dois **inteiros** é **inteira** (sem a parte depois da vírgula). Para ter `3.5`, use um número com ponto (`7.0 / 2`).
- `%` é o **resto** da divisão: `7 % 2` dá `1`.
- Um `Int` vira `Float` quando preciso (`1 + 0.5` dá `1.5`).
- `==` pergunta "é igual?" e dá `true` ou `false`. Também existem `!=`, `<`, `>`, `<=` e `>=`.
- `idade = idade + 1` troca o valor da variável. `idade++` soma 1 (e `idade--` subtrai 1).
- `and`, `or` e `not` combinam condições. Elas precisam ser `Bool`.
- `pick[condição ; a ; b]` escolhe `a` se a condição for verdadeira e `b` se não.

Dividir por zero é erro, e o programa para:

```
print 5 / 0
```

```
erro (linha 1): divisão por zero
```

## Texto e número

A djo **não** converte tudo sozinha. O `+` tem esta regra: se um lado é número e o outro é um texto que **parece** número, ele soma. Se os **dois** são texto, ele junta.

```
print 2 + "2"
print "2" + "2"
print int:"42"
print float:"2.5"
print int:"abc"
var nada = nil
print nada ?? "sem valor"
```

Saída:

```
4
22
42
2.5
nil
sem valor
```

- `2 + "2"` dá `4` (somou), mas `"2" + "2"` dá `22` (juntou dois textos).
- `int:"42"` e `float:"2.5"` convertem texto em número. Se o texto não é número, o resultado é `nil`, **sem erro**.
- `a ?? b` usa `b` quando `a` é `nil`: um valor padrão.

Texto que **não** parece número com um número é erro, e a mensagem diz como resolver:

```
print "a" + 1
```

```
erro (linha 1): não dá para usar '+' entre String e Int (para juntar texto e número converta com str:número)
```

Para juntar um número a um texto, converta com `str:`: `"idade: " + (str:30)` (os parênteses são necessários).

## Variáveis com tipo travado

Uma variável criada com `var` aceita qualquer valor depois. Com `arr` (lista) e `map` (mapa), o **tipo fica travado**: só recebe valores do mesmo tipo.

```
var livre = 1
livre = "agora é texto"
print livre
arr lista = [1]
lista = 5
```

Saída:

```
agora é texto
erro (linha 5): 'lista' é Arr e não pode receber Int
```

A linha 3 funcionou, a linha 5 deu erro e o programa parou ali.

## Resumo

| Quero… | Escrevo |
|--------|---------|
| criar uma variável | `var nome = valor` |
| trocar o valor | `nome = outro` |
| somar 1 | `nome++` |
| resto da divisão | `a % b` |
| texto para número | `int:"42"`, `float:"2.5"` |
| número para texto | `str:42` |
| valor padrão para `nil` | `a ?? b` |
| escolher entre dois valores | `pick[cond ; a ; b]` |

## Exercícios

1. Crie as variáveis `largura = 4` e `altura = 3` e imprima a área (largura vezes altura).
2. Imprima `10 / 4` e depois `10.0 / 4`. Por que o resultado muda?
3. Provoque o erro de tipo travado com `arr lista = [1]` seguido de `lista = "a"`.

## Próximo capítulo

Decisões e repetição: `if`, `match` e laços.
