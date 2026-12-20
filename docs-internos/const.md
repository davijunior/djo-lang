# `const`: constantes (proposta, nada implementado)

Autor: Aurelion. Para o Davi decidir. Alvo: v0.13.0 (decidido pelo Davi). Base: homologation 4f2ae2c (v0.12.0).

## Problema (confirmado no código)
Não há como declarar um valor fixo. Quem precisa de um (a Lissandra, no booster ORM: `letras_validas`) escreve uma **função** só para devolver um texto, e a recria a cada chamada:

```
f letras_validas
    return "abcdefghijklmnopqrstuvwxyz_"
```

Fatos do código que limitam o desenho:
- O `core/` e os boosters **só declaram** `f`, `struct` e `interface`; código solto é erro (`core.go:47`, `boosters.go:413`). Então um `var` no `core/` **não existe**: hoje não há lugar para um valor global do projeto.
- Uma função enxerga as variáveis do **global da página** (`local := newEnv(in.global)`, `interp.go:657`), e um booster enxerga só as próprias funções, não o `core/` (`interp.go:574-587`). A constante precisa respeitar as duas regras.
- Lista e mapa são **por referência** (`Array{Items}`, `Map`): `const L = [1,2]` não seria constante de verdade se `L[0] = 9` valesse. O `promise` já tem um precedente: a variável "de fora" é lida como **cópia funda** e escrever nela é erro (`checkOuterRoot`, `outerLocked`).
- `lock` não é reservada; `enum` vai ser (decidido). `const` seguir `enum`.

## Proposta

### Sintaxe
```
const LIMITE = 100
const LETRAS = "abcdefghijklmnopqrstuvwxyz_"
const DIA = 24 * 60 * 60
const PAPEIS = ["admin", "editor", "leitor"]
const COR = {"ok": "verde", "erro": "vermelho"}
const TOTAL = LIMITE * 2          // pode usar const declarada antes ou depois
```
`const` é **palavra reservada** (como o `enum`). Quebra só quem chamou uma variável de `const`: o `djo check` e as NOTAS avisam. Maiúsculas são a convenção recomendada, **não obrigatória** (a `letras_validas` da Lissandra segue minúscula).

### Onde vale
1. **Página/script:** `const` no topo ou em qualquer bloco, como o `var`, só que sem reatribuição. Funções chamadas dali a enxergam como já enxergam os `var` do global.
2. **`core/`:** passa a aceitar `const` (junto de `f`, `struct`, `interface`). Vale **em todo o projeto**, sem `require`, como as funções do core.
3. **Booster:** `const` em `main.djo` e em `core/` do booster. **Privada ao booster** (o booster não enxerga o core do projeto e o projeto não enxerga as do booster). Exportar uma constante como `orm.NOME` fica fora da v0.13.
4. **Dentro de função:** vale, local, como um `var` sem reatribuição.

### Valor: só o que é conhecido sem executar nada
Aceito: literais, operadores, textos, **crase com interpolação de outra constante**, listas e mapas de literais, e outras constantes. **Proibido:** qualquer chamada de função (`Time.now:`, `Env.get:`, `Db.*`, `Http.*`, função do projeto, `input`). Erro `const_not_constant`. Quem precisa de valor dinâmico usa `var` ou uma função. Motivo: a constante é avaliada uma vez, sem efeito colateral, sem ordem de carga e sem depender de rede, banco ou ambiente.

### Ordem e ciclo
Avaliação **preguiçosa**, na primeira leitura, com detecção de ciclo (`const_cycle`): `const A = B` e `const B = A` dá erro com os dois nomes. Assim não importa a ordem dos arquivos do `core/` (que é alfabética).

