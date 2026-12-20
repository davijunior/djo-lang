# promise / success / error / finally na djo: desenho (v3, a sintaxe do usuário)

Status: **proposta, nada implementado**. Autor: Aurelion. Para aprovação do Vahrok e do usuário.
Substitui a v2 (e o `try-catch.md`, de histórico). A branch `try-catch` está parada, sem commit.
Mantidas da v2 e do `try-catch.md`: o que não se captura, o ponto de salvamento, o mapa do erro `{msg, line, code, data, file}`, `reject:`, `code` `"erro"` fixo, só log nas `action`, o `finally` que não roda nas falhas fatais, erro do `success`/`error` que sobe, Postgres.

## 1. Resumo e recomendações

1. **A sintaxe é a do usuário**: `promise{ ... }success{ [data] ... }error{ [err] ... }finally{ ... }`. O parâmetro é a **primeira linha** do bloco. Na forma indentada vale a mesma regra.
2. **`return` sai do bloco, com o valor**, e não da função (seção 3). Isso substitui o `resolve` da v2: o valor do `promise` vai para o `success` pelo `return`.
3. **`var p = promise{...}...` é uma expressão.** O valor de `p` é o `return` do `success` (ou do `error`, se falhou).
4. **Leitura de `uniq`**: concordo com a do Vahrok. **`promise` sem `uniq` pode rodar junto com o resto (concorrente); `uniq` o roda ali, na hora, em sequência.** Há uma segunda leitura plausível (`uniq` = "um de cada vez", uma exclusão mútua entre execuções do mesmo bloco); as duas dão o mesmo resultado nesta fase e eu pediria ao usuário que confirme (pergunta 1).
5. **Minha recomendação (seção 9): em duas fases.** A **fase 1** entrega a sintaxe inteira, `uniq` e a expressão, com as **regras de isolamento do paralelo já valendo**, e todos os promises rodam **em sequência**. A **fase 2** liga a concorrência real, atrás de um limite (`-promise-max`, padrão 1 nas placas). Código escrito na fase 1 não muda de resultado na fase 2.
6. **O parecer técnico:** concorrência real por padrão numa linguagem de interpretador único é um risco real, mas **controlável se o bloco for isolado** (cópia dos valores, nada de escrever fora, `return` como única saída). Sem isolamento eu **não** faria. Com ele, faço.

## 2. Sintaxe

```
//padrão
promise{
    var r = Http.get:"https://api.omie.com.br/clientes"
    return Json.decode:r["body"]
}success{
    [data]
    print len:data["itens"]
}error{
    [err]
    print err["msg"]
}finally{
    print "Finally!"
}
```

```
//chamando em uma variável
var p = promise{
    return Json.decode:(Http.get:url)["body"]
}success{
    [data]
    return data["itens"]
}error{
    [err]
    return []
}
print len:p
```

```
// para rodar em sequência, ali na hora
uniq promise{
    ...
}success{
    [data]
    print data
}error{
    [err]
    print err["msg"]
}finally{
    print "Finally!"
}
```

(No texto do usuário, `print error` no bloco `error{ [err] ... }` é provavelmente `print err`. Escrevi `err` e `err["msg"]`; o `error` ali seria uma variável não declarada e a djo daria o erro normal de variável.)

**Forma indentada** (a mesma regra: o parâmetro é a primeira linha do bloco, as cláusulas ficam na coluna do `promise`):

```
promise
    var r = Http.get:url
    return r["body"]
success
    [data]
    print data
error
    [err]
    print err["msg"]
finally
    print "Finally!"
```

**Regras de forma**

