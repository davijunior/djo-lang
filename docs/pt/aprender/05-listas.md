---
titulo: Listas
trilha: Aprender
capitulo: 5
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; 7 exemplos ok"
---

# Capítulo 5: Listas

Até aqui cada variável guardava **um** valor. E se você quiser guardar as notas de uma turma inteira? Uma **lista** guarda vários valores, em ordem, numa variável só.

## Seu primeiro exemplo

Salve como `frutas.djo` e rode com `djo frutas.djo`:

```
var frutas = ["maçã", "uva"]
print len:frutas
push:frutas:"pera"
print frutas
print frutas[2]
frutas[0] = "manga"
print frutas
```

Você verá:

```
2
["maçã", "uva", "pera"]
pera
["manga", "uva", "pera"]
```

Passo a passo:

1. `["maçã", "uva"]` cria uma lista com dois itens, entre colchetes e separados por vírgula.
2. `len:frutas` dá o **tamanho** (quantos itens): `2`.
3. `push:frutas:"pera"` **acrescenta** `"pera"` no fim.
4. `frutas[2]` lê o item de **posição** 2. A conta começa em **zero**: posição 0 é `"maçã"`, 1 é `"uva"`, 2 é `"pera"`.
5. `frutas[0] = "manga"` troca o item da posição 0.

## Pegando um pedaço

Para um pedaço da lista (ou de um texto), use `slice` (veja a [página de referência](../referencia/slice.md)):

```
var nums = [10, 20, 30, 40]
print slice:nums:1:3
```

Saída: `[20, 30]` (da posição 1 até a 3, **sem** a 3).

## Percorrendo uma lista com `for`

Para fazer algo com cada item, use o `for`. O `each[i, n in notas]` dá a posição (`i`) e o item (`n`) a cada volta:

```
var notas = [7, 9, 5]
var soma = 0
for{
    each[i, n in notas]
    print (str:i) + ": " + (str:n)
    soma = soma + n
}
print "soma: " + (str:soma)
for{ each[i in range:0:3] print i }
```

Saída:

```
0: 7
1: 9
2: 5
soma: 21
0
1
2
```

Detalhes:

- `str:i` transforma o número em texto, para poder juntar com `+`. Os **parênteses** são necessários: sem eles a djo entende `str:i + ": "` como se `str` recebesse dois argumentos (erro: `'str' espera 1 argumento(s), recebeu 2`).
- `range:0:3` cria a lista `0, 1, 2` (o fim **não** entra).
- Se você só quer os itens, escreva `each[n in notas]`.

## Cuidado: posição que não existe

Pedir uma posição fora da lista é **erro**, e o programa para:

```
var x = [1, 2, 3]
print x[5]
```

```
erro (linha 2): índice 5 fora da lista (tamanho 3)
```

A lista tem 3 itens, então as posições válidas são 0, 1 e 2.

## Cuidado: listas são compartilhadas

`var y = x` **não copia** a lista: `y` e `x` apontam para a **mesma** lista. Mudar uma muda a outra. (Esse comportamento está descrito em [O básico](../../01-basico.md#listas); neste capítulo não há exemplo rodado dele.)

## Resumo

| Quero… | Escrevo |
|--------|---------|
| criar | `[1, 2, 3]` |
| tamanho | `len:lista` |
| acrescentar no fim | `push:lista:valor` |
| ler / trocar um item | `lista[2]` / `lista[2] = valor` |
| um pedaço | `slice:lista:de:até` |
| percorrer | `for{ each[i, x in lista] ... }` |

## Exercícios

1. Crie uma lista com 4 números e imprima o **último** (dica: o tamanho menos 1 é a última posição).
2. Some todos os itens com um `for`.
3. Imprima só os dois primeiros itens com `slice`.

## Próximo capítulo

Mapas e JSON: guardar dados com **nome** em vez de posição.
