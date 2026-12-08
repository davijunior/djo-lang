---
titulo: Testar o seu site com djo spec
trilha: Aprender
capitulo: 10
estado: lançada (v0.12.0)
testado_em: "homologation 4f2ae2c (= djo v0.12.0) e djo v0.12.0 instalada, 2026-12-07; djo spec roda em processo, sem abrir porta (docs/_exemplos/sites/testar-site-cap10.sh, 7 verificações ok nos dois binários). NÃO testado: djo booster add expect pelo registro (rede; aqui foi instalado da pasta boosters-oficiais/expect), Spec.http_mock, Mail, Job, Limit, Postgres/MySQL em teste"
---

# Capítulo 10: Testar o seu site com `djo spec`

Até aqui você conferiu o site **olhando**: abriu a página, viu se estava certa. Isso funciona com três páginas e deixa de funcionar com trinta. Um **teste automático** é um pequeno programa que faz essa conferência por você, em um segundo, quantas vezes quiser. Na djo ele se chama **spec** (de *specification*, "especificação"), e o comando que roda todos é `djo spec`.

O projeto deste capítulo está em `docs/_exemplos/sites/cap10/`: uma lista de tarefas minúscula, com uma regra, um banco e uma página.

## O projeto que vamos testar

```
cap10/
  core/tarefas.djo       as regras (funções)
  index.djo.html         a página que lista as tarefas
  spec/tarefas_spec.djo  os testes
```

A pasta `core/` é onde ficam as funções do projeto; qualquer página e qualquer teste as chama pelo nome. Veja `core/tarefas.djo`:

```
f abrir
    Db.open:"tarefas.db"
    Db.exec:"CREATE TABLE IF NOT EXISTS tarefas (id INTEGER PRIMARY KEY, titulo TEXT NOT NULL, feita INTEGER NOT NULL DEFAULT 0)"

f limpar_titulo
    params[texto[String]]
    var t = trim:texto
    if
        cond[len:t == 0]
        reject:"titulo_vazio":"o título não pode ficar vazio"
    return t

f adicionar
    params[titulo[String]]
    var t = limpar_titulo:titulo
    abrir:
    Db.exec:"INSERT INTO tarefas (titulo) VALUES (?)":[t]

f listar
    abrir:
    return Db.query:"SELECT id, titulo, feita FROM tarefas ORDER BY id"

f pendentes
    var n = 0
    for
        each[t in listar:]
        if
            cond[t["feita"] == 0]
            n = n + 1
    return n
```