| Regra | Detalhe |
|---|---|
| Ordem fixa | `promise`, `success`, `error`, `finally`; `success`, `error` e `finally` são opcionais, mas **pelo menos um** tem de existir |
| Parâmetro | `[nome]` sozinho na primeira linha do `success{}` e do `error{}`; opcional; no `promise{}` e no `finally{}` não há parâmetro (erro de sintaxe se houver) |
| Sem `error` | o erro **sobe** (depois do `finally`); engolir exige escrever `error{}` (pode ser vazio) |
| `[nome]` x lista | `[x]` como **primeira** linha desses blocos é sempre o parâmetro; uma lista solta como instrução não faz nada, então não há o que perder |
| Quebra de linha | `}success{` na mesma linha ou `}` e `success{` em linhas seguidas, na coluna do `promise` |
| `uniq` | só vale logo antes de `promise` |

## 3. `return`, o valor e a expressão

**Regra única: `return v` dentro de `promise{}`, `success{}` ou `error{}` termina aquele bloco com o valor `v`.** Ele **não** sai da função que contém o promise. (Hoje, na v2, `return` saía da função; muda.) Isso é necessário e é bom: um bloco que pode rodar em outro fio de execução não tem como "devolver" do pai.

| Bloco | O `return` leva o valor para |
|---|---|
| `promise{}` | o `success` (como `[data]`); sem `success`, vira o valor do promise; sem `return`, é `nil` |
| `success{}` | o **valor do promise** (o que `var p =` guarda) |
| `error{}` | o **valor do promise** quando falhou (`nil` se não houver `return`) |
| `finally{}` | **nada**: `return` aqui é erro de sintaxe (um `return` no `finally` engoliria um erro pendente) |

Resumindo o valor: deu certo e há `success` → o `return` do `success`; deu certo e não há `success` → o `return` do `promise`; deu errado e há `error` → o `return` do `error`; deu errado e não há `error` → o erro **sobe** (no ponto do uso, seção 4). O `finally` nunca muda o valor.

**Expressão x instrução.**

- `var p = promise{...}...` é expressão; o valor é o acima. Vale em qualquer lugar onde cabe uma expressão (`var`, atribuição, argumento, `return promise{...}...`).
- Sem `var`, é uma **instrução**: o valor é descartado, mas o efeito (e o erro sem `error`) vale do mesmo jeito.
- Um `return` **fora** de qualquer promise continua sendo o `return` da função, como hoje. Para devolver o valor de um promise: `return promise{...}...` (a expressão) ou `var p = ...` seguido de `return p`.

## 4. Quando começa, quando se espera, o que sobra

No modelo da fase 2 (concorrente) o `promise` **começa no ponto em que aparece** e o código seguinte anda enquanto ele roda. A espera é **implícita e estruturada**:

| Momento | O que acontece |
|---|---|
| **Primeiro uso de `p`** | ler a variável (`print p`, `p["x"]`, passá-la, `return p`) **espera o promise terminar** e entrega o valor. Daí em diante `p` é o valor comum. Implementação: a leitura de um identificador já passa por um único lugar do interpretador; é lá que o valor "promessa" é trocado pelo resultado |
| **Fim da função que criou o promise** | todo promise ainda pendente da função (lido ou não) é esperado antes de a função sair; o erro de um que não tem `error` **sobe como erro da função** |
| **Fim da página, `action` ou job** | idem, antes de o `finally` externo (de um promise que contém essa execução) e antes de gravar a resposta, de liberar os jobs retidos e de fechar a transação |
| **Promise nunca lido** | roda, é esperado no fim da função, e o erro sem `error` sobe; **nada fica solto**: um promise não sobrevive à função que o criou (concorrência estruturada) |

Isto evita o erro clássico de "promessa esquecida que falha em silêncio": ou o `error{}` trata, ou o erro sobe no fim da função.

A ordem das **saídas** (`print` dentro do promise e dos seus blocos) é determinística: cada promise escreve num buffer próprio, e o buffer entra na saída da página **no momento da espera** (primeiro uso ou fim da função), na ordem do código. A saída da página já é um buffer com limite (`limitBuf`); as saídas dos promises contam no mesmo limite.