### Imutabilidade
- Reatribuir (`LIMITE = 1`, `LIMITE++`) ou escrever dentro (`PAPEIS[0] = "x"`, `COR["a"] = 1`, `P.campo = 1`): **erro**, código `const_assign`, checado pela **raiz** do alvo, no mesmo ponto onde já se checa a variável de fora do `promise`.
- Funções que mudam o valor (`push` e semelhantes) sobre a constante: a leitura de lista ou mapa devolve uma **cópia funda**, então elas mexem na cópia e a constante nunca muda. Para o erro aparecer cedo no caso comum (`push:PAPEIS:"x"`), o `push` sobre o nome direto de uma constante também dá `const_assign`.
- Número, texto e booleano não precisam de cópia.

### Nomes
- Mesma constante declarada duas vezes no mesmo escopo, ou `const` com o nome de uma função, struct ou `var` do mesmo escopo: erro `const_duplicate`.
- **Sombra:** um `var` ou parâmetro local com o nome de uma constante visível é erro (`const_shadow`), para uma constante não mudar de sentido por causa de uma variável de mesmo nome. (Decisão 4 abaixo.)
- Leitura de nome inexistente continua `unknown_name` com o "quer dizer ...?"; as constantes entram na lista de nomes visíveis.

### Interação com o resto
- `promise`, `Job.run` e `djo spec`: a constante vive fora do ambiente de variáveis; enxergam o mesmo valor. Não há o problema de "variável de fora" do `promise`.
- Crase: `` `limite: {LIMITE}` `` funciona.
- `match`/`case[LIMITE]` funciona (o `case` avalia a expressão).
- REPL: `const X = 1` vale; **redeclarar** é permitido com aviso (decisão 7).
- `enum`: sem relação; fica na mesma versão.

## Códigos novos (estáveis)
`const_assign`, `const_not_constant`, `const_duplicate`, `const_shadow`, `const_cycle`.

## Plano e tamanho
Pequeno a médio.
- Lexer: `KwConst` (reservada); parser: `ConstStmt{Name, Init, Line}`; verificação "só valor constante" na análise.
- Interpretador: tabela de constantes por projeto e por booster (preguiçosa, com ciclo), `env` local para as de função; checagem de escrita pela raiz do alvo.
- `core.go` e `boosters.go`: aceitar `ConstStmt` ao lado de `f`/`struct`/`interface` (mensagens "só declara ..." atualizadas).
- Mensagens e "quer dizer ..." com as constantes; REPL; `errhelp.go`.
- Docs: `01-basico.md` (seção nova), `12-boosters.md`, `03`/`structs` se citarem o core; tabela de códigos de erro.
- Testes (~25): literal, expressão, lista/mapa (leitura e escrita recusada), crase, uso em função/`promise`/`Job.run`/spec, `core/` entre arquivos fora de ordem, ciclo, duplicada, sombra, chamada proibida, booster privado, `match`, perfis de build (sem tags novas, só stubs se a análise ficar em arquivo com tag), `-race`.
- Fora do núcleo (outros donos; só avisar): extensão do VS Code e linguist (realce de `const`); site/docs publicadas.

## Fora da proposta
Constante exportada de booster (`orm.NOME`), tipo declarado (`const N: Int = 1`), constante calculada com função, `enum` com valores. Reavaliar depois da 0.13, se pedirem.

## Decisões para o Davi
1. `const` como **palavra reservada** (recomendo sim, como o `enum`)?
2. Nome em maiúsculas obrigatório ou só convenção (recomendo **convenção**)?
3. Valor **sem chamadas de função** (recomendo sim; valor dinâmico fica com `var`/função)?
4. Variável local com o nome de uma constante: **erro** (`const_shadow`, recomendo) ou deixar sombrear?
5. Constante em booster **privada** nesta versão (recomendo sim) ou já exportável?
6. Lista/mapa constante: erro na escrita pela raiz **mais** cópia funda na leitura (recomendo), ou proibir lista/mapa em `const` na 0.13?
7. REPL pode **redeclarar** com aviso (recomendo), ou recusar como no arquivo?
8. Entra junto de `enum`, `djo check` e remoção do Db global na 0.13.0 (já decidido), e o `djo check` acusa `const` usado como nome de variável?
