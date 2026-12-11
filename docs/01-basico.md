# O básico

Comentários começam com `//`. Uma instrução termina no fim da linha.
Blocos podem usar **indentação** ou **chaves `{ }`**: os dois valem em todo lugar.

## Variáveis e tipos

```
var nome = "Ana"
var idade = 30
var preco = 9.5
var ativo = true
var nada = nil
arr itens = [1, 2, 3]        // lista: o valor precisa ser uma lista
map dados = {"a": 1}         // mapa: o valor precisa ser um mapa
```

| Tipo     | Exemplo            |
|----------|--------------------|
| `Int`    | `42`               |
| `Float`  | `3.14`             |
| `String` | `"texto"`          |
| `Bool`   | `true`, `false`    |
| `Arr`    | `[1, "a"]`         |
| `Map`    | `{"k": 1}`         |
| `Date`   | `Date.make:2025:1:31` (um dia) |
| `DateTime` | `DateTime.now:` (um instante, em UTC) |
| `Any`    | qualquer um        |

`Date` e `DateTime` são tipos de verdade, com contas e comparação; veja [a referência](06-referencia.md#date-e-datetime).

Escapes em strings: `\n`, `\t`, `\"`, `\\`.

### Tipo travado

Uma variável comum aceita qualquer valor. Já `arr` e `map`, e os parâmetros e campos
com tipo, **travam** o tipo: depois disso só recebem valores do mesmo tipo.

```
arr lista = [1]
lista = 5            // erro: 'lista' é Arr e não pode receber Int
```

### Constantes (`const`)

Um valor fixo, que não muda: `const NOME = valor`.

```
const LIMITE = 100
const DIA = 24 * 60 * 60
const PAPEIS = ["admin", "editor", "leitor"]
const TOTAL = LIMITE * 2            // pode usar outras constantes
print `até {LIMITE} itens`
```

- **O valor é fixo:** literais, contas, textos, listas e mapas de literais e outras constantes. **Chamada de função não vale** (`const T = Time.now:` dá `const_not_constant`): para um valor calculado use `var` ou uma função.
- **Não se reatribui nem se altera por dentro:** `LIMITE = 1`, `LIMITE++`, `PAPEIS[0] = "x"`, `push:PAPEIS:"x"`, `del:` e `drop:` dão `const_assign`. Ler uma lista ou um mapa constante entrega uma **cópia**: o que uma função fizer com ela não muda a constante.
- **Onde vale:** numa página ou num script, no bloco onde foi escrita (como um `var`); dentro de uma função, nela; no **`core/` do projeto**, em **todo o projeto**, sem `require` (a ordem dos arquivos não importa; `const A = B` e `const B = A` dão `const_cycle`); no `core/` ou no `main.djo` de um **booster**, **só no booster** (o projeto não a enxerga, e a do projeto não vale lá dentro).
- **Nomes:** a mesma constante duas vezes, ou com o nome de uma função, é `const_duplicate`. Uma variável, parâmetro, variável de laço (`each[x in ...]`, `eng[i = 0 ; ...]`) ou parâmetro de `success`/`error` com o nome de uma constante do `core/` é `const_shadow`. Maiúsculas são a convenção, não obrigação.
- `const` é palavra reservada: quem tinha uma variável chamada `const` precisa renomeá-la. No REPL (`djo` sem arquivo) dá para **redeclarar** uma constante.

## Operadores

- Aritmética: `+ - * / %`. A divisão entre `Int` é inteira (`7 / 2` dá `3`).
- `Int` vira `Float` quando preciso (`1 + 0.5`).
- Comparação: `== != < > <= >=`.
- Lógicos: `and`, `or`, `not`. As condições precisam ser `Bool`.
- `a ?? b`: usa `b` se `a` for `nil`.
- `i++` e `i--`.
- `pick[cond ; a ; b]`: escolhe `a` se `cond` for verdadeira, senão `b`.

### Texto e números

Não há conversão automática, **com uma exceção**: o `+` entre texto e número lê o
texto como número.

```
print 2 + 2          // 4
print 2 + "2"        // 4
print "2" + "2"      // 22  (dois textos: concatena)
print "a" + 1        // erro: "a" não é número
```

Para juntar um número a um texto, use `str:`: `"id " + (str:n)`, ou, mais simples, o
[texto com crase](#texto-com-crase-e-interpolação). Para o caminho inverso,
`int:"42"` e `float:"2.5"` convertem (e dão `nil` se o texto não for número). A lista completa
de funções de texto está na [Referência](06-referencia.md).

## Texto com crase e interpolação

Um texto entre crases (`` ` ``) aceita expressões entre chaves: o valor de cada uma entra no texto, e
números, listas e mapas viram texto sozinhos (do mesmo jeito que o `print` mostra).

```
var nome = "Davi"
var n = 3
var m = {"nome": "Ana"}
print `oi {nome}, são {n} itens`          // oi Davi, são 3 itens
print `dobro: {n * 2}, nome: {m["nome"]}`  // qualquer expressão serve
print `soma: {soma:2:3}`                  // chamadas com ':' também; o '}' fecha
```

- O texto entre aspas (`"..."`) **não muda**: `"{n}"` continua sendo o texto `{n}`. Só a crase interpola.
- Chaves literais: `` `\{assim\}` ``. Os escapes são os do texto comum mais `` \` ``, `\{` e `\}`.
- A crase pode atravessar linhas, e pode haver crase dentro de uma expressão: `` `a {`[{x}]`} b` ``.
- Nada de `str:` nem de parênteses: `` `{n} itens` `` basta.
- **Banco de dados:** nunca monte SQL interpolando valores (`` `... WHERE id = {id}` ``). Use `?` e a lista de
  parâmetros em `Db.query`.
- Erros: `interp_unclosed` (`{` sem `}`) e `interp_empty` (`{}` vazio), com a linha do texto.

## Funções

```
f saudar                 // sem parâmetros
    print "oi"

f soma{
    params[n1[Int], n2]  // o tipo é opcional (sem tipo = Any)
    return n1 + n2
}

saudar:                  // chamada sem argumentos
print soma:3:2           // 5
```

- Chamada: `nome:arg1:arg2`.
- Um parâmetro com tipo é validado e fica travado dentro da função.
- Quem não usa `return` devolve `nil`.
- **Cuidado com `+` nos argumentos.** O último argumento engole o que vem depois,
  então `len:"olá" + len:[1,2]` lê tudo como um argumento só. Use parênteses:
  `(len:"olá") + (len:[1,2])`.

## Condicionais

```
if
    cond[idade >= 18]
    print "adulto"
elif
    cond[idade >= 12]
    print "jovem"
else
    print "criança"
```

Com chaves: `if{ cond[...] ... } elif{ cond[...] ... } else{ ... }`.

### match

```
match
    val[nota]
    case[10] print "perfeito"
    case[8, 9] print "ótimo"
    else print "continue estudando"
```

## Laços

`while` repete enquanto a condição for verdadeira. O `params` declara variáveis que
nascem uma vez, antes do laço:

```
while{
    cond[i < 3]
    params[var i = 0]
    print i
    i++
}
```

`until` repete **até** a condição ficar verdadeira. O `eng` traz início, condição e passo:

```
until{
    eng[i = 0 ; i == 4 ; i++]
    print i
}
```

`for` percorre listas, mapas e textos:

```
for{
    each[fruta in ["maçã", "uva"]]
    print fruta
}

for{
    each[chave, valor in pessoa]       // mapa: chave e valor
    print chave + "=" + (str:valor)
}

for{ each[i in range:0:5] print i }    // 0 a 4 (o fim não entra)
```

- Em lista, `each[x in lista]` dá cada item; `each[i, x in lista]` dá também a posição.
- Em mapa, `each[k in mapa]` dá as chaves; `each[k, v in mapa]` dá chave e valor.
- Em texto, percorre as letras.
- `range:a:b` cria a lista de `a` até `b - 1` (máximo de 1 milhão de itens).
- O `for` percorre uma cópia: mudar a lista dentro do laço não muda a volta.
- Um `return` dentro do `for` sai da função.

## Listas

```
arr x = [10, 20, 30]
print x[0]            // 10
x[1] = 99
push:x:40
print len:x           // 4
```

Um índice fora da lista é erro. Listas são compartilhadas: `var y = x` aponta para a
mesma lista.

**Texto também tem índice, por letras** (não por bytes), e só para ler: `"ação"[1]` é `"ç"`, `len:"ação"` é 4, e `for{ each[c in "ação"] }` percorre as letras. Índice negativo ou além do fim é erro, e `t[0] = "x"` também (o texto não muda no lugar). Para um pedaço, use `slice:texto:de:até`.

## Entrada

```
var nome = input "Qual seu nome? "
```

## Arquivos

`include:"outro.djo"` executa outro arquivo (o caminho é sempre dentro da pasta do site).

## Erros e promises

Um erro de execução (uma divisão por zero, um índice fora da lista, uma chamada que falha) derruba a página com um 500, ou faz o job tentar de novo. O `promise` deixa você **tentar uma coisa e decidir o que fazer se ela falhar**, sem derrubar nada:

```
promise{
    var r = Http.get:"https://api.exemplo.com/clientes"
    if
        cond[not r["ok"]]
        reject:"api_fora":"a API não respondeu":{"status": r["status"]}
    return Json.decode:r["body"]
}success{
    [dados]
    print len:dados["itens"]
}error{
    [err]
    print "falhou: " + err["msg"]
}finally{
    print "Finally!"
}
```

**Os blocos.** A ordem é sempre `promise`, `success`, `error`, `finally`. O `promise` é obrigatório, e precisa de pelo menos um dos outros três.

- `promise{ ... }` é a tentativa.
- `success{ [dados] ... }` roda se o `promise` deu certo. A primeira linha do bloco, `[dados]`, dá nome ao valor que o `promise` devolveu.
- `error{ [err] ... }` roda se o `promise` deu erro. `[err]` é o erro (veja abaixo).
- `finally{ ... }` roda no fim, deu certo ou errado. Serve para limpar. Não tem parâmetro e não aceita `return`.

O `[nome]` é opcional: `success{ ... }` e `error{ ... }` valem sem ele. Na forma indentada, sem chaves, as cláusulas ficam na coluna do `promise`:

```
promise
    return 1 / 0
error
    [err]
    print err["msg"]
```

**O `return` sai do bloco.** Dentro de um `promise`, de um `success` ou de um `error`, o `return` termina **aquele bloco** com um valor. Ele não sai da função que contém o promise. O `return` do `promise` é o valor que o `success` recebe.

**O valor do promise.** Um promise pode ser usado como valor:

```
var p = promise{
    return Json.decode:texto
}success{
    [dados]
    return dados["itens"]
}error{
    [err]
    return []
}
print len:p
```

O valor é o `return` do `success` (se deu certo), ou o `return` do `error` (se deu erro). Sem `success`, vale o `return` do próprio `promise`. Sem nenhum `return`, é `nil`. O `finally` nunca muda o valor. Também vale `return promise{ ... }success{ ... }`.

**O erro que o `error` recebe** é um mapa:

| Campo | O que é |
|---|---|
| `msg` | a mensagem |
| `line` | a linha onde o erro nasceu |
| `code` | `"erro"` nos erros da própria djo (tipo errado, índice fora, divisão por zero, banco...), **menos** os que têm código próprio (tabela abaixo); nos erros que você lança, o código que você deu |
| `data` | `nil` nos erros da djo; nos seus, os dados que você mandou |
| `file` | o arquivo **onde o erro nasceu**: `"core/clientes.djo"` se foi numa função do `core/`, `"boosters/nome"` num booster, `nil` se foi direto na página ou no script. (Até a v0.10 só o booster aparecia aqui; quem testava `file == nil` para o core precisa rever.) `line` é a linha **nesse** arquivo |
| `stack` | a pilha de chamadas, da função onde nasceu até a mais externa: `[{"fn", "file", "line"}, ...]` (no máximo 8; vazia se o erro nasceu fora de qualquer função). É para depurar: **não a mostre ao visitante** (ela traz caminhos do projeto, como `core/clientes.djo`; quem imprime o `err` inteiro numa página pública expõe esses caminhos) |

Em produção a resposta 500 nunca mostra a pilha nem caminhos. Ela aparece no log do servidor, em `djo serve -dev` e na saída de `djo arquivo.djo`:

```
erro (linha 3): divisão por zero
  em core/a.djo:3 (função interno)
  chamada em core/a.djo:7 (função meio)
  chamada na linha 1 do arquivo que rodou
```

**Códigos estáveis.** O texto de uma mensagem pode melhorar entre versões; o `code` é o contrato (confira o `code`, não o texto). A partir da v0.13:

- um código existente **nunca muda de nome nem some**; só se acrescentam códigos novos (um teste do projeto confere isso a cada versão);
- um erro da linguagem que ainda não tem código próprio chega com `code` igual a `"erro"` (por isso `reject:` não aceita esse código: ele é da linguagem). Os códigos que você escolhe no `reject:` são seus;
- o `code` aparece em `err["code"]` (`promise`), em `Spec.try`, no `Job.status` e na saída `--json` do [`djo check`](06-referencia.md#conferir-o-projeto-djo-check).

**Linguagem**

| `code` | Quando |
|---|---|
| `reserved_name` | palavra reservada (como `f`) usada de nome de variável |
| `nested_call` | `:` a mais; chamada usada como argumento sem parênteses |
| `namespace_as_value` | namespace (como `Json`) usado como valor, em geral por falta de parênteses |
| `invalid_escape` | escape que não existe, como `"\r"` |
| `interp_unclosed` | `{` sem `}` num texto com crase |
| `interp_empty` | `{}` vazio num texto com crase |
| `operator_types` | operador com tipos que não combinam (`"x" * 5`, `lista + lista`) |
| `wrong_arity` | número de argumentos errado |
| `unknown_name` | variável, função ou struct inexistente (com "quer dizer ...?" quando há nome parecido) |
| `unknown_member` | função inexistente num namespace (`Json.decod`) |
| `nil_index` | `x["a"]` com `x` nil (a mensagem diz qual expressão era nil) |
| `booster_function` | função que o booster não expõe (a mensagem lista as que ele expõe) |
| `type_duplicate` | duas structs, interfaces, enums ou variantes com o mesmo nome |
| `function_duplicate` | duas funções soltas (`f`) com o mesmo nome no `core/`, no mesmo arquivo ou em arquivos diferentes |

**`const`**

| `code` | Quando |
|---|---|
| `const_assign` | reatribuir ou alterar por dentro uma `const` |
| `const_not_constant` | `const` com chamada de função ou outro valor que não é fixo |
| `const_duplicate` | `const` repetida, com o nome de uma função, ou `var` com o nome de uma `const` do mesmo bloco |
| `const_shadow` | variável, parâmetro, variável de laço ou parâmetro de `success`/`error` com o nome de uma `const` do `core/` |
| `const_cycle` | `const` que depende de si mesma |

**`async`**

| `code` | Quando |
|---|---|
| `async_not_function` | `async:` sem o nome de uma função, ou com outra coisa no lugar do nome |
| `async_unknown_function` | `async:nome` com um nome que não é função do projeto (nativa, de booster ou inexistente) |

**Banco**

| `code` | Quando |
|---|---|
| `sql_nil_literal` | `nil` escrito no texto do SQL (em SQL é `null`) |
| `db_first_arg` | o primeiro argumento de `Db.query` e afins é `nil` ou de um tipo que não é banco |
| `db_global_removed` | o banco global foi removido (v0.13): `Db.open` solto, ou `Db.query:"SELECT..."` e afins com o SQL (ou nada) no lugar do banco; use `var db = Db.open:...` e passe o banco |
| `db_stale` | valor de banco usado em outra execução da que o abriu |
| `db_closed` | valor de banco usado depois de `Db.close` |
| `db_same_file` | abrir um segundo banco do mesmo arquivo SQLite enquanto o primeiro tem uma transação aberta |
| `db_job_arg` | banco passado como argumento de `Job.run` (abra o banco dentro do job) |

**`lock`**

| `code` | Quando |
|---|---|
| `lock_args` | `key[...]` ou `wait[...]` do `lock` inválido |
| `lock_busy` | não deu a vez no `wait` (numa página sem captura vira 503 com `Retry-After`) |
| `lock_reentrant` | pegar de novo, na mesma execução, a trava que ela já segura |
| `lock_in_transaction` | pegar a trava com `Db.begin` aberto |
| `lock_revoked` | a trava foi retomada porque a execução passou do tempo |

**`Limit`**

| `code` | Quando |
|---|---|
| `limit_args` | argumentos de `Limit.*` inválidos (chave, quantas, janela, cabeçalhos) |

**`Crypto`**

| `code` | Quando |
|---|---|
| `crypto_key_missing` | falta `DJO_CRYPTO_KEY` |
| `crypto_key_invalid` | `DJO_CRYPTO_KEY` (ou a chave antiga) está malformada |
| `crypto_input_invalid` | argumento que não é texto, formato desconhecido ou texto grande demais |
| `crypto_seal_failed` | `Crypto.seal` não conseguiu cifrar |
| `crypto_open_failed` | `Crypto.open`: chave, contexto ou texto não batem (a mensagem não diz qual) |
| `crypto_key_unknown` | `Crypto.open`: o texto foi cifrado com uma chave que não está mais configurada |

**`djo check`**

| `code` | Quando |
|---|---|
| `syntax` | erro de sintaxe achado pelo `djo check` |
| `db_open_global` | `Db.open` solto (banco global) achado pelo `djo check` |
| `db_global_call` | `Db.query`, `Db.exec`, `Db.one`, `Db.page`, `Db.begin`, `Db.commit` ou `Db.rollback` sem banco, achado pelo `djo check` |

**Lançar um erro: `reject:`.**

```
reject:"mensagem"
reject:"codigo":"mensagem"
reject:"codigo":"mensagem":dados
reject:err                      // relança o erro que o error{ [err] } recebeu
```

O código `"erro"` é reservado aos erros da linguagem: `reject:"erro":"x"` dá erro. `reject:` vale em qualquer lugar, dentro de funções também. Fora de um `promise`, ele é um erro de página comum.

**O erro não some em silêncio.**

- Sem `error`, o erro **continua subindo** (depois de rodar o `finally`): numa página vira 500, num job a tentativa falha e ele repete. Para ignorar um erro de propósito, escreva `error{ }` vazio.
- O `error` **não pega os erros do `success`**. Um erro dentro do `success`, do `error` ou do `finally` sobe (o `finally` ainda roda). Se o `finally` falhar, o erro dele vence o que estava pendente.

**O que o promise não captura.** Alguns erros existem para proteger o servidor e passam direto: o limite de passos e o de tempo, o limite de chamadas `Http` por página ou job, a recursão sem fim. Nesses casos o `error` **e o `finally` não rodam** (um laço com `promise` não pode furar o limite). Por isso, se o `finally` solta uma marca guardada fora da djo (um "rodando = 1" no banco), dê a ela um prazo de validade.
Também passam, e o `finally` ainda roda antes: `Job.give_up`, `redirect` e `Spec.fail`/`Spec.skip`.

**Ponto de salvamento.** Se o `promise` falha, o que ele **abriu** é desfeito: uma transação aberta com `Db.begin` dentro dele leva `rollback`, e os jobs que ele enfileirou com `Job.run` são descartados. O que foi feito antes do `promise` continua valendo, e o que já saiu para o mundo (um e-mail, um `Http.post`) não volta.

### A saída, os erros e `uniq`

**A saída (`print`) de um promise entra na página no lugar onde ele foi escrito**, na ordem do código:

```
print "A"
promise{
    print "dentro"
}success{
    print "success"
}
print "B"
```

A saída é `A`, `dentro`, `success`, `B`. Vale para o promise como instrução, para `var p = promise{...}` e para `return promise{...}`.

**Se der erro, a saída do que falhou não aparece.** É a mesma ideia do ponto de salvamento do banco:

- Se o **corpo** falha, o que ele imprimiu antes da falha é descartado. O `error{}` e o `finally{}` imprimem normalmente (é o tratamento).
- Se um erro **vai subir** do promise (sem `error`, ou porque o `success`, o `error` ou o `finally` falharam), a saída do corpo, do `success` e do `error` é descartada. **Só a do `finally` fica**, porque ele roda sempre.
- Um promise dentro do corpo de outro que falha perde a saída junto com o corpo.
- Num limite fatal (passos, tempo, `Http`, recursão), nada do promise aparece: a página já termina em erro.
- A regra é a mesma dentro de função, de job (o log do job) e de `action`, e com `uniq`.

**Ordem.** A ordem da **saída** é sempre a do código. A ordem de **execução** é outra história: `promise` sem `uniq` **não dá garantia de ordem** em relação ao resto do código, porque a djo pode vir a rodá-lo ao mesmo tempo que ele. **Por padrão é sequencial** (`-async-max 1`): cada promise roda inteiro, na hora, um depois do outro. Com [`-async-max N`](#rodando-ao-mesmo-tempo--async-max) eles rodam de verdade ao mesmo tempo. O que muda é só o resultado, que chega na **espera**: o primeiro uso da variável (`print p`, `p["x"]`, passá-la a uma função) ou o fim da função (da página, da `action`, do job) que o criou. Um erro que ninguém tratou também sobe só na espera, e um promise nunca fica solto: ele termina antes de a função sair.

`uniq promise{ ... }` **espera o promise se resolver antes de continuar**: roda e entrega o resultado (e o erro) ali mesmo. Use `uniq` quando a ordem de execução importa.

```
var a = promise{
    print "buscando A"
    return 1
}error{
    return 0
}
print "meio"
print a          // a saída é: buscando A, meio, 1

uniq promise{
    print "agora"
}success{
    print "e já terminou"
}
```

### Isolamento: o bloco trabalha com cópias

Para que a ordem não mude o resultado, o `promise` (e o `success`, o `error` e o `finally` dele) **lê uma cópia** das variáveis de fora e **não escreve nelas**. O resultado sai só pelo `return`.

```
var total = 10
uniq promise{
    print total + 1        // lê a cópia: 11
    total = 5              // erro: o promise não altera variáveis de fora ('total')
}success{
}
```

- Listas, mapas e structs são copiados por inteiro: mexer na cópia (`push:lista:x`) não muda a original. `lista[0] = x` e `obj.campo = x` numa variável de fora dão erro; mexer na lista só pelo `push:` altera a cópia sem avisar. Devolva o que mudou com `return`.
- Uma função chamada de dentro do promise também só lê as variáveis globais.
- Variáveis criadas dentro do bloco (`var x = ...`) são só dele: o `success` e o `error` não as enxergam, só recebem o `[nome]`.
- Dentro de um promise **não** se altera a resposta nem a sessão da página: `Session.set`, `Session.del`, `Session.clear`, `Session.destroy`, `Session.renew`, `redirect`, `status`, `setheader`, `setcookie`, `Http.json` e `Page.headers` dão erro. Faça isso fora do promise. Ler a requisição e a sessão vale.
- Com um `Db.begin` aberto **fora** do promise, o promise não pode usar o `Db` (erro claro): use o banco antes do `begin` ou depois do `commit`.

### As palavras

`promise`, `uniq`, `success`, `error` e `finally` **não são reservadas**: só valem na posição certa, como `val` e `case` do `match`. `var error = 1`, `r["error"]` (o campo que o `Http.get` devolve) e `{"success": true}` continuam funcionando.

### `async`: começar uma função sem esperar

`async:funcao:argumentos` é o atalho de `promise{ return funcao:argumentos }`: começa a função **agora** e devolve o resultado só quando você o usa.

```
var a = async:buscar_clientes:empresa
var b = async:buscar_pedidos:empresa
print len:a              // aqui espera o resultado de a (e o erro, se houve, sobe aqui)
async:enviar_aviso:empresa   // sem var: roda e é esperado no fim da função
```

- **É um `promise`, com as mesmas regras:** a função recebe **cópias** das variáveis, não escreve nas de fora e o que ela devolve é o `return`. Por padrão tudo roda **em sequência**; com `-async-max` (abaixo) o `async` e o `promise` rodam de verdade ao mesmo tempo.
- **Nada fica solto:** um `async` não sobrevive à função que o criou. Se o erro não foi tratado, ele **sobe** no primeiro uso do valor ou no fim da função. Para tratar, use um `promise{ ... }error{ ... }`.
- **Só funções do projeto** (do `core/` ou do arquivo; dentro de um booster, as dele). Função nativa (`len`) ou de booster, chamada de fora, dá `async_unknown_function`; sem o nome de uma função, `async_not_function`.
- `async` não é palavra reservada: `var async = 1` e uma função sua chamada `async` continuam valendo. **No `djo-front` o `async:` tem outra semântica** (dispara e esquece, o erro vai para o console do navegador).

#### Rodando ao mesmo tempo: `-async-max`

`djo serve -async-max N` (de 1 a 32; também `DJO_ASYNC_MAX=N`, que vale para scripts e jobs) deixa até N `async`/`promise` rodarem em paralelo **por página ou job**. O padrão é **1**: tudo em sequência, como sempre foi. Passou do limite, o excedente roda em sequência, sem erro.

- **O resultado é o mesmo da sequência:** a saída de cada um entra na página no lugar onde ele foi escrito, e o erro sobe na espera. Só muda o tempo: três esperas de rede de 300 ms levam ~300 ms, não ~900 ms.
- **A cópia das variáveis de fora é tirada na hora em que o `async` começa** (a sequência copia na primeira leitura). Uma variável grande é copiada inteira para cada `async`.
- **Banco:** cada `async` usa o banco que recebeu como argumento, com a **sua própria transação** (`Db.begin` dentro dele). Banco com `Db.begin` aberto fora continua proibido dentro. Um handle devolvido pelo `async` não serve fora dele.
- **Orçamento** (passos, chamadas externas, `Time.sleep`, escrita): cada `async` parte do que a página já gastou e o gasto dele é somado quando o resultado é entregue. Com N em paralelo o teto efetivo pode chegar a N vezes o limite; o tempo máximo da página vale para todos.
- **`SQLite` tem uma conexão só:** `async` que escrevem no mesmo arquivo se enfileiram, sem ganho. O ganho está na espera de rede (`Http`) e em Postgres/MySQL.
- Se a página termina por erro, os `async` ainda rodando são **cancelados e esperados** antes de ela fechar. O `djo spec` e o REPL sempre rodam em sequência.