## 5. O que o bloco enxerga (isolamento)

**Regra:** o `promise{}` (e o `success{}`, o `error{}` e o `finally{}` dele) roda com **cópia dos valores** das variáveis que **usa** de fora. Ele **não escreve** em variável de fora. O resultado só sai por `return`.

- **Quais variáveis:** o parser calcula as variáveis livres do bloco (as que o bloco usa e não declara); só elas são copiadas, no instante em que o promise começa. Listas, mapas e structs são copiados **fundo** (a djo hoje compartilha referência; num bloco concorrente isso seria corrida de dados). Há um teto de tamanho da cópia (pergunta 6) e um erro claro se passar.
- **Atribuir a uma variável de fora** (`total = total + 1`, `lista[0] = x`, `push:lista:x` numa lista de fora) dentro do bloco: **erro de sintaxe** quando o parser consegue ver (`total = ...`), **erro de execução** nos outros casos. Mensagem: "o promise não altera variáveis de fora; devolva o valor com return". Isto vale **também com `uniq`** e **também na fase 1** (sequencial), de propósito: o resultado do programa é o mesmo com ou sem concorrência.
- **Funções, structs e interfaces** do projeto e dos boosters: o AST é só de leitura e pode ser compartilhado; o mapa de funções é clonado por promise (o interpretador escreve nele ao entrar num bloco).
- **Estado de página que o bloco NÃO pode alterar:** `Session.set/del/clear/renew`, `redirect`, cookies e cabeçalhos da resposta (`Http.json`, status...). Dão erro: "isto altera a resposta; faça fora do promise". **Pode ler:** a requisição (parâmetros, corpo, cabeçalhos) e a sessão, que entram como **cópia** tirada no começo.
- `Time.sleep`, `File.*`, `Mail.send`, `Http.*` e `Db.*` valem (com os limites da seção 7).

## 6. `Db`, `Job`, `Spec`

**Db.** Cada promise tem **a sua própria transação** e a sua própria visão do banco (o `sql.DB` do Go é seguro entre fios; o `tx` é por interpretador).

- **PostgreSQL/MySQL:** o `sql.DB` é um *pool*; promises concorrentes usam conexões diferentes, sem espera.
- **SQLite:** o djo abre **uma só conexão** (`SetMaxOpenConns(1)`), por causa de "database is locked". Vários promises que escrevem no mesmo `.db` **se enfileiram** nessa conexão (seguro, mas sem ganho de velocidade). A concorrência só rende para o que é espera de rede (`Http`).
- **Armadilha de impasse (SQLite):** se quem criou o promise está com `Db.begin` **aberto** quando o promise começa, a única conexão é do pai; o promise que usar o `Db` ficaria esperando o `commit`, e o pai estaria esperando o promise. A regra é: **um promise que usa o `Db` com uma transação aberta fora dele dá erro imediato** ("há uma transação aberta fora do promise"). O outro sentido (pai chama `Db.begin` com promises rodando) só espera as consultas deles terminarem e não trava; o limite de 10 s por consulta continua valendo.
- **`Db.begin` dentro do promise** é permitido e é do promise; vale o **ponto de salvamento**: se o bloco falha, a transação aberta dentro dele é desfeita antes do `error`. Escritas concorrentes no mesmo banco **não têm ordem garantida**: quem precisa de ordem usa `uniq`.
- O erro do Postgres numa transação aberta **antes** do promise (transação abortada) não se aplica aos promises concorrentes: eles não enxergam a transação de fora (pela regra acima eles nem podem usar o `Db` enquanto ela estiver aberta). Para promises sequenciais (`uniq` ou fase 1) valem as regras de antes: o `error` chama `Db.rollback:`.

