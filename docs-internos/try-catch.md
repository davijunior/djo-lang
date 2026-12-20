# try / tratamento de erros na djo: desenho (v1)

Status: **proposta, nada implementado**. Autor: Aurelion. Para aprovação do Vahrok e do usuário. Base lida: `homologation` d64a77a (`ast.go`, `interp.go`, `lexer.go`, `db.go`, `job_types.go`, `actions.go`, `docs/05`, `docs/16`).
Motivo: o Hub chama APIs externas o tempo todo; erro de dado ou de rede não pode virar 500.

## 0. Como é hoje (fatos do código)

- Todo erro de execução é um `panic(*djoError{Line, Msg})` (`fail()` em `ast.go`). Só o topo (`Interp.Run`, `actions`, `runOne` dos jobs) dá `recover`. Nada no meio do programa captura.
- `redirect` usa outro sinal (`haltSignal`), que encerra a página sem erro.
- Ao fim de `Run`, a transação aberta é desfeita (`closeTx`) e os jobs retidos são descartados ou liberados conforme o erro.
- Limites de passos, de tempo e de chamadas `Http` por job (`outMax`) são `fail()` comuns.

## 1. Resumo e recomendação

1. **`try` é um bloco, como `if`/`else`.** O erro entra numa variável pelo `else[e]`. Sem `catch`, sem `finally`, sem tipos de exceção.
2. **O erro é um mapa**, igual ao que o `Http.get` já devolve: `{"msg", "line", "code", "data"}`. Quem já sabe ler `r["error"]` sabe ler isto.
3. **`raise:` lança erro próprio**, com código e dados; substitui o `quebrar:` da Lissandra.
4. **O `try` é um ponto de salvamento:** o que ele abriu (transação, jobs retidos) é desfeito se o bloco falhar. O que já saiu para o mundo (e-mail, `Http.post`) não volta.
5. **Não é capturável o que existe para proteger o servidor:** passos, tempo, limite de `Http` por job, `Spec.fail/skip`, `Job.give_up`, `redirect`.
6. **Nada de palavra nova além de `try`** (e a função `raise:`). Nenhum exemplo do repositório, do site ou dos boosters usa esses nomes.

## 2. Sintaxe

Segue o desenho dos blocos de hoje: indentação, ou chaves `try{ ... } else[e]{ ... }`.

```
try
    var r = Http.get:"https://api.omie.com.br/clientes"
    if
        cond[not r["ok"]]
        raise:"omie_fora":"Omie indisponível":{"status": r["status"]}
    var dados = Json.decode:r["body"]
    print len:dados["itens"]
else[e]
    print "falhou: " + e["msg"]
```

- `try` roda o bloco; se nada falhar, o `else` é **pulado**.
- `else[e]` roda só se o bloco falhou; `e` existe só dentro dele. Sem `[e]` (`else` puro) também vale, quando não interessa o erro.
- Sem `else`, o `try` é **engolir o erro**: `try` sozinho é aceito e ignora a falha. (Pergunta 3.)
- O `try` pode ficar dentro de função, de `if`, de laço, de job e de `action`, e pode ser aninhado.
- `return`, `break` e `continue` dentro do `try` valem como em qualquer bloco.

### Exemplo A: chamar Http e tratar a falha

```
f buscar_clientes
    params[pagina]
    try
        var r = Http.get:"https://api.tiny.com.br/clientes?p=" + str:pagina
        if
            cond[not r["ok"]]
            raise:"tiny_http":"Tiny respondeu " + str:r["status"]:{"status": r["status"], "rede": r["error"]}
        return Json.decode:r["body"]
    else[e]
        Db.exec:"INSERT INTO falhas(codigo, msg) VALUES (?, ?)":[e["code"], e["msg"]]
        return {"itens": [], "erro": e}
```

### Exemplo B: função que pode dar erro de dado

```
f valor_em_centavos
    params[texto]
    var v = float:texto
    if
        cond[v == nil]
        raise:"valor_invalido":"valor não é número: " + texto:{"campo": "valor", "recebido": texto}
    return round:(v * 100)

// quem chama
try
    var c = valor_em_centavos:linha["valor"]
else[e]
    push:erros:{"linha": n, "motivo": e["msg"], "dados": e["data"]}
```

### Exemplo C: dentro de um Job