(O `reject:` com dois textos lança um erro com um **código** (`titulo_vazio`) e uma mensagem. Ele foi visto na [documentação de Erros e promises](../../01-basico.md#erros-e-promises).)

## Passo 1: instalar os matchers

Um teste precisa **conferir** valores. Quem faz isso é o **booster** `expect` (um booster é um pacote pronto que você instala no projeto). Dentro da pasta do projeto:

```
djo booster add expect
```

Ele avisa `atenção: ele pede permissão para usar Spec`. É esperado: é a única permissão dele, e `Spec` só existe dentro do `djo spec`.

Isso cria a pasta `boosters/` e o arquivo `boosters.lock`. Faça uma vez por projeto.

## Passo 2: o primeiro teste

Crie `spec/tarefas_spec.djo`. Cada função cujo nome começa com `it_` é **um teste**:

```
f it_limpar_titulo_tira_espacos
    expect.eq:(limpar_titulo:"  estudar  "):"estudar"
```

Leia a linha assim: "**espero que** o resultado de `limpar_titulo:"  estudar  "` **seja igual a** `"estudar"`". Todo matcher segue o desenho `expect.nome:valor_real:valor_esperado`, o que o seu código produziu primeiro e o que você queria depois. Os parênteses em volta da chamada são os mesmos do capítulo 4: sem eles, o `:"estudar"` seria engolido pela chamada de dentro.

Rode, na pasta do projeto:

```
djo spec
```

## O arquivo de testes completo

```
f it_limpar_titulo_tira_espacos
    expect.eq:(limpar_titulo:"  estudar  "):"estudar"

f it_titulo_vazio_da_erro
    expect.raises:"limpar_titulo":["   "]:"vazio"

f it_titulo_vazio_tem_codigo
    expect.raises_code:"limpar_titulo":["   "]:"titulo_vazio"

f it_comeca_sem_tarefas
    expect.eq:(listar:):[]

f it_adicionar_grava_no_banco
    adicionar:"estudar"
    adicionar:"descansar"
    expect.len:(listar:):2
    expect.eq:(pendentes:):2

f it_pagina_mostra_as_tarefas
    adicionar:"estudar"
    var r = Spec.get:"/"
    expect.status:r:200
    expect.include:r["body"]:"<li>estudar</li>"
```

Saída:

```
......

6 specs, 0 falhas, 0 erros, 0 pulados, em 0.01s
```

Cada ponto é um teste que passou. O tempo muda de máquina para máquina.

O que cada teste mostra:

- **`expect.eq`** compara dois valores. Funciona também com listas e mapas (`expect.eq:(listar:):[]` confere "lista vazia").
- **`expect.raises:"função":[argumentos]:"trecho"** chama a função e espera que ela **dê erro**, com o trecho dentro da mensagem. Note que o nome da função vai **entre aspas** e os argumentos **numa lista**: o `expect` é que faz a chamada, para poder pegar o erro.
- **`expect.raises_code:"função":[argumentos]:"código"`** é o primo do anterior: em vez da mensagem, confere o **código** do erro, o primeiro texto do `reject:"código":"mensagem"`. É o jeito mais simples de provar *qual* erro a função lança.
- **`expect.len`** confere o tamanho de uma lista, mapa ou texto.
- **`Spec.get:"/"`** pede a página `/` **sem abrir servidor nem porta**: a requisição passa direto pelo site, dentro do próprio teste. A resposta é um mapa com `status`, `body` e `headers`. `expect.status` confere o código e `expect.include` procura um trecho no texto.

## Cada teste começa do zero

Repare que o teste `it_comeca_sem_tarefas` espera a lista **vazia**, mesmo vindo depois de outro que grava tarefas. Isso é de propósito: **cada teste roda isolado**, com um interpretador novo e uma pasta temporária para os bancos SQLite. O `Db.open:"tarefas.db"` abre `tarefas.db` **nessa pasta**, que é apagada no fim do teste.

Duas boas notícias: o banco do seu projeto nunca é tocado (depois do `djo spec`, não aparece nenhum `tarefas.db` na pasta), e a página chamada por `Spec.get` enxerga o que o teste gravou, porque usa a mesma pasta temporária.

Por isso a ordem dos testes não importa, e um teste que falha não contamina os outros.

## Quando o teste falha

O teste serve para isso. Veja `docs/_exemplos/sites/cap10/falhas/falha_spec.djo`, com cinco testes feitos para dar problema:

```
f it_conta_errada
    adicionar:"estudar"
    expect.eq:(pendentes:):2

f it_chama_funcao_inexistente
    voar:

f it_codigo_do_erro
    var r = Spec.try:"limpar_titulo":["  "]
    expect.be_false:r["ok"]
    expect.eq:r["code"]:"titulo_vazio"

f it_ainda_nao
    Spec.skip:"falta decidir a regra"

f it_codigo_trocado
    expect.raises_code:"limpar_titulo":["  "]:"outro_codigo"
```

Rode apontando para a pasta: `djo spec falhas`.

```
FE.*F

Problemas:

  1) conta errada
     falhas/falha_spec.djo:3
     os valores são diferentes
     esperado: 2
     recebido: 1

  2) chama funcao inexistente [erro]
     falhas/falha_spec.djo:6
     função ou struct 'voar' não existe

  3) codigo trocado
     falhas/falha_spec.djo:17
     o código do erro é diferente
     esperado: "outro_codigo"
     recebido: "titulo_vazio"

Pulados:
  * ainda nao (falhas/falha_spec.djo): falta decidir a regra

