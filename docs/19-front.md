# Front-end em djo (booster `front`)

Com o booster `front` instalado, o site também escreve o front-end em djo:

| Fonte | Vira | URL |
|---|---|---|
| `app.djo.script` | JavaScript (módulo ES) | `/app.js` |
| `app.djo.style` | CSS | `/app.css` |

- `djo serve` compila quando o arquivo é pedido (e guarda o resultado até o fonte mudar). Em `-dev`, o erro aparece no console do navegador (script) ou num comentário (estilo), com arquivo e linha.
- `djo build` compila tudo ao empacotar e põe `app.js` e `app.css` no executável; os fontes ficam de fora. Erro de sintaxe barra o build.
- Um `app.js` de verdade vence o fonte no `serve`; no `build` o conflito é erro.
- O fonte cru (`/app.djo.script`) nunca é servido. Sem o booster, os fontes são ignorados (o `build` avisa).
- Vale também em `Route.static`: `/assets/x.js` vem de `publico/x.djo.script`. Não vale em `Route.get`.
- Na página: `<script type="module" src="/app.js"></script>` (módulo, porque o script usa `await` no topo).

## .djo.script

A sintaxe é a da djo: `f`, `params[]`, `if{ cond[] }`, `for{ each[] }`, `while`, `until`, `match`, `promise`, chamadas `nome:arg:arg`, texto com crase. O compilador escreve o JS direto.

```
var total = 0

f somar
    params[n]
    total += n
    return total

on{
    params[el["#botao"], ev["click"], [e]]
    Dom.text:"#saida":(str:(somar:1))
}
```

**Diferenças em relação à djo do servidor**
- `==` vira `===`; `x == nil` vira `x == null`. O `+` e o `/` são os do JS (`div:a:b` faz a divisão inteira).
- Mapas e listas são objetos e arrays do JS. Os tipos dos `params` só documentam (exceto `Element`).
- `nome:args` chama uma função sua, um embutido (`len`, `str`, `range`...), um `Dom.x` e afins, ou qualquer função global do JS (`alert:"oi"`, `console.log:x`). `obj.metodo:args` chama um método. `new:Date:2020:1` faz `new Date(2020, 1)`; `await:(fetch:"/x")` espera uma promise do JS.
- **Async automático:** `Http.*` e `Time.sleep` esperam sozinhos (`await`). A função que os usa, e quem a chama, viram `async` sozinhas, mesmo declaradas depois. O código fica sequencial, como na djo.
- `promise{ } success{ [d] } error{ [e] } finally{ }` vira `try/catch/finally`. `reject:"codigo":"msg":dados` lança; `err["msg"]`, `err["code"]`, `err["data"]`.
- `until`, `match` e `pick[c ; a ; b]` viram `for`, `switch` e `?:`. `+=`, `-=`, `*=`, `/=` e `const` também valem.
- **`async:nome:args`** chama uma `f` sua **sem esperar** (a função segue em segundo plano e o resto do arquivo continua). Um erro dentro dela vai para o `console.error`. Serve para laços longos: `async:animar_titulo:20:4096`.
- Não há `include` entre scripts (cada arquivo é um módulo isolado).

**Eventos:** `on{ params[el[seletor ou elemento], ev["click"], [e]] corpo }`. Com seletor, vale para todos os elementos que casam.

### Namespaces do navegador

| Namespace | Funções |
|---|---|
| `Dom` | `get all text html value attr add_class remove_class toggle_class has_class show hide style focus create append remove on var` |
| `Http` | `get post put patch delete` → `{"ok", "status", "body"}` (um mapa como corpo vai como JSON) |
| `Json` | `encode decode` (`decode` dá `nil` se inválido) |
| `Time` | `sleep` (ms) `now every after frames stop debounce throttle` |
| `Store` | `get set del` no `localStorage`, guardando JSON |
| `Session` | `get set del` no `sessionStorage` |
| `Cookie` | `get set del`; `Cookie.set:"cor":v:{"days": 30, "path": "/"}` |
| `Page` | `go reload query path` |
| `State` | `get set watch unwatch computed persist touch flush` (veja Estado reativo) |
| `Anim` | `tween` (veja Tempo e animação) |
| `Color` | `hsl rgb to_rgb to_hex alpha add lighten darken mix contrast` (veja Cores) |

