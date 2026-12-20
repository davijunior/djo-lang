# Ideias para depois da 1.0 (RASCUNHO local, nunca no git)

Decididas pelo Davi em 2026-12-10: nada disto entra na v0.13 nem na 1.0.0. Todas são acréscimos de sintaxe ou de funções, sem quebrar o que existe.

1. **Valor padrão em parâmetro de função e método:** `params[a, b = 10]`; `s:1` vale `s:1:10`. Hoje é erro de sintaxe, e chamar com menos argumentos dá `wrong_arity`. Começar por aqui. Atenção: `djo check`, reflexão (`Carro.methods` dizer qual parâmetro tem padrão), front (`.djo.script`) e `async:f:args`.
2. **Parâmetro variádico:** `params[a, *resto]`, junta o excedente numa lista. Hoje se passa uma lista ou um mapa de opções como um argumento só.
3. **Lambda / função anônima.** Traz closure, que interage com `const`, `promise`, `async` e `-async-max` (cópia ou original das variáveis capturadas).
4. **`Arr.map` / `filter` / `reduce` por NOME de `f`** (como o `async` já faz), sem closure. Pode vir antes do lambda.
5. **`access_denied` como código da linguagem** ("conteúdo bloqueado para esse tipo de acesso"): vale só onde existir um recurso que o dispare (página ou ação, não campo do `/ask`, que trata o negado como inexistente de propósito). Falta o caso concreto (`/ask`, página restrita ou ação do Hub); se for da linguagem, na página sem captura vira 403.
6. **Reflexão dos tipos embutidos** (`Arr.methods` etc.): decidido deixar como está; se um dia entrar, gerar do registro de builtins com teste que quebra se faltar um.
7. **`const` local escondida** por variável de laço num bloco interno (hoje a checagem vale só para a `const` do `core/`).
8. **Sobrecarga de métodos e de operadores:** não planejada; a djo prefere nome único e `operator_types` claro. Registrada só para não esquecer a discussão.
9. **Método estático (`static f`) em struct**, chamado por `Pessoa.falar:"ola"` sem instanciar. Só acréscimo; colide com os nomes reservados `fields`, `methods` e `variants`. Preferido a "arquivo do core vira espaço de nomes", que seria breaking se virasse padrão (decisão do Davi em 2026-12-10: por ora vale a convenção de um arquivo por struct, sem mudar a linguagem).
10. **`function_duplicate`** (f solta repetida no core/, ou página que repete uma do core/): hoje a última vale em silêncio, pela ordem alfabética do caminho. Proposto para a v0.13, AINDA SEM DECISÃO do Davi; breaking para quem sobrepõe de propósito.
