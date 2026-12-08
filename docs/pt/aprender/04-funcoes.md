---
titulo: Funções
trilha: Aprender
capitulo: 4
estado: lançada (v0.12.0)
testado_em: "djo v0.12.0 (= homologation 4f2ae2c), 2026-12-07; 10 exemplos ok nas duas. Não coberto: funções dentro de structs (métodos), return dentro de for"
---

# Capítulo 4: Funções

Uma **função** é um pedaço de código com um **nome**. Você escreve uma vez e usa quantas vezes quiser, passando valores diferentes. Você já usou várias que vêm prontas (`len`, `push`, `upper`). Agora vai criar as suas.

## Seu primeiro exemplo

```
f saudar
    print "oi"

f soma{
    params[n1[Int], n2]
    return n1 + n2
}

f dobro{
    params[n]
    return n * 2
}

f sem_return{
    params[x]
    var y = x
}

saudar:
print soma:3:2
print dobro:21
print sem_return:1
print (dobro:2) + (dobro:3)
var r = soma:1:2
print r
```

Saída:

```
oi
5
42
nil
10
3
```

Passo a passo:

1. `f saudar` **define** uma função chamada `saudar`. O código dela é o bloco recuado embaixo. Definir **não executa** nada.
2. `saudar:` **chama** a função: o `:` depois do nome é o que manda executar. Por isso aparece `oi`.
3. `params[n1[Int], n2]` lista os **parâmetros**: os valores que a função recebe. `n1[Int]` exige que `n1` seja um número inteiro; `n2` aceita qualquer coisa.
4. `return` **devolve** um valor para quem chamou. `soma:3:2` vale `5`, e você pode guardar esse valor (`var r = soma:1:2`) ou usá-lo numa conta.
5. Quem não usa `return` devolve `nil` (por isso `sem_return:1` imprimiu `nil`).

**Chamar:** `nome:argumento1:argumento2`. Os valores que você passa são os **argumentos**, na ordem dos parâmetros.

## Cuidado com `+` e chamadas

O **último argumento engole o que vem depois**. Veja:

```
print len:"olá" + len:[1, 2]
```

```
erro (linha 1): 'len' espera 1 argumento(s), recebeu 2
```

A djo leu `len:"olá" + len:[1, 2]` como `len` com **dois** argumentos. A solução é pôr **parênteses** em cada chamada:

```
print (len:"olá") + (len:[1, 2])
```

```
5
```

Foi por isso que o exemplo acima escreve `(dobro:2) + (dobro:3)`.

## A função tem o seu próprio espaço

Variáveis criadas **dentro** da função só existem lá dentro. E trocar um parâmetro simples **não** muda a variável de quem chamou:

```
f muda{
    params[x]
    x = 5
    return x
}
var v = 1
print muda:v
print v
```

```
5
1
```

(Listas e mapas são diferentes: são **compartilhados**, então mudar uma lista que veio como argumento muda a lista original. Veja [Listas](05-listas.md).)

## Uma função pode chamar a si mesma

Isso se chama **recursão**. Cuide para ter sempre um caso em que ela **para** (aqui, `n <= 1`):

```
f fatorial{
    params[n]
    if
        cond[n <= 1]
        return 1
    return n * (fatorial:(n - 1))
}
print fatorial:5
```

```
120
```

(`5 * 4 * 3 * 2 * 1`.) O `return` **sai da função na hora**: quando `n <= 1`, o segundo `return` nem chega a rodar.

## Erros comuns (com a mensagem real)

**1. Variável de dentro da função usada fora**

```
f a{
    params[n]
    var interna = 1
    return interna
}
print a:1
print interna
```

```
1
erro (linha 7): variável 'interna' não existe
```

**2. Tipo errado num parâmetro com tipo**

```
f soma{
    params[n1[Int], n2]
    return n1 + n2
}
print soma:"a":2
```

```
erro (linha 5): o parâmetro 'n1' de 'soma' deve ser Int, mas recebeu String
```

**3. Quantidade errada de argumentos**

```
f soma{
    params[a, b]
    return a + b
}
print soma:1
```

```
erro (linha 5): 'soma' espera 2 argumento(s) (a, b), recebeu 1
```

**4. Função que não existe** (ou nome escrito errado)

```
print naoexiste:1
```

```
erro (linha 1): função ou struct 'naoexiste' não existe
```

**5. Esquecer o `:` ao chamar.** Sem os dois pontos, o nome da função é só o nome, não uma chamada:

```
f a
    return 1
print a
```

```
erro (linha 3): 'a' é uma função; para chamar use 'a:'
```

## Resumo

| Quero… | Escrevo |
|--------|---------|
| definir uma função | `f nome{ params[a, b] ... }` |
| chamar | `nome:arg1:arg2` (sempre com `:`) |
| chamar sem argumentos | `nome:` |
| devolver um valor | `return valor` |
| exigir um tipo | `params[n[Int]]` |
| juntar chamadas numa conta | `(f:a) + (g:b)` |

## Exercícios

1. Escreva `maior` que recebe dois números e devolve o maior (use `if`).
2. Escreva `par` que devolve `true` se o número é par (dica: `%`).
3. Provoque os erros 3 e 5 e compare as mensagens.

## Próximo capítulo

[Listas](05-listas.md): guardar vários valores numa variável só.