Para achar elementos há quatro formas:

```
Dom.get.id:"titulo"        // o elemento com esse id (erro se não existir)
Dom.get.class:"card"       // a lista de elementos com essa classe
Dom.get.element:"p"        // a lista de elementos com essa tag
Dom.get:"#menu > a"        // qualquer seletor CSS (o primeiro que casar)
```

As funções de `Dom` aceitam o seletor, o elemento ou uma lista (`Dom.on` e `Dom.all` agem em todos; as demais, no primeiro). Os seletores são strings CSS (`"#id"`, `".classe"`, `"tag"`). `Dom.text:"#x"` lê, `Dom.text:"#x":"novo"` escreve. O elemento pode ser o seletor ou o próprio elemento.

### Cores: `Color`

Funciona nos dois lados. No `.djo.script` roda no navegador; no `.djo.style` é calculado na compilação e já sai como valor de CSS. Os dois dão o mesmo resultado (as mesmas fórmulas, conferidas em 240 casos).

| Chamada | Devolve |
|---|---|
| `Color.hsl:120:80:45` (e `:0.5` de alfa) | `hsl(120, 80%, 45%)` / `hsla(...)` |
| `Color.rgb:26:115:232` (e alfa) | `rgb(26, 115, 232)` / `rgba(...)` |
| `Color.to_rgb:"#1a73e8"` | `rgb(26, 115, 232)` |
| `Color.to_hex:26:115:232` | `#1a73e8` |
| `Color.alpha:"#1a73e8":0.3` | `rgba(26, 115, 232, 0.3)` |
| `Color.add:"#999000":1` | `#999001` (soma ao número; dá a volta em `#ffffff`/`#000000`) |
| `Color.lighten:cor:10` / `Color.darken:cor:10` | muda a luminosidade em pontos percentuais (em HSL) |
| `Color.mix:a:b` / `Color.mix:a:b:25` | mistura; o terceiro valor é o peso de `a` em % (padrão 50) |
| `Color.contrast:cor` | `#000000` ou `#ffffff`, o que fica legível sobre essa cor |

As cores aceitam `#rgb` e `#rrggbb`. Nos dois lados, `lighten`, `darken`, `mix` e `add` devolvem `#rrggbb`.

```
// .djo.style
var marca = #1a73e8
rule{
    sel[".botao"]
    background-color:marca
    color:Color.contrast:marca
    rule{ sel["&:hover"] background-color:Color.darken:marca:8 }
}
```

No estilo, uma chamada de `Color.x:...` dentro dos argumentos de outra função precisa de parênteses: `(Color.lighten:cor:10)`.

### Tempo e animação

Os que recebem uma função recebem o **nome** de uma `f` sua (não há função anônima).

| Chamada | O que faz |
|---|---|
| `Time.every:ms:f` / `Time.after:ms:f` | repete a cada `ms` / chama uma vez depois de `ms` |
| `Time.frames:f` | chama `f(t)` a cada quadro da tela (`requestAnimationFrame`); devolve um id para o `Time.stop` |
| `Time.stop:id` | para `every`, `after` e `frames` |
| `Time.debounce:ms:f` | devolve uma função que só chama `f` depois de `ms` sem novas chamadas (campo de busca) |
| `Time.throttle:ms:f` | devolve uma função que chama `f` no máximo a cada `ms`: a primeira chamada passa na hora e a última é guardada para o fim da janela |
| `Anim.tween:de:ate:ms:f` | chama `f(valor)` a cada quadro, indo de `de` a `ate` em `ms`; o último valor é exatamente `ate` |

O `Anim.tween` espera sozinho, como o `Http`: a linha seguinte só roda quando a animação termina, então duas animações em sequência são só duas linhas. Para rodar uma sem esperar, ponha em uma `f` e chame com `async:`. O quinto argumento é a curva: `"linear"` (padrão), `"ease_in"`, `"ease_out"` ou `"ease_in_out"`; outro nome dá erro.