```
f sincronizar
    params[id]
    try
        enviar_para_erp:id
    else[e]
        if
            cond[e["code"] == "erp_recusou"]
            Job.give_up:"o ERP recusou o pedido " + str:id     // não adianta repetir
        raise:e                                                // outros erros: o job tenta de novo
```

`raise:e` (com o mapa de um erro) **relança** o mesmo erro, com a mesma linha e os mesmos dados.

## 3. O que o erro contém

| Campo | Valor |
|---|---|
| `msg` | o texto da mensagem (o mesmo que hoje aparece no 500) |
| `line` | a linha onde o erro nasceu (a do `raise:`, ou a da instrução que falhou); `0` se não houver |
| `code` | `"erro"` para os erros do próprio djo (tipo errado, índice fora, divisão por zero, `Db`...); o código dado, para os de `raise:` |
| `data` | `nil` nos erros do djo; o mapa/valor dado ao `raise:` |

**Lançar erro:** `raise:"mensagem"`, `raise:"codigo":"mensagem"` e `raise:"codigo":"mensagem":dados`. Código e mensagem são `String`; `dados` é qualquer valor que caiba em JSON (para sair no log e no `Json.encode`). Um `raise:` fora de qualquer `try` é um erro de página comum (500; no job, repete a tentativa), com o `code` no log. Mensagem de erro **do djo** não ganha códigos finos na v1: `code` é sempre `"erro"` (pergunta 4).

## 4. O que NÃO é capturável (e por quê)

| Situação | Por quê |
|---|---|
| Limite de passos e de tempo (página, job, spec) | Um `while{ cond[true] try ... }` capturaria o estouro e o limite deixaria de proteger o servidor. |
| Limite de chamadas `Http` por job (20) | Mesma razão: um laço com `try` esgotaria o orçamento "de graça" sem parar. A chamada que passa do limite aborta o job. |
| Limite de profundidade de chamadas (`maxDepth`) | Capturável **seria** seguro, mas o erro sempre indica recursão sem fim; abortar é a resposta certa. Fica fatal (pergunta 5). |
| `Spec.fail` e `Spec.skip` | São o resultado do teste, não um erro do código testado. É a regra que o `Spec.try` já segue. |
| `Job.give_up` | É uma ordem ao motor ("não repita"), não uma falha. |
| `redirect` (`haltSignal`) | Encerra a página de propósito; o `try` deixa passar. |
| Erro de sintaxe e `panic` interno do Go | O primeiro nunca chega a rodar; o segundo é bug do djo e não deve ser escondido. |

Tecnicamente: o `try` faz `recover()` e só captura `*djoError` marcado como capturável; os fatais ganham uma marca (`fatal bool`) e passam direto.

## 5. Interações

- **`Db.begin`.** Se a transação foi aberta **dentro** do `try` e o bloco falha, ela é desfeita (`rollback`) antes do `else`. Se foi aberta **antes** do `try`, ela continua aberta e o erro **não** a desfaz sozinho: o `else` decide (`Db.rollback:` ou seguir e `Db.commit:`). Motivo: o `try` só pode desfazer o que ele mesmo começou. Um `Db.begin` com outro já aberto continua sendo erro como hoje.
- **Jobs retidos (`Job.run`).** Os jobs que o `try` retém e que falharam junto com o bloco são **descartados** no ponto de salvamento; os de antes do `try` ficam. Se o erro foi capturado, a página termina bem e os retidos restantes são liberados. Se o `else` relança (`raise:e`), a página dá erro e vale a regra de hoje: tudo é descartado.
- **Limites de `Http`.** O contador é da execução inteira e **não** volta no `try`: 20 chamadas no job continuam sendo 20, falhando ou não. Documentar com o exemplo do laço.
- **`Session`.** Não é desfeita: o que foi gravado antes da falha fica gravado (a sessão não tem transação). Quem precisar de tudo-ou-nada grava a sessão **depois** do `try`.
- **E-mail e `Http.post`.** Saem na hora e não voltam; só o dado que o djo controla (banco, fila) tem ponto de salvamento.
- **`Spec.try` e `expect.raises`.** Continuam como estão (chamam uma função e devolvem `{ok, value, error, line}`). Passam a devolver também `code` e `data` no erro de um `raise:`; um `Spec.try` não captura o `Spec.fail`. Dentro do `djo spec`, o `try` da linguagem também funciona e deixa passar `Spec.fail/skip`.
- **`action`.** Um erro **não capturado** continua virando a resposta de erro de hoje. O `code` do `raise:` aparece no log (e na resposta? pergunta 6).

