---
titulo: slice
modulo: Texto e Lista
desde: "v0.3.0 (primeira release em que o slice existe, em texto e em lista; conferido no git)"
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; 7 exemplos ok"
---

# slice

Devolve um **pedaço** de um texto ou de uma lista, sem alterar o original.

## Exemplo primeiro

```
var frase = "ação de graças"
print slice:frase:0:4
print slice:frase:5
```

Saída:

```
ação
de graças
```

`slice:frase:0:4` pega da posição `0` até a posição `4`, **sem incluir a 4**. Isto é, as posições 0, 1, 2 e 3: `a`, `ç`, `ã`, `o`. A primeira posição de um texto é `0`.

## Sintaxe

```
slice:valor:de
slice:valor:de:até
```

## Parâmetros

| Nome    | Tipo              | Obrigatório | Descrição |
|---------|-------------------|-------------|-----------|
| `valor` | `String` ou `Arr` | sim         | o texto ou a lista de onde tirar o pedaço |
| `de`    | `Int`             | sim         | posição onde o pedaço **começa** (inclusive) |
| `até`   | `Int`             | não         | posição onde o pedaço **termina** (esta posição **não** entra). Sem ele, vai até o fim |

Em texto, as posições contam **letras**, não bytes: `"ação"` tem 4 posições.

## Valor de retorno

Um texto novo (se `valor` era texto) ou uma lista nova (se era lista). O original **não muda**.

## Erros possíveis

| Mensagem | Quando |
|----------|--------|
| `'slice' espera String ou Arr, mas recebeu Int` | o primeiro argumento não é texto nem lista (aqui, um número) |
| `'slice' espera Int no argumento 2, mas recebeu String` | `de` ou `até` não é número inteiro |
| `'slice' espera (texto ou lista, de) ou (texto ou lista, de, até)` | faltou ou sobrou argumento |

Exemplo (o programa para na linha do erro; a linha `depois` nunca roda):

```
print "antes"
print slice:5:1
print "depois"
```

Saída:

```
antes
erro (linha 2): 'slice' espera String ou Arr, mas recebeu Int
```

## Mais exemplos

Em uma lista:

```
var nums = [10, 20, 30, 40]
print slice:nums:1:3
print slice:nums:2
print nums
```

Saída (repare que `nums` continua inteira):

```
[20, 30]
[30, 40]
[10, 20, 30, 40]
```

Casos de borda. **`slice` não dá erro quando a posição passa do tamanho**: ele simplesmente devolve o que existir (aqui os colchetes mostram que o resultado é um texto vazio):

```
print "[" + (slice:"abc":2:2) + "]"
print "[" + (slice:"abc":2:1) + "]"
print "[" + (slice:"abc":5) + "]"
print slice:"abc":1:99
```

Saída:

```
[]
[]
[]
bc
```

## Observações

- Diferente do índice (`texto[5]`, que é **erro** se estiver fora), o `slice` é tolerante: `até` maior que o tamanho vale como o tamanho, e `até` menor ou igual a `de` dá vazio. **Posição negativa:** não use. O que ela faz hoje não é prometido pela linguagem e pode mudar.
- Para tirar só uma letra ou um item, o índice (`x[1]`) é mais direto.
- Ao juntar o resultado com `+`, ponha a chamada entre parênteses, como nos exemplos (é o mesmo cuidado do `str:`, visto no tutorial de listas).

## Veja também

- [Listas (tutorial)](../aprender/05-listas.md)
- [Funções que já vêm na linguagem](../../06-referencia.md#funções-que-já-vêm-na-linguagem)
- `len`, `index`, `contains`, `split`, `join`

## Os exemplos desta página

Os arquivos ficam em `docs/_exemplos/` (`slice-texto.djo`, `slice-lista.djo`, `slice-limites.djo`, `slice-erro.djo`) e são rodados por `testar-exemplos.sh`.