```
f pintar
    params[v]
    var caixa = Dom.get.id:"caixa"
    caixa.opacity:v

var buscar_devagar = Time.debounce:300:buscar   // chame buscar_devagar:texto no evento
Anim.tween:0:1:400:pintar:"ease_out"
```

### Estado reativo: `state` e `State`

`state nome = valor` declara um valor que avisa quando muda. Ler o nome lê o estado, e atribuir a ele (`=`, `+=`, `++`...) avisa quem observa. Escreva a declaração no topo do arquivo.

```
state count = 0
state user = {"name": "Ana"}

f clicar
    count += 1                  // avisa quem observa "count"
    user.name = "Davi"          // mexer num campo também avisa ("user")
    user.tags.push:"x"          // chamar um método de um state avisa
```

- O compilador reescreve as atribuições (`djo_State_set`), sem `Proxy`. Por isso um nome de `state` não pode ser reaproveitado por variável, parâmetro ou `for` no mesmo arquivo (erro de compilação), e não pode ser chamado como função.
- Vários valores mudados no mesmo instante geram **uma só** notificação, no fim do ciclo. Se o valor novo é igual ao antigo, não avisa. Em objetos e listas, mudar um campo ou chamar um método avisa sempre (`touch`).

| Chamada | O que faz |
|---|---|
| `State.get:"k"` / `State.set:"k":v` | acesso por nome (chave que você monta em tempo de execução) |
| `State.watch:"k":f` | chama a `f(novo, antigo)` quando `k` muda; devolve um id |
| `State.unwatch:id` | para de observar |
| `State.computed:"total":f` | valor derivado: a `f` lê outros states e o resultado se recalcula sozinho (as dependências são descobertas na leitura); só leitura |
| `State.persist:"k":"store"` | restaura `k` do `store`, `session` ou `cookie` e salva a cada mudança (a chave tem o mesmo nome; o cookie dura 1 ano) |
| `State.touch:"k"` | avisa mesmo sem mudar a referência |
| `State.flush` | entrega agora as notificações pendentes (útil em testes) |

Uma `f` que observa ou calcula recebe o nome, como no `Time.every`: não há função anônima. Atualizações em ciclo (um watcher que muda o que o dispara) param com erro depois de 100 rodadas.

Os `computed` encadeiam: se `dobro` lê `total`, que lê `price`, mudar `price` atualiza os dois.

### HTML reativo: `Dom.mount`

`Dom.mount:"#app":handlers` liga um trecho do HTML ao `state`. Quando o state muda, só o que depende dele é atualizado.

```html
<div id="app">
  <h1>Olá, {{nome}}!</h1>
  <input data-value="novo">
  <button data-on-click="add">Adicionar</button>
  <ul>
    <template data-for="t, i in todos" data-key="t.id">
      <li data-class="feito: t.ok"><input type="checkbox" data-checked="t.ok" data-on-change="marcar(t.id)">{{t.titulo}}</li>
    </template>
  </ul>
  <template data-if="todos.length > 0"><p>Tem coisa a fazer</p></template>
</div>
```

```djo
state nome = "mundo"
state todos = []
state novo = ""

f add
    push:todos:{"id": (len:todos) + 1, "titulo": novo, "ok": false}
    novo = ""

f marcar
    params[id, e]
    for
        each[t in todos]
        if
            cond[t.id == id]
            t.ok = not t.ok

Dom.mount:"#app":{"add": add, "marcar": marcar}
```

| Atributo | O que faz |
|---|---|
| `{{expr}}` | texto (e valores de atributos comuns) |
| `data-text`, `data-show` | texto e visibilidade |
| `data-value`, `data-checked` | duas vias: digitar muda o state (só nome de state) |
| `data-class="a: expr; b: expr"` | liga e desliga classes |
| `data-attr-X="expr"` | atributo X (`null`/`false` remove) |
| `data-on-EVENTO="nome"` ou `"nome(a, b)"` | chama o handler do mapa; o evento vai por último |
| `<template data-if="expr">` | cria e remove o conteúdo |
| `<template data-for="item, i in lista" data-key="item.id">` | lista; com `data-key` os nós são reaproveitados |

