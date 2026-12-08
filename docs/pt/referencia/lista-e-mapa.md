---
titulo: Funções de lista e de mapa
modulo: Lista e Mapa
desde: "v0.3.0"
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; 30 exemplos ok nas duas"
---

# Funções de lista e de mapa

Uma **lista** (`Arr`) guarda valores em **ordem**, lidos pela posição (a primeira é `0`). Um **mapa** (`Map`) guarda valores com **nome**, lidos pela chave. Estas funções vêm na linguagem.

| Função | Para | Faz |
|--------|------|-----|
| [`len:x`](#len) | lista, mapa, texto | tamanho |
| [`push:lista:valor`](#push) | lista | acrescenta no fim |
| [`range:a:b`](#range) | — | lista de `a` até `b - 1` |
| [`keys:m`](#keys-e-values) `values:m` | mapa | chaves / valores, em lista |
| [`has:m:chave`](#has) | mapa | o mapa tem a chave? |
| [`del:m:chave`](#del) | mapa | apaga a chave |
| `contains`, `index`, `slice`, `join` | lista | veja [Texto](texto.md) e [slice](slice.md) |

## Exemplo primeiro: um mapa

```
map pessoa = {"nome": "Ana", "idade": 30}
pessoa["cidade"] = "Rio"
print pessoa["nome"]
print pessoa["nada"] ?? "sem"
print pessoa
print len:pessoa
```

Saída:

```
Ana
sem
{"nome": "Ana", "idade": 30, "cidade": "Rio"}
3
```

- `pessoa["cidade"] = "Rio"` **adiciona** a chave (ou troca o valor, se ela já existe).
- Ler uma chave que **não existe** dá `nil`, sem erro. Use `??` para dar um valor padrão.
- A ordem em que as chaves entraram é mantida.
- Chaves são `String` ou `Int`. Outro tipo (como `1.5`) é erro: `a chave de um map precisa ser String ou Int, mas é Float`.

## len

`len:x` devolve quantos itens tem uma lista, quantas chaves tem um mapa ou quantas **letras** tem um texto. `len:[]` é `0`. Para outro tipo (`len:5`): erro `'len' espera Arr, Map ou String, mas recebeu Int`.

## push

`push:lista:valor` **acrescenta** o valor no fim da lista e **muda a própria lista**. O valor de retorno é `nil`: não escreva `x = push:x:4`.

```
var q = [1, 2]
var r = q
push:r:3
print q
print push:q:4
print q
```

```
[1, 2, 3]
nil
[1, 2, 3, 4]
```

Repare que `push:r:3` mudou também `q`: **`var r = q` não copia** a lista, as duas variáveis apontam para a **mesma** lista (com mapas é igual). Primeiro argumento que não é lista: erro `'push' espera uma lista (Arr), mas recebeu String`.

## range

`range:a:b` cria a lista de `a` até `b - 1` (o `b` **não** entra). Se `b` não é maior que `a`, a lista é vazia.

```
print len:(range:0:0)
print range:3:1
```

```
0
[]
```

**Cuidado:** para usar `range` dentro de outra chamada, ponha-o entre parênteses (`len:(range:0:0)`). Sem eles (`len:range:0:0`) dá erro: `'len' espera 1 argumento(s), recebeu 3; 'range' parece uma chamada usada como argumento: ponha-a entre parênteses (f:a:(range:x)) ou guarde o resultado numa variável antes`. Há um limite de 1 milhão de itens por `range` (segundo o [básico](../../01-basico.md#laços); não testado aqui).

## keys e values

```
map pessoa = {"nome": "Ana", "idade": 30, "cidade": "Rio"}
print keys:pessoa
print values:pessoa
```

```
["nome", "idade", "cidade"]
["Ana", 30, "Rio"]
```

Recebem um mapa. Uma lista dá erro: `'keys' espera um map, mas recebeu Arr`.

## has

`has:m:chave` diz se o mapa **tem** a chave. É diferente de ler a chave: uma chave com valor `nil` também existe.

```
print has:pessoa:"nome"
print has:pessoa:"x"
var vazio = {"a": nil}
print has:vazio:"a"
```

```
true
false
true
```

## del

`del:m:chave` apaga a chave e devolve `true` se ela existia (`false` se não).

```
print del:pessoa:"idade"
print del:pessoa:"idade"
print pessoa
```

```
true
false
{"nome": "Ana", "cidade": "Rio"}
```

## Percorrer e mapas dentro de mapas

```
map pessoa = {"nome": "Ana", "cidade": "Rio"}
for{
    each[chave, valor in pessoa]
    print chave + " = " + (str:valor)
}
var t = {"a": [1, 2], "b": {"c": 3}}
print t["b"]["c"]
var n = {1: "um", "k": "v"}
print n[1]
```

```
nome = Ana
cidade = Rio
3
um
```

Se um passo do caminho for `nil`, o próximo `[ ]` dá erro, e o programa para:

```
var m = {"a": 1}
print m["b"]["c"]
```

```
erro (linha 2): só dá para usar [ ] em Arr, Map ou String, mas m["b"] é nil (a chave existe? o Db.one achou a linha?)
```

## Veja também

- [Listas (tutorial)](../aprender/05-listas.md)
- [Texto](texto.md) e [slice](slice.md)
- [Mapas e Json](../../03-mapas-json.md)

## Os exemplos desta página

Em `docs/_exemplos/`: `mapa-basico.djo`, `mapa-funcoes.djo`, `mapa-percorrer.djo`, `mapa-erro-chave.djo`, `mapa-erro-aninhado.djo`, `lista-funcoes.djo`, `lista-erro-tipo.djo`, `lista-erro-range.djo`.
