---
titulo: Funções de texto
modulo: Texto
desde: "v0.3.0"
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; 16 exemplos ok nas duas"
---

# Funções de texto

Um **texto** (tipo `String`) é uma sequência de letras entre aspas, como `"ação"`. As funções abaixo vêm na linguagem: não precisa instalar nada. Elas **não alteram** o texto original, devolvem um novo.

Tudo aqui conta **letras**, não bytes: `"ação"` tem 4 posições.

Sintaxe geral: `nome:argumento1:argumento2`. Ao juntar o resultado com `+`, ponha a chamada entre parênteses, como em `"[" + (trim:"  oi  ") + "]"`.

## Resumo

| Função | Faz |
|--------|-----|
| [`str:x`](#str) | qualquer valor em texto |
| [`upper:s`](#maiúsculas-e-minúsculas) `lower:s` | maiúsculas / minúsculas |
| [`trim:s`](#trim) | tira espaços e quebras de linha das pontas |
| [`split:s:sep`](#split-e-join) | quebra numa lista |
| [`join:lista:sep`](#split-e-join) | junta a lista num texto |
| [`replace:s:de:para`](#replace) | troca todas as ocorrências |
| [`contains:s:pedaço`](#procurar) | tem o pedaço? |
| [`starts:s:p`](#procurar) `ends:s:p` | começa / termina com |
| [`index:s:pedaço`](#procurar) | posição, ou `-1` |
| [`slice:s:de:até`](slice.md) | pedaço do texto |
| [`repeat:s:n`](#formatar) | repete `n` vezes |
| [`padleft:s:largura:"0"`](#formatar) `padright` | completa até a largura |
| [`slug:s`](#formatar) | texto para usar em URL |
| [`escape:s`](#formatar) | escapa HTML |
| `len:s` | quantas letras |

## Exemplo primeiro: str, maiúsculas, trim

```
print str:42
print str:[1, 2]
print upper:"ação"
print lower:"AÇÃO"
print "[" + (trim:"  oi  ") + "]"
```

Saída:

```
42
[1, 2]
AÇÃO
ação
[oi]
```

### str

`str:x` transforma qualquer valor em texto. É o que você usa para juntar um número a um texto com `+`: `"idade: " + (str:30)`.

### Maiúsculas e minúsculas

`upper:s` e `lower:s` funcionam com acentos (`"ação"` vira `"AÇÃO"`). Passar um número dá erro (veja abaixo).

### trim

`trim:s` tira espaços e quebras de linha do **começo e do fim**, nunca do meio. Os colchetes no exemplo mostram onde o texto acaba.

## split e join

`split` quebra um texto numa **lista**; `join` faz o caminho de volta.

```
print split:"a,b,c":","
print join:["a", "b", "c"]:"-"
print join:[1, 2]:"+"
print replace:"banana":"an":"AN"
```

Saída:

```
["a", "b", "c"]
a-b-c
1+2
bANANa
```

- `join` aceita itens que não são texto (`[1, 2]` vira `1+2`).
- `split:"abc":""` (separador vazio) é **erro**: `split: o separador não pode ser vazio`.

## replace

`replace:s:de:para` troca **todas** as ocorrências de `de` por `para` (no exemplo acima, as duas `an` de `banana`). Procurar um texto **vazio** é erro: `replace: o texto a procurar não pode ser vazio`.

## Procurar

```
print contains:"banana":"nan"
print contains:[1, 2, 3]:2
print starts:"banana":"ba"
print ends:"banana":"na"
print index:"banana":"nan"
print index:"banana":"x"
print index:[10, 20]:20
print index:"ação":"o"
```

Saída:

```
true
true
true
true
2
-1
1
3
```

- `contains` e `index` também funcionam em **listas**.
- `index` devolve a posição (a primeira é `0`) ou `-1` se não achar. Em `"ação"` o `o` está na posição `3`, porque conta letras.
- `contains:"abc":""` (procurar o texto vazio) dá `true`.

## Formatar

```
print repeat:"ab":3
print padleft:"7":2:"0"
print padright:"7":3:"."
print padleft:"abc":2:"0"
print slug:"Olá, Mundo!"
print escape:"<b>oi & tchau</b>"
print len:"ação"
```

Saída:

```
ababab
07
7..
abc
ola-mundo
&lt;b&gt;oi &amp; tchau&lt;/b&gt;
4
```

- `padleft:s:largura:letra` completa **à esquerda** até a largura; se o texto já é maior, ele volta **igual** (`"abc"`). `padright` completa à direita. O preenchimento tem de ser **uma letra só** (senão: `padleft: o preenchimento é uma letra só`).
- `repeat` com quantidade negativa dá erro (`repeat: quantidade inválida ou resultado grande demais`).
- `slug` tira acentos e deixa só o que serve em endereço: `"Olá, Mundo!"` vira `"ola-mundo"`.
- `escape` troca `<`, `>`, `&` e aspas por códigos HTML, para mostrar o texto numa página sem que o navegador o leia como código. **Use sempre** que for pôr texto digitado por alguém numa página.

## Erros possíveis

Os erros param o programa na linha do problema.

```
print upper:5
```

```
erro (linha 1): 'upper' espera String no argumento 1, mas recebeu Int
```

| Mensagem | Quando |
|----------|--------|
| `'upper' espera String no argumento 1, mas recebeu Int` | argumento de tipo errado (vale para as outras funções, com o nome delas) |
| `split: o separador não pode ser vazio` | `split:s:""` |
| `replace: o texto a procurar não pode ser vazio` | `replace:s:"":x` |
| `padleft: o preenchimento é uma letra só` | preenchimento com mais de uma letra |
| `repeat: quantidade inválida ou resultado grande demais` | `repeat` negativo ou enorme |
| `join espera uma lista (Arr), mas recebeu String` | `join` sem lista |

## Veja também

- [slice](slice.md) (pedaço de texto ou lista)
- [Listas (tutorial)](../aprender/05-listas.md)
- [O básico](../../01-basico.md#texto-com-crase-e-interpolação): texto com crase e `{nome}`
- [Referência completa](../../06-referencia.md#texto)

## Os exemplos desta página

Em `docs/_exemplos/`: `texto-basico.djo`, `texto-quebrar.djo`, `texto-buscar.djo`, `texto-formatar.djo`, `texto-erro-split.djo`, `texto-erro-tipo.djo`.