As expressões são um subconjunto seguro (sem `eval`): nomes de state, `.campo`, `[i]`, números, textos, `true/false/null`, `! - * / % + - < > <= >= == != && || ??` e `a ? b : c`. Sem chamadas de função: para calcular, use `State.computed`. `Dom.unmount:"#app"` desliga tudo.

`drop:lista:i` tira o item da posição `i` e o devolve; posição que não existe é erro. `drop:mapa:chave` tira a chave e devolve o valor (`nil` se não existia). Igual ao `drop` da linguagem.

`push`, `drop` e `del` sobre um `state`, e `item.campo = x` dentro de `for each[item in estado]`, avisam o state sozinhos.

### Structs e interfaces

`struct` funciona como na linguagem (`docs/02-structs.md`) e vira uma `class` do JavaScript:

```djo
struct Tarefa{
    id[Int]
    titulo[String]
    feita[Bool] = false

    f alternar
        self.feita = not self.feita
}

var t = Tarefa:1:"Estudar"      // new Tarefa(1, "Estudar")
var u = Tarefa:.:"sem id"       // '.' pede o valor padrão
t.alternar:
```

Funciona: campos com valor padrão e `nocall`, métodos com `self`, `sonof` com `super.metodo:`, composição (uma linha só com o nome de outra struct, que promove campos e métodos), `interface` e `is:valor:"Tipo"` (`Int`, `Float`, `String`, `Bool`, `Arr`, `Map`, `Nil`, `Any`, structs, pais e interfaces). Métodos que esperam algo (`Time.sleep`, `Http.get`) ficam `async`, e quem os chama ganha `await`.

O que **não** é checado: o tipo dos campos e dos parâmetros (`p.titulo = 10` não dá erro) e se um argumento cumpre uma interface. As structs são declaradas no topo do arquivo gerado, então podem ser usadas antes de aparecerem no código. Num `state`, `item.metodo:` e `item.campo = x` avisam o state como qualquer outra mudança por dentro.

Dados salvos com `State.persist` voltam como mapas simples. Para recuperar as instâncias (e os métodos), passe a struct: `State.persist:"tarefas":"store":Tarefa`. Structs incluídas dentro de outra não são reconstruídas nesse caminho.

### Componentes

Um componente é um `<template data-component="nome-com-hifen">`. O nome precisa ter hífen, como nos custom elements, e é usado como uma tag. As props chegam como texto (`titulo="Oi"`) ou como expressão (`data-prop-NOME="expressão"`), e `<slot>` recebe o que foi escrito dentro da tag.

```html
<template data-component="tarefa-item" data-props="tarefa">
  <li data-class="feita: tarefa.feita">
    <input type="checkbox" data-checked="tarefa.feita" data-on-change="marcar(tarefa.id)">
    {{tarefa.titulo}}
    <button data-on-click="emit('remover', tarefa.id)">x</button>
  </li>
</template>

<template data-component="aviso-caixa" data-props="tom = 'info', fechavel = false">
  <p class="aviso {{tom}}"><slot></slot></p>
</template>

<template data-for="t in tarefas" data-key="t.id">
  <tarefa-item data-prop-tarefa="t" data-on-remover="remover(t.id)"></tarefa-item>
</template>
<aviso-caixa tom="alerta">Nada por aqui, {{nome}}.</aviso-caixa>
```

**Props**

- `data-props="a, b = 10, c = 'x'"` declara as props. Quem tem `= valor` é opcional, e o valor padrão é uma expressão (pode usar states e props anteriores). Quem não tem é obrigatória.
- Com a declaração, `nome="texto"` vira prop. O texto aceita `{{expr}}` e se atualiza sozinho. Sem a declaração só `data-prop-NOME` funciona.
- Prop desconhecida (`data-prop-zzz` que o componente não declara) e prop obrigatória ausente geram um aviso no console.
- Se a expressão de uma prop resulta em `undefined`, vale o padrão.
- Quando o valor de uma prop muda, o componente se atualiza sozinho.