## 6. Compatibilidade, builds e perfis

- **Palavra nova:** `try` passa a ser reservada. Dá erro de sintaxe em quem tem uma variável ou função chamada `try`. Procurei em `exemplos/`, `boosters-oficiais/` e no site (`djo-lang`): **nenhum uso**. O `Spec.try:` continua valendo (depois do ponto o nome é de um namespace; vai ter teste específico). `raise` é função nativa, então só sombreia uma função de usuário com esse nome (que já seria erro de nome duplicado, como com as outras nativas).
- **`else[e]`:** reaproveita a palavra `else`; o parser decide pelo bloco anterior (`try` ou `if`).
- **Sem custo de perfil:** é só interpretador; vale em `noweb`, `nodb`, `nonet` e nos builds de placa. O ponto de salvamento do `Db` e dos jobs entra só onde esses códigos existem (os arquivos `*_off.go` ganham um `no-op`).
- **`djo build`:** o `try` entra no AST e é empacotado como o resto; o executável antigo não lê programa novo, como em toda versão nova da linguagem.
- **Compatível para trás:** programa sem `try` nem `raise` roda igual; o custo de quem não usa é zero.

## 7. Plano de testes

1. Parser: `try` com e sem `else`, com `else[e]`, aninhado, com chaves, dentro de `{% %}` das páginas, e erro de sintaxe com mensagem boa (`else` sem `try` nem `if`).
2. Captura: erro de tipo, índice fora, divisão por zero, erro de `Db`, `raise:` nas três formas, `raise:e` relançando (mesma linha e dados).
3. O mapa `e`: `msg`, `line`, `code`, `data`, e `Json.encode:e`.
4. Fatais passam: laço com `try` e passos infinitos, tempo, 21ª chamada `Http` no job, recursão sem fim, `Job.give_up`, `redirect`, `Spec.fail/skip`.
5. `Db`: `begin` dentro do `try` que falha (desfeito e sem transação aberta depois), `begin` fora (continua aberta), `commit` depois.
6. Jobs: `Job.run` dentro do `try` que falha (descartado), antes (mantido), página termina bem; `raise:e` com retido (tudo descartado); contador de `Http` não volta.
7. Perfis: matriz de 7 perfis e `-race`; `Spec.try` e `expect.raises` com `code`/`data`.
8. Specs em `.djo` do próprio recurso (`djo spec`), como os do `markdown`.

**Documentação:** nova seção "Erros" em `docs/01-basico.md` (try, else[e], raise:, o mapa do erro), linha em `docs/06-referencia.md` (função `raise:`, palavra `try`, e a lista do que não se captura), nota em `docs/05-banco.md` (transações), `docs/16-jobs.md` (jobs e `try`, e o fim do `quebrar:`), `docs/14-testes.md` (`Spec.try`/`raises` com `code`) e um exemplo no `exemplos/`.

## 8. Fora da v1

`finally`/`ensure`, tipos de exceção e vários `else` por tipo, `retry` automático (já existe no Job), erro com pilha de chamadas, `try` como expressão (`var x = try ...`), códigos finos para os erros do djo.

## 9. Perguntas abertas para o usuário

1. **A palavra:** `try` com `else[e]` (recomendado: nenhuma palavra a mais, lê como "tente, senão") ou `try`/`catch[e]` (mais conhecido, mas uma segunda palavra reservada)?
2. **O nome de lançar:** `raise:` (recomendado, fica longe de `Spec.fail`) ou `erro:` (em PT, mas `erro` é nome comum de variável nos exemplos)?
3. **`try` sem `else`** engole o erro em silêncio: aceitamos, ou o `else` é obrigatório (mais seguro; o Hub teria de escrever `else` vazio)?
4. **Códigos para os erros do djo:** `code` sempre `"erro"` na v1, ou já uma lista curta (`tipo`, `indice`, `db`, `http`)? Mudar depois quebra quem comparar texto.
5. **Estouro de profundidade de chamadas:** fatal (recomendado) ou capturável?
6. **`action` com `raise:` sem captura:** só log, ou o `code` e `data` vão no corpo do erro (e um `code` conhecido muda o HTTP, ex.: 422)? Útil para os agentes, mas é contrato novo.
7. **Ponto de salvamento do `try`** (desfazer a transação e os jobs retidos que o bloco abriu): aprovam esse comportamento, ou preferem o `try` "puro", que só captura e deixa tudo ao programa?