**Job.** `Job.run` dentro de um promise retém o job na lista **do promise**; se o promise dá certo, a lista é entregue ao pai no momento da espera (e liberada com a página/job); se falha, é **descartada** (ponto de salvamento). `Job.give_up` dentro de um job é permitido em promise: o sinal é repassado ao pai na espera e o job vai para `dead`, como hoje. O limite de 20 chamadas `Http` por job é do job inteiro (seção 7).

**Spec / `djo spec`.** O `djo spec` roda os promises **sempre em sequência**, mesmo na fase 2 (testes determinísticos); `Spec.get` e companhia, `Spec.emails`, `Spec.jobs` funcionam dentro. `Spec.fail`/`Spec.skip` dentro de um promise passam como na v2 (o `finally` roda) e são repassados ao pai na espera. `Spec.try` e `expect.raises` continuam, e passam a devolver `code`, `data` e `file`.

## 7. Limites (a máquina tem pouca RAM)

| Limite | Regra |
|---|---|
| **Passos e tempo** | **um orçamento só** para a execução inteira; os promises somam no mesmo contador (atômico) e obedecem ao mesmo prazo. Estourar é **fatal** para todos: os outros promises são cancelados (um sinal de cancelamento conferido no `tick`), a execução termina com o erro de limite, e **nenhum `finally` roda**, como na v2 |
| **Chamadas `Http`** | o contador de 20 por job (e o de páginas) é **um só e atômico**; a 21ª, de qualquer promise, é fatal. Para o Hub com ERPs paginados eu recomendo uma opção de servidor `-jobs-http` (global; não por job, porque o job aumentaria o limite que o limita) |
| **Promises ao mesmo tempo** | **`-promise-max N`** por página/`action`/job (padrão **4**, e **1** nos perfis `tiny` e `nano`) e um teto do servidor inteiro (padrão **32**). Os promises além do teto **não falham**: esperam vaga ou, se for hora de esperá-los, rodam no próprio fio de quem espera. Nunca há impasse por falta de vaga |
| **Memória** | cada promise tem um interpretador próprio (alguns KB) e uma cópia das variáveis que usa (teto de 1 MB por promise na v1, mensagem clara) |
| **Profundidade** | o `maxDepth` é por promise |
| **Saída** | o buffer da página tem o limite de hoje; as saídas dos promises somam |

**Falhas fatais e os outros promises:** quando um promise estoura um limite fatal, o pai recebe a falha fatal **na espera**, e os promises irmãos ainda rodando são **cancelados** e não têm `error` nem `finally` executados (a execução inteira acabou).

## 8. Cada bloco, em que fio, em que ordem

Num promise concorrente, **o corpo, o `success`, o `error` e o `finally` rodam todos no mesmo fio e no mesmo interpretador do promise**, um depois do outro (o `success`/`error` só começam quando o corpo termina). O pai não vê nada disso até a espera, e então recebe: o valor, a saída em buffer, a lista de jobs retidos e, se for o caso, o erro ou o sinal (`give_up`, `Spec.fail`).

- O `finally` do promise roda no fim do promise (não no do pai). O `finally` do **pai** (de um promise externo) só roda **depois** que os promises filhos da função foram esperados, para não limpar algo que os filhos ainda usam.
- As regras fatais da v2 valem por promise e **se propagam**: fatal em qualquer fio é fatal para a execução inteira.
- Erro sem `error{}`: guardado até a espera e relançado **no fio do pai**, no ponto de uso, com a `line` e o `file` de origem.

## 9. Fases e parecer

**Fase 1 (recomendo entregar já):** `promise`/`success`/`error`/`finally` em chaves e indentado, `[param]`, `return` como saída do bloco, expressão (`var p = promise...`), `uniq`, ponto de salvamento, mapa do erro, `reject:`, fatais, isolamento (variáveis livres copiadas, escrita de fora recusada, estado de página recusado), tudo **em sequência**: um `promise` roda **assim que aparece**, até o fim, e a espera de `p` é imediata. A fase 1 **aceita a sintaxe sem `uniq`**.