**Eventos: `emit`**

- Dentro do componente, `data-on-click="emit('remover', valor)"` dispara o evento `remover` na tag do componente, com `valor` em `ev.detail`.
- Quem usa o componente ouve com `data-on-remover="remover(t.id)"`. A expressão é avaliada no escopo de quem usa, então enxerga as variáveis do `data-for`. O evento chega como último argumento, como em qualquer handler (`ev.detail` tem o valor).
- Eventos nativos também funcionam na tag: `data-on-click="..."`.
- `emit` fora de um componente dá erro.

**Escopo e aparência**

- Dentro do componente valem as props e os states globais, mas **não** as variáveis do `data-for` de quem o usa (passe-as como prop). Os handlers (`data-on-*`) vêm do mesmo mapa do `Dom.mount`.
- O conteúdo do `<slot>` enxerga o escopo de quem usa o componente.
- A tag fica na página com `display: contents`, então o elemento de dentro (`<li>`, `<p>`) é que aparece. Para estilizar, use o elemento de dentro ou a própria tag. `data-show`, `data-class` e atributos com `{{ }}` na própria tag não são aplicados.
- O componente pode ser usado dentro de `data-for`, `data-if` e `data-route`, e até dentro dele mesmo (árvores).
- **Slots com nome:** `<slot name="titulo">` recebe os filhos com `slot="titulo"`; o `<slot>` sem nome recebe o resto. O que estiver dentro do `<slot>` no componente é o conteúdo reserva, usado quando nada é passado. Filho com `slot` que o componente não tem é descartado.

```html
<template data-component="cartao-x">
  <header><slot name="titulo">sem título</slot></header>
  <slot></slot>
  <footer><slot name="acoes"></slot></footer>
</template>
<cartao-x><h2 slot="titulo">Oi</h2>Corpo<button slot="acoes">Ok</button></cartao-x>
```

### Rotas: `Router`

Roteador por hash (`index.html#/user/7?aba=x`): não precisa de nada no servidor, e os links são `<a href="#/user/7">` comuns.

```djo
f ver_usuario
    params[p]
    print `usuario {p["id"]}`

f entrar
    params[caminho, p]
    if{
        cond[caminho == "/admin" and logado == false]
        return "/login"
    }
    return true

Router.add:"/user/:id":ver_usuario
Router.add:"/":nil
Router.add:"/login":nil
Router.add:"/admin":nil
Router.notfound:sumiu
Router.guard:entrar
Dom.mount:"#app"
Router.start:
```

| Chamada | O que faz |
|---|---|
| `Router.add:padrão:f` | registra a rota; `f` recebe o map dos parâmetros (ou `nil`). `:id` captura um trecho, `*` o resto. A primeira que casar vale. |
| `Router.notfound:f` | roda quando nenhuma rota casa; recebe o caminho |
| `Router.guard:f` | `f(caminho, params)` roda antes de cada navegação: `true` deixa passar, `false` cancela e volta, um texto (`"/login"`) redireciona. Pode esperar (async) |
| `Router.start:` | começa a ouvir a URL e resolve a atual. Chame **depois** do `Dom.mount` |
| `Router.go:"/user/7"`, `Router.back:` | navegam |
| `Router.path:`, `Router.params:`, `Router.query:` | leem a rota atual |

No HTML, a rota vira um state reativo: `$path`, `$route` (o padrão que casou, ou `*`), `$params` e `$query`. Dá para usar direto nas expressões e nas rotas declarativas:

```html
<a href="#/" data-class="ativo: $path == '/'">Início</a>
<template data-route="/user/:id"><h1>Usuário {{$params.id}} (aba {{$query.aba}})</h1></template>
<template data-route="*"><p>Não achei {{$path}}</p></template>
```

`<template data-route="/padrão">` registra a rota sozinho e mostra o conteúdo só quando ela casa; `data-route="*"` é o "não encontrado". Ainda não existe o modo sem `#` (history), que pede um fallback no servidor.