5 specs, 2 falhas, 1 erro, 1 pulado, em 0.01s
```

Os símbolos da primeira linha, um por teste:

| Símbolo | Quer dizer |
|---------|------------|
| `.` | passou |
| `F` | **falhou**: o `expect` conferiu e o valor não era o esperado |
| `E` | **erro**: o código quebrou antes de chegar a conferir (função que não existe, erro de sintaxe) |
| `*` | pulado, com `Spec.skip` |

Falha e erro são coisas diferentes. Na **falha** o seu código rodou e deu a resposta errada: o relatório mostra `esperado` e `recebido` e a **linha do `expect`** no arquivo de testes. No **erro** o código nem terminou: leia a mensagem.

O teste `it_codigo_trocado` mostra a falha do `expect.raises_code`: o código real era `titulo_vazio` e o teste esperava outro.

O terceiro teste (`it_codigo_do_erro`) passou. O `Spec.try` chama a função **capturando o erro** e devolve um mapa com `ok`, `value`, `error` e `code`. Use o `expect.raises_code` quando só quer conferir o código; use o `Spec.try` quando quer olhar o resultado inteiro (por exemplo, também o `data` do erro).

O quarto, `Spec.skip:"motivo"`, para o teste ali e o marca como pulado. Serve para deixar um teste anotado sem que ele atrapalhe a suíte.

## Rodar só uma parte, e o código de saída

```
djo spec -e vazio           só os testes que têm "vazio" no nome ou no arquivo
djo spec falhas             só os arquivos dessa pasta
djo spec --json             saída em JSON (para programas e CI)
djo spec --lang en          mensagens em inglês
```

`djo spec -e vazio` rodou 2 testes (`titulo vazio da erro` e `titulo vazio tem codigo`) e imprimiu `2 specs, 0 falhas, 0 erros, 0 pulados`.

O **código de saída** do comando diz se deu certo, e é o que ferramentas automáticas leem:

| Código | Quer dizer |
|--------|------------|
| `0` | tudo passou (ou foi pulado) |
| `1` | algum teste falhou ou deu erro |
| `2` | o comando foi mal usado ou não achou nenhum `*_spec.djo` |

Um filtro `-e` que não acha nada **sai com `0`** e escreve `0 specs`: confira se o texto está certo.

Com `--json`, o mesmo teste que falhou fica assim:

```
{
  "resumo": {"total": 1, "passaram": 0, "falharam": 1, "erros": 0, "pulados": 0, "duracao_ms": 34},
  "specs": [
    {"arquivo": "spec/falha_spec.djo", "nome": "conta errada", "status": "falhou",
     "mensagem": "os valores são diferentes", "esperado": "2", "recebido": "1", "linha": 3, "duracao_ms": 34}
  ]
}
```

(O arquivo real sai com uma chave por linha; aqui foi compactado.)

## Os matchers mais usados

| Matcher | Passa quando |
|---------|--------------|
| `expect.eq:real:esperado` | os dois são iguais (listas e mapas por dentro; `1` e `1.0` são iguais) |
| `expect.not_eq:real:esperado` | são diferentes |
| `expect.be_true:v` `be_false:v` `be_nil:v` | o valor é `true`, `false` ou `nil` |
| `expect.include:coleção:item` | o texto contém o trecho, a lista tem o item ou o mapa tem a chave |
| `expect.len:coleção:n` | o tamanho é `n` |
| `expect.gt:a:b` `lt` `gte` `lte` | comparação de números |
| `expect.raises:"função":[args]:"trecho"` | a função dá erro com esse trecho na mensagem |
| `expect.raises_code:"função":[args]:"código"` | a função dá erro com esse código (o do `reject:`) |
| `expect.status:resposta:código` | a resposta de uma rota tem esse código HTTP |
| `expect.json:resposta:"a.b":valor` | o corpo JSON da resposta tem esse valor no caminho |

A lista completa, com a mensagem de falha de cada um, está na página do booster `expect` (documentação original: `docs/18-booster-expect.md`).

## O que o `djo spec` não faz

- **Só o SQLite fica isolado.** Um `Db.open:"postgres://..."` conversa com o servidor de verdade, e o teste que fizer isso grava nele. Nos testes, use um arquivo `.db`.
- **`File` escreve na pasta real do projeto**, como em qualquer script. Só os bancos vão para a pasta temporária.
- A **sessão** não passa de uma chamada `Spec.get` para a outra (o `Set-Cookie` aparece nos `headers` da resposta, mas é você que tem de mandá-lo de volta no cabeçalho `Cookie`).
- `Spec` só existe **dentro do `djo spec`**: uma página ou um script que chame `Spec.get` recebe um erro.
- O servidor e o `djo build` ignoram a pasta `spec/`.

## Resumo

| Quero… | Escrevo |
|--------|---------|
| instalar os matchers | `djo booster add expect` (uma vez) |
| criar um teste | `f it_o_que_espero` num arquivo `spec/algo_spec.djo` |
| conferir um valor | `expect.eq:(minha_funcao:3):9` |
| esperar um erro | `expect.raises:"funcao":[args]:"trecho"` |
| chamar uma página | `var r = Spec.get:"/"` e `expect.status:r:200` |
| rodar todos | `djo spec` |
| rodar um só | `djo spec -e parte-do-nome` |

## Exercícios

1. Escreva um teste que adiciona uma tarefa com espaços (`"  ler  "`) e confere que a página mostra `<li>ler</li>`.
2. Adicione um teste que **deve falhar** (por exemplo `expect.eq:(pendentes:):99`), leia o relatório e depois conserte.
3. Crie `marcar_feita` em `core/tarefas.djo` e escreva dois testes: um para o caso certo e um para um `id` que não existe.

## Próximo capítulo

Publicar o seu site.
