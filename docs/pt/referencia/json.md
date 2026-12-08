---
titulo: Json
modulo: Json
desde: "v0.3.0"
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; 46 exemplos ok nas duas (6 de Json)"
---

# Json

**JSON** é um formato de texto para trocar dados entre programas (é o que uma API devolve, por exemplo). `Json` é um conjunto de funções que já vem na linguagem: não precisa instalar nada.

| Chamada | Faz |
|---------|-----|
| [`Json.encode:x`](#encode) | converte valores da djo em **texto** JSON (numa linha só) |
| [`Json.pretty:x`](#pretty) | o mesmo, com indentação para humanos lerem |
| [`Json.decode:s`](#decode) | converte texto JSON em valores; `nil` se for inválido |
| [`Json.valid:s`](#valid) | `true` se o texto é JSON válido |

## Exemplo primeiro

```
map pessoa = {"nome": "Ana", "tags": ["a", "b"]}
var texto = Json.encode:pessoa
print texto
var d = Json.decode:texto
print d["tags"][0]
```

Saída:

```
{"nome":"Ana","tags":["a","b"]}
a
```

Você transformou um mapa em texto (`encode`), e o texto de volta em um mapa (`decode`), de onde leu `d["tags"][0]`.

## encode

Mais exemplos (acentos, `true`, `nil`, número com vírgula, chave `Int`, lista):

```
print Json.encode:{"nome": "José", "cidade": "São Paulo", "ok": true, "x": nil, "n": 1.5}
print Json.encode:{1: "um"}
print Json.encode:[1, "a", nil]
print Json.encode:"<a&b>"
print Json.decode:(Json.encode:"<a&b>")
```

Saída:

```
{"nome":"José","cidade":"São Paulo","ok":true,"x":null,"n":1.5}
{"1":"um"}
[1,"a",null]
"\u003ca\u0026b\u003e"
<a&b>
```

- **Acentos ficam como estão** (`José`, `São Paulo`).
- `nil` vira `null`. Uma chave `Int` vira texto (`"1"`).
- **Atenção:** os caracteres `<`, `>` e `&` saem escritos como `\u003c`, `\u003e` e `\u0026`. É válido em JSON e, ao ler de volta, vira o texto original. Se você só **mostrar** o texto de `encode` para uma pessoa, ela verá essas sequências.

## pretty

```
print Json.pretty:{"a": 1, "b": [1, 2], "c": {"d": "é"}}
```

Saída:

```
{
  "a": 1,
  "b": [
    1,
    2
  ],
  "c": {
    "d": "é"
  }
}
```

## decode

`Json.decode` lê um texto JSON e devolve valores da djo. Objetos viram **mapas**, listas viram **listas**, números inteiros viram `Int` e os com vírgula viram `Float`. Funciona com objetos **aninhados** (um dentro do outro) e com acentos:

```
var fundo = Json.decode:"{\"u\": {\"nome\": \"Zoé\", \"fones\": [1, 2.5, \"x\"], \"ativo\": false, \"nada\": null}}"
```

print fundo["u"]["nome"]
print fundo["u"]["fones"]
print fundo["u"]["nada"]
print fundo
```

Saída:

```
Zoé
[1, 2.5, "x"]
nil
{"u": {"nome": "Zoé", "fones": [1, 2.5, "x"], "ativo": false, "nada": nil}}
```

(Dentro de um texto da djo, as aspas do JSON precisam de uma barra antes: `\"`. É por isso que o exemplo parece cheio de barras.) O `null` do JSON vira `nil`.

## JSON inválido

`Json.decode` **não dá erro** com texto inválido: devolve `nil`, para que uma entrada ruim não derrube a página. Por isso, `nil` pode ser um texto inválido **ou** um `null` legítimo. Para diferenciar, use `Json.valid`:

```
print Json.decode:"{quebrado"
print Json.decode:"[1, 2"
print Json.decode:""
print Json.decode:"null"
print Json.valid:"null"
print Json.valid:"{quebrado"
print Json.valid:"{\"a\": 1}"
print Json.decode:"123"
```

Saída:

```
nil
nil
nil
nil
true
false
true
123
```

Repare: `"null"` dá `nil` mas é **válido**; `""` (vazio) e `"{quebrado"` dão `nil` e **não** são válidos. E um número solto, como `"123"`, também é JSON válido.

## valid

`Json.valid:s` devolve `true` ou `false`, sem converter nada. Use antes de `decode` quando precisar saber se o texto estava correto.

## Erros possíveis

`decode` com algo que não é texto é erro (o programa para):

```
print Json.decode:5
```

```
erro (linha 1): Json.decode espera String, mas recebeu Int
```

Um argumento a mais ou a menos também é erro (por exemplo, `Json.encode:5:6`: `Json.encode espera 1 argumento(s), recebeu 2`). `Json.valid:5` não dá erro: devolve `false`.

## Conversões

| djo | JSON |
|-----|------|
| `Map` | objeto (chaves `Int` viram texto) |
| `Arr` | array |
| `Int`, `Float` | número |
| `String`, `Bool`, `nil` | igual (`nil` vira `null`) |
| struct, `Date`, `DateTime` | segundo o [Mapas e Json](../../03-mapas-json.md#json); não testado aqui |

Estruturas fundas demais ou com ciclo dão erro ao codificar (segundo a mesma página; não testado aqui).

## Veja também

- [Lista e Mapa](lista-e-mapa.md)
- [Mapas e Json](../../03-mapas-json.md)
- [Fazendo uma API](../../13-api.md), onde `Http.json:` responde JSON

## Os exemplos desta página

Em `docs/_exemplos/`: `json-encode.djo`, `json-pretty.djo`, `json-decode.djo`, `json-invalido.djo`, `json-erro-tipo.djo`.
