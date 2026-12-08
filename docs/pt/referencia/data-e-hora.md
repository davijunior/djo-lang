---
titulo: Date e DateTime
modulo: Date e DateTime
desde: "v0.6.0"
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; 63 exemplos ok nas duas (7 de data)"
---

# Date e DateTime

A djo tem dois tipos de verdade para tempo:

- **`Date`**: um **dia** do calendário, sem hora e sem fuso (`2025-01-31`).
- **`DateTime`**: um **instante** (dia e hora), sempre em **UTC** (`2025-01-31T14:05:00Z`). UTC é a hora de referência mundial, sem horário de verão: no Brasil, é 3 horas **à frente** de Brasília.

Os dois aceitam contas e comparação. Nos exemplos abaixo as datas são **fixas** (não `Date.today:`), para a saída ser sempre a mesma.

## Exemplo primeiro: Date

```
var d = Date.make:2025:1:31
print d
print d + 1
print d - 1
print (Date.parse:"2025-03-30") - d
print d.year
print d.month
print d.day
print d.weekday
print d.format:"DD/MM/YYYY"
print Date.parse:"31/01/2025":"DD/MM/YYYY"
print Date.parse:"lixo"
print d < Date.make:2025:2:1
print d == Date.make:2025:1:31
```

Saída:

```
2025-01-31
2025-02-01
2025-01-30
58
2025
1
31
5
31/01/2025
2025-01-31
nil
true
true
```

- `Date.make:ano:mês:dia` cria a data.
- `d + 1` soma **dias**; `d - 1` tira um dia. `Date - Date` dá a **diferença em dias** (`58`).
- **Propriedades** (sem `:`): `d.year`, `d.month`, `d.day` e `d.weekday`. O `weekday` conta de `0` (domingo) a `6`: `5` é sexta-feira.
- `d.format:"DD/MM/YYYY"` escreve a data. Símbolos: `YYYY` ano, `MM` mês, `DD` dia.
- `Date.parse:"texto"` lê um texto ISO (`AAAA-MM-DD`); com um segundo argumento, lê num **formato** seu. Se o texto não bater, devolve `nil`, **sem erro**.
- `==`, `!=`, `<`, `>`, `<=` e `>=` valem entre duas datas.

**Atenção aos parênteses:** `print Date.parse:"2025-03-30" - d` **dá erro**, porque a conta `- d` é engolida pelo último argumento do `parse`. Escreva `(Date.parse:"2025-03-30") - d`:

```
var d = Date.make:2025:1:31
print Date.parse:"2025-03-30" - d
```

```
erro (linha 2): não dá para usar '-' entre String e Date
```

## DateTime

```
var t = DateTime.make:2025:1:31:14:5:0
print t
print t.hour
print t.minute
print t.unix
print t.date
print t + 3600
print (t + 60) - t
print t.format:"DD/MM/YYYY HH:mm"
print DateTime.make:2025:1:31
print DateTime.from_unix:0
```

Saída:

```
2025-01-31T14:05:00Z
14
5
1738332300
2025-01-31
2025-01-31T15:05:00Z
60
31/01/2025 14:05
2025-01-31T00:00:00Z
1970-01-01T00:00:00Z
```

- `DateTime.make:ano:mês:dia:hora:minuto:segundo`; só com ano, mês e dia, é a **meia-noite**.
- `t + 3600` soma **segundos** (uma hora). `DateTime - DateTime` dá a diferença em segundos (`60`).
- Propriedades: `year`, `month`, `day`, `weekday`, `hour`, `minute`, `second`, `unix` (segundos desde 1970) e `date` (o dia, como `Date`).
- `DateTime.from_unix:n` cria o instante a partir de segundos desde 1970.
- `format` usa também `HH` (hora), `mm` (minuto) e `ss` (segundo).

## Ler textos com DateTime.parse

```
print DateTime.parse:"2025-01-31T14:05:00-03:00"
print DateTime.parse:"2025-01-31 14:05:00"
print DateTime.parse:"31/01/2025 14:05":"DD/MM/YYYY HH:mm"
print DateTime.parse:"x"
var d = Date.make:2025:1:31
print DateTime.of:d
print DateTime.end_of:d
print Date.of:(DateTime.make:2025:1:31:14:5:0)
```

Saída:

```
2025-01-31T17:05:00Z
2025-01-31T14:05:00Z
2025-01-31T14:05:00Z
nil
2025-01-31T00:00:00Z
2025-01-31T23:59:59Z
2025-01-31
```

- Com um **deslocamento** (`-03:00`), o instante é **convertido para UTC**: `14:05` em `-03:00` é `17:05Z`.
- O formato de banco de dados, `"2025-01-31 14:05:00"`, é lido como UTC.
- Texto que não bate: `nil`.
- `DateTime.of:d` é a **meia-noite** do dia; `DateTime.end_of:d` é `23:59:59`. Juntas servem para "de X até Y, inclusive". `Date.of:` faz o caminho inverso (o dia de um `DateTime`).

## Erros possíveis

Os erros param o programa.

| Mensagem | Quando |
|----------|--------|
| `Date.make: 2025-02-31 não é uma data que existe` | dia que não existe no calendário (também ano fora de 1 a 9999) |
| `Date e DateTime não se misturam: use data.date (ou DateTime.of:data) para comparar na mesma unidade` | comparar ou somar `Date` com `DateTime` |
| `Date.format: Date não tem hora (use só YYYY, MM e DD; para hora use DateTime)` | `HH`, `mm` ou `ss` num `Date` |

```
var d = Date.make:2025:1:31
var t = DateTime.make:2025:1:31
print d < t
```

```
erro (linha 3): Date e DateTime não se misturam: use data.date (ou DateTime.of:data) para comparar na mesma unidade
```

## Observações

- **Fuso:** só UTC. `Date.today:` e `DateTime.now:` dão o dia e a hora **em UTC**, que no Brasil, à noite, já é o dia seguinte. (Não testado aqui, porque o resultado muda a cada dia.)
- Anos de 1 a 9999.
- Em JSON, `Date` e `DateTime` viram texto ISO (veja [Json](json.md)).

## Veja também

- [Json](json.md)
- [Referência: Time e Date](../../06-referencia.md#time) (o `Time`, com segundos em `Int`, continua existindo)

## Os exemplos desta página

Em `docs/_exemplos/`: `data-basico.djo`, `datahora-basico.djo`, `datahora-ler.djo`, `data-erro-inexistente.djo`, `data-erro-mistura.djo`, `data-erro-hora.djo`, `data-erro-parenteses.djo`.