### Estilo direto em um `Element`

Um parâmetro `params[e[Element]]` (ou uma variável vinda de `Dom.get:`/`Dom.create:`) aceita propriedades de CSS como chamada:

```
f definir_cor_fundo
    params[e[Element], cor[String]]
    e.background.color:cor                       // background-color
    e.border.radius:"8px"                        // border-radius
    e.border:{"radius": "8px", "width": 1}       // border-radius e border-width
    e.border:1:"solid":cor                       // border: 1px solid <cor>
    e.width:100                                  // 100px (opacity, z-index, flex... não ganham px)
```

O que não é propriedade de CSS (`e.classList.add:"x"`, `e.focus:`) continua sendo método do JS.

### Cookies, storage e cores salvas

```
var cor = Store.get:"cor" ?? Cookie.get:"cor" ?? "#fafafa"
Dom.var:"--cor-fundo":cor                        // define a variável CSS na raiz
```

O `.djo.style` é compilado antes de qualquer visita e não enxerga o navegador. Para uma cor salva, o estilo usa a variável (`background-color:var(--cor-fundo)`) e o script a preenche.

## .djo.style

```
var cor = #1a73e8
var gap = 8px

f cartao
    params[bg, raio = 8px]
    background-color:bg
    border-radius:raio

rule{
    sel[".card", ".panel"]
    cartao:#fff
    padding:gap * 2:gap * 3
    width:100% - gap * 4                         // calc(100% - 32px)
    transition:opacity:0.2s:ease, color:0.2s
    rule{ sel["&:hover"] color:#fff:important }
    media{
        query["(max-width: 600px)"]
        padding:gap
    }
}
```

- **Propriedade:** `nome:valor:valor`. Os valores se separam por `:` (viram espaços) e os itens de uma lista por `,`. `important` no fim vira `!important`.
- **Seletores** ficam em `sel["..."]` (texto, qualquer seletor CSS). `rule` dentro de `rule` aninha: `&` é o seletor de fora; sem `&`, vira descendente. `sel[`.m-{n}`]` aceita crase.
- **Blocos:** `rule`, `media{ query[...] }`, `keyframes{ name["x"] rule{ sel["from"] ... } }`, `at{ head["@font-face"] ... }` e `import:"/outro.css"`.
- **Variáveis e contas** (na compilação): `var`, números com unidade (`8px * 2`, `gap / 2`), cores `#fff`, textos, listas e mapas (`tema["fundo"]`). Contas de unidades diferentes viram `calc(...)`.
- **Mixins:** `f nome{ params[a, b = 1px] ... }` e chamada `nome:arg:arg`. Declare antes de usar.
- **Controle:** `if/elif/else` com `cond[...]`, `for{ each[n in range:1:4] ... }`, `pick[c ; a ; b]`.
- **Funções do CSS** levam o `(` colado: `rgba(0, 0, 0, 0.5)`, `url("/a.png")`, `var(--cor)`, `calc(...)`. Embutidos do compilador (`nome:args`): `range len str join min max round floor ceil abs upper lower`.
- Texto entre aspas sai com aspas (`"Inter"`); palavra solta sai como está (`sans-serif`).
- Nomes com hífen valem (`font-size`, `--minha-var`). Para subtrair, ponha espaços: `a - b`; `-gap` é negativo.
- Propriedade solta fora de um `rule` é erro.

## Erros

Todo erro de compilação traz arquivo e linha (`app.djo.script: esperava o nome da variável, encontrei '='`). O `front.script:fonte:nome` e o `front.style:fonte:nome` devolvem `{"ok": true, "code": ...}` ou `{"ok": false, "erro": ..., "linha": n}`.

## O que ainda não existe

Source maps, `include` entre scripts, funções anônimas (passe o nome de uma `f`), `break`/`continue`, mixins declarados depois do uso no estilo, valores de propriedade em várias linhas. O booster mora em `boosters-oficiais/front`; os testes do compilador usam essa pasta (ou `DJO_FRONT_DIR`).