**Isso induz ao erro?** Não, se a doc e o desenho dizerem três coisas:
1. `promise` sem `uniq` **não garante ordem entre promises** (pode ser concorrente; hoje ainda não é). Quem precisa de ordem escreve `uniq`.
2. As regras de isolamento **já valem** na fase 1; assim um código correto agora **continua correto** quando o paralelo chegar (só fica mais rápido).
3. Não aceito, em nenhuma fase, o comportamento "sem `uniq` sequencial por acaso e depende disso".

O risco real é o usuário esperar ganho de velocidade agora; a doc diz "ainda sequencial".

**Fase 2:** concorrência real: um interpretador por promise (`Interp.clone()`: global copiado, funções clonadas, `dbs` sem transação, `job` com lista própria, `webState` só de leitura), contadores atômicos, cancelamento, `-promise-max`, `-jobs-http`, espera estruturada, buffers de saída. **`-race`:** (a) nenhuma estrutura mutável compartilhada: o clone deep-copy das variáveis livres e do mapa de funções; (b) `steps`, `outCalls`, `slept`, `wrote` e o cancelamento viram atômicos num `budget` compartilhado; (c) o AST é imutável depois do parse (checar com um teste que roda a mesma função em 50 promises); (d) testes de estresse com `-race` em todos os perfis (`GOMAXPROCS` baixo, para a máquina de RAM curta).

**Estimativa (honesta):** a fase 1 é de tamanho médio, parecida com o Job: parser (cláusulas, `[param]`, `uniq`, expressão), interpretador (blocos com valor, savepoint, isolamento), testes e docs; o que mais custa são as **regras de isolamento** (análise de variáveis livres, proibições). A fase 2 é **três a quatro vezes** a fase 1 em risco e testes (clone do interpretador, atômicos, cancelamento, `-race`, SQLite). Eu **não** colocaria as duas na mesma entrega.

**O que eu faria:** fase 1 agora, fase 2 só depois de usar a fase 1 no Hub e medir se a espera de rede (`Http`) é mesmo o gargalo; a primeira versão da fase 2 com `-promise-max` **padrão 1** no servidor (sequencial) até o operador ligar.

## 10. Compatibilidade

Busca de palavras inteiras (`error`, `success`, `finally`, `promise`, `uniq`, `resolve`, `reject`) em `exemplos/`, `boosters-oficiais/`, `docs/`, no site `djo-lang` e no Djornal: **nenhuma ocorrência como identificador, variável, função ou campo**; só chaves de mapa e texto (`r["error"]`, `"erro"`). `uniq` não aparece em lugar nenhum.

O desenho **não reserva nada**; as palavras são **contextuais**, como `val` e `case` do `match`:

- **`promise`** só é palavra quando vem seguida de `{` (forma com chaves) ou sozinha numa linha com corpo indentado, como **primeira coisa** de uma instrução, ou depois de `=`, `return` ou `uniq`. `var promise = 1`, `promise = 2`, `promise:x`, `print promise` e `{"promise": 1}` são o que eram.
- **`uniq`** só vale se a palavra seguinte for `promise`.
- **`success`, `error`, `finally`** só são cláusulas **logo depois do `}`** (ou do corpo indentado) de um `promise`, e só seguidas de `{` (ou da quebra de linha com corpo indentado). `var error = 1`, `print error`, `r["error"]` (o `error` que o `Http.get` devolve) e `{"success": true}` **continuam funcionando**.
- **`[nome]`** só é o parâmetro como primeira linha de `success{}`/`error{}`.
- **`reject:`** é função nativa; função do usuário com o mesmo nome tem prioridade (como todas as nativas).
- **`return` dentro do promise muda de significado** (sai do bloco). É a única mudança para código que **use** a palavra nova: código antigo não tem `promise`, então não é afetado.
- **Único atrito:** uma variável chamada `error`/`success`/`finally` usada como primeira palavra de uma linha, **imediatamente** depois do `}` de um `promise`, seguida de `{`. Praticamente impossível; a mensagem de sintaxe aponta o caso.
- **Templates (`{% %}`)** usam só a forma com chaves, como os outros blocos.

