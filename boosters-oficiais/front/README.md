# front

Booster da djo que deixa o front-end ser escrito em djo. Dois tipos de arquivo:

| Fonte | Vira | Servido em |
|---|---|---|
| `app.djo.script` | JavaScript (módulo ES) | `/app.js` |
| `app.djo.style` | CSS | `/app.css` |

```
djo booster add ./djo-front      # (ou do registro, quando publicado)
djo serve -dev                   # compila sob demanda, com cache
djo build                        # compila na hora de empacotar: o app leva app.js e app.css prontos
```

Sem o booster instalado esses arquivos são ignorados (e o fonte cru nunca é servido). Se já existe um `app.js` de verdade, ele vence no `serve` e o `build` recusa o conflito.
Na página: `<script type="module" src="/app.js"></script>` e `<link rel="stylesheet" href="/app.css">`.

O guia completo da sintaxe está em `docs/19-front.md` do repositório da djo.

## Estrutura

```
booster.json
main.djo          a API: front.script:fonte:nome e front.style:fonte:nome
core/lexer.djo    lexer único (modos script e style)
core/script.djo   .djo.script -> JS (um passo: o parser já escreve o JS)
core/style.djo    .djo.style -> CSS (avalia variáveis, mixins, if e for na compilação)
core/runtime.djo  os helpers JS (só os usados entram no arquivo gerado)
core/entrada.djo  transforma erro de compilação em {"ok": false, "erro", "linha"}
```

Os specs ficam no repositório da djo (`boosters-oficiais-specs/front`), porque um booster só aceita `main.djo` e `core/` como `.djo`.