**Perfis e build:** a sintaxe vale em todos (`noweb`, `nodb`, `nonet`, placas). O código de concorrência da fase 2 usa goroutines (já usadas pelo servidor); nos perfis `tiny`/`nano` o padrão é `-promise-max 1`. O `djo build` empacota o AST como o resto. `*_off.go`: o ponto de salvamento do `Db` e do `Job` ganha `no-op`.

## 11. Exemplos

**A. `Http.get` com falha (sequencial ou concorrente)**

```
f buscar_clientes
    params[pagina]
    return promise{
        var r = Http.get:"https://api.tiny.com.br/clientes?p=" + str:pagina
        if
            cond[not r["ok"]]
            reject:"tiny_http":"Tiny respondeu " + str:r["status"]:{"status": r["status"], "rede": r["error"]}
        return Json.decode:r["body"]
    }success{
        [dados]
        return dados
    }error{
        [err]
        Db.exec:"INSERT INTO falhas(codigo, msg) VALUES (?, ?)":[err["code"], err["msg"]]
        return {"itens": [], "erro": err}
    }
```

**B. O Hub chamando dois ERPs ao mesmo tempo (fase 2; na fase 1 é em sequência, com o mesmo resultado)**

```
var omie = promise{
    return Json.decode:(Http.get:url_omie)["body"]
}error{
    [err]
    return {"itens": [], "erro": err["msg"]}
}
var tiny = promise{
    return Json.decode:(Http.get:url_tiny)["body"]
}error{
    [err]
    return {"itens": [], "erro": err["msg"]}
}
// o primeiro uso espera
print len:omie["itens"] + len:tiny["itens"]
```

**C. Valor inválido**

```
f valor_em_centavos
    params[texto]
    var v = float:texto
    if
        cond[v == nil]
        reject:"valor_invalido":"valor não é número: " + texto:{"campo": "valor", "recebido": texto}
    return round:(v * 100)

var c = uniq promise{
    return valor_em_centavos:linha["valor"]
}error{
    [err]
    return nil
}
```

**D. Dentro de um Job, com `Job.give_up`**

```
f sincronizar
    params[id]
    uniq promise{
        enviar_para_erp:id
    }error{
        [err]
        if
            cond[err["code"] == "erp_recusou"]
            Job.give_up:"o ERP recusou o pedido " + str:id     // dead, sem repetir
        reject:err                                             // outros erros: o job tenta de novo
    }
```

**E. Com `Db.begin` (sequencial, na mesma conexão)**

```
uniq promise{
    Db.begin:
    Db.exec:"UPDATE contas SET saldo = saldo - ? WHERE id = ?":[v, de]
    Db.exec:"UPDATE contas SET saldo = saldo + ? WHERE id = ?":[v, para]
    Db.commit:
}success{
    print "transferido"
}error{
    [err]
    print "nada mudou: " + err["msg"]       // a transação aberta dentro foi desfeita
}
```

**F. `finally` fechando uma marca**

```
Db.exec:"UPDATE sync SET rodando = 1, ate = ? WHERE nome = 'omie'":[prazo]
uniq promise{
    sincronizar_pagina:1
    sincronizar_pagina:2
}success{
    print "sincronizado"
}finally{
    Db.exec:"UPDATE sync SET rodando = 0 WHERE nome = 'omie'"
}
```

(Sem `error`, o erro sobe depois de o `finally` liberar a marca; se for um limite fatal, o `finally` não roda: por isso a marca tem validade, `ate`.)

## 12. Plano de testes e documentação

**Parser:** todas as combinações da tabela da seção 2 (válidas e inválidas, com mensagem boa), chaves e indentado, `}success{` na mesma linha e em linhas separadas, `[nome]` presente e ausente, `uniq`, expressão (`var`, atribuição, argumento, `return promise...`), dentro de `{% %}`, `return` no `finally`, nomes antigos continuando variáveis (`var error`, `r["error"]`, `{"success": true}`, `promise = 1`, `Spec.try`), aninhamento.
**Execução (fase 1):** valor por `return` em cada bloco, o valor do promise nos 4 casos da seção 3, `return` sai do bloco e não da função, erro do `success` e do `error` subindo com o `finally` rodando, erro no `finally` vencendo, `reject:` nas formas e `reject:err` relançando, mapa do erro com `file` de booster, isolamento (escrever em variável de fora → erro; ler → cópia; lista copiada fundo), estado de página recusado.
**Fatais:** laço dentro do promise (passos), tempo, 21ª `Http`, recursão: o `error` não pega e o `finally` não roda; `Spec.fail/skip`, `Job.give_up` e `redirect` (recusado dentro; o do pai passa).
**Db e Job:** `Db.begin` dentro (desfeito ao falhar) e fora (mantido, o `Db` no promise recusado), jobs retidos dentro (descartados) e fora (mantidos), `error` com `Job.give_up` → `dead`; Postgres se houver.
**Fase 2:** `-race` com 50 promises sobre a mesma função, estouro de passos e de `Http` com vários fios, cancelamento dos irmãos, SQLite concorrente, teto `-promise-max`, a espera no primeiro uso e no fim da função, a saída em ordem, o `djo spec` sempre em sequência.
**Matriz:** 7 perfis + `-race`; specs `.djo` do recurso e um exemplo em `exemplos/`.
**Docs:** seção "Erros e promise" em `docs/01-basico.md`, palavras e `reject:` em `docs/06-referencia.md`, transações em `docs/05-banco.md`, jobs em `docs/16-jobs.md` (fim do `quebrar:`), testes em `docs/14-testes.md`, um exemplo novo, e a página que explica "sem `uniq` não há ordem".

## 13. Fora da v1/v2

Encadear (`.then` de `.then`), `await` explícito, cancelar um promise na mão, `Promise.all` (a espera estruturada já cobre o caso comum), tipos de exceção, `retry` (é do Job), pilha de chamadas no erro, códigos finos para erros do djo, `finally` com valor.

## 14. Perguntas abertas

1. **`uniq`**: a leitura do Vahrok (sem `uniq` = pode rodar junto; com `uniq` = em sequência) é a do usuário? Ou `uniq` quer dizer "só uma execução deste bloco por vez" (exclusão mútua)?
2. **`return` sai do bloco** (e não da função): o usuário aceita? É o que permite o promise concorrente e o `return promise{...}` como expressão.
3. **Isolamento obrigatório** (variáveis de fora copiadas, escrita de fora recusada), **também** na fase 1 e com `uniq`: ok? Sem isso a fase 2 quebraria código da fase 1.
4. **Fases**: aceita entregar a fase 1 (tudo em sequência, sintaxe completa) antes da concorrência real? E a fase 2 só depois do Hub usar e medir?
5. **Espera**: no **primeiro uso da variável** e **no fim da função** (concorrência estruturada), em vez de um `await`/`wait:` explícito. Ok?
6. **Tetos** da fase 2 (padrões que sugeri: 4 promises por execução, 32 no servidor, 1 nos perfis `tiny`/`nano`, 1 MB de cópia por promise): ajustar?
7. **Saída (`print`) dentro do promise** entra na página no momento da espera, na ordem do código: ok?
8. **Estado de página dentro do promise recusado** (`Session` escrita, `redirect`, cabeçalhos, cookies): ok na v1, ou o usuário precisa de algum deles em promise?
9. **Limite de 20 chamadas `Http` por job**: configurável por `-jobs-http` (recomendado) ou por job?
