package main

// Registro oficial dos códigos de erro estáveis (err["code"], Spec.try, Job.status e a saída do `djo check`).
//
// O contrato, a partir da v0.13:
//   - um código existente nunca muda de nome nem some; só se acrescentam códigos novos;
//   - o texto da mensagem pode melhorar a qualquer momento (confira o código, não o texto);
//   - erro da linguagem sem código próprio chega como "erro" (reservado, não pode ser usado em reject:);
//   - os códigos do reject: escolhidos pelo projeto são do projeto e não entram aqui.
//
// A lista abaixo é a fonte única: errcodes_test.go confere que todo código usado no código-fonte está nela,
// que cada um está documentado em docs/01-basico.md e que nenhum código do congelamento (testdata/errcodes-v0.13.txt) sumiu.

type errCodeInfo struct {
	Code string
	Area string // agrupamento na doc
	When string // quando acontece
}

// codeGeneric é o código dos erros da linguagem que não têm um código próprio.
const codeGeneric = "erro"

var errorCodes = []errCodeInfo{
	{codeReservedName, "linguagem", "palavra reservada (como `f`) usada de nome de variável"},
	{codeNestedCall, "linguagem", "`:` a mais; chamada usada como argumento sem parênteses"},
	{codeNamespaceValue, "linguagem", "namespace (como `Json`) usado como valor, em geral por falta de parênteses"},
	{codeInvalidEscape, "linguagem", "escape que não existe, como `\"\\r\"`"},
	{codeInterpUnclosed, "linguagem", "`{` sem `}` num texto com crase"},
	{codeInterpEmpty, "linguagem", "`{}` vazio num texto com crase"},
	{codeOpTypes, "linguagem", "operador com tipos que não combinam (`\"x\" * 5`, `lista + lista`)"},
	{codeArity, "linguagem", "número de argumentos errado"},
	{codeUnknownName, "linguagem", "variável, função ou struct inexistente (com \"quer dizer ...?\" quando há nome parecido)"},
	{codeUnknownMember, "linguagem", "função inexistente num namespace (`Json.decod`)"},
	{codeNilIndex, "linguagem", "`x[\"a\"]` com `x` nil (a mensagem diz qual expressão era nil)"},
	{codeBoosterFn, "linguagem", "função que o booster não expõe (a mensagem lista as que ele expõe)"},
	{codeTypeDup, "linguagem", "duas structs, interfaces, enums ou variantes com o mesmo nome"},
	{codeFuncDup, "linguagem", "duas funções soltas (`f`) com o mesmo nome no `core/`, no mesmo arquivo ou em arquivos diferentes"},
	{codeConstAssign, "const", "reatribuir ou alterar por dentro uma `const`"},
	{codeConstNotConst, "const", "`const` com chamada de função ou outro valor que não é fixo"},
	{codeConstDup, "const", "`const` repetida, com o nome de uma função, ou `var` com o nome de uma `const` do mesmo bloco"},
	{codeConstShadow, "const", "variável, parâmetro, variável de laço ou parâmetro de `success`/`error` com o nome de uma `const` do `core/`"},
	{codeConstCycle, "const", "`const` que depende de si mesma"},
	{codeAsyncNotFunc, "async", "`async:` sem o nome de uma função, ou com outra coisa no lugar do nome"},
	{codeAsyncUnknown, "async", "`async:nome` com um nome que não é função do projeto (nativa, de booster ou inexistente)"},
	{codeSQLNil, "banco", "`nil` escrito no texto do SQL (em SQL é `null`)"},
	{codeDBFirstArg, "banco", "o primeiro argumento de `Db.query` e afins é `nil` ou de um tipo que não é banco"},
	{codeDBGlobalGone, "banco", "o banco global foi removido (v0.13): `Db.open` solto, ou `Db.query:\"SELECT...\"` e afins com o SQL (ou nada) no lugar do banco; use `var db = Db.open:...` e passe o banco"},
	{codeDBStale, "banco", "valor de banco usado em outra execução da que o abriu"},
	{codeDBClosed, "banco", "valor de banco usado depois de `Db.close`"},
	{codeDBSameFile, "banco", "abrir um segundo banco do mesmo arquivo SQLite enquanto o primeiro tem uma transação aberta"},
	{codeDBJobArg, "banco", "banco passado como argumento de `Job.run` (abra o banco dentro do job)"},
	{codeLockArgs, "lock", "`key[...]` ou `wait[...]` do `lock` inválido"},
	{codeLockBusy, "lock", "não deu a vez no `wait` (numa página sem captura vira 503 com `Retry-After`)"},
	{codeLockReentrant, "lock", "pegar de novo, na mesma execução, a trava que ela já segura"},
	{codeLockInTx, "lock", "pegar a trava com `Db.begin` aberto"},
	{codeLockRevoked, "lock", "a trava foi retomada porque a execução passou do tempo"},
	{codeLimitArgs, "limit", "argumentos de `Limit.*` inválidos (chave, quantas, janela, cabeçalhos)"},
	{codeCryptoKeyMiss, "crypto", "falta `DJO_CRYPTO_KEY`"},
	{codeCryptoKeyBad, "crypto", "`DJO_CRYPTO_KEY` (ou a chave antiga) está malformada"},
	{codeCryptoInput, "crypto", "argumento que não é texto, formato desconhecido ou texto grande demais"},
	{codeCryptoSeal, "crypto", "`Crypto.seal` não conseguiu cifrar"},
	{codeCryptoOpen, "crypto", "`Crypto.open`: chave, contexto ou texto não batem (a mensagem não diz qual)"},
	{codeCryptoKeyUnk, "crypto", "`Crypto.open`: o texto foi cifrado com uma chave que não está mais configurada"},
	{codeSyntax, "check", "erro de sintaxe achado pelo `djo check`"},
	{codeCheckDbOpen, "check", "`Db.open` solto (banco global) achado pelo `djo check`"},
	{codeCheckDbCall, "check", "`Db.query`, `Db.exec`, `Db.one`, `Db.page`, `Db.begin`, `Db.commit` ou `Db.rollback` sem banco, achado pelo `djo check`"},
}

// errorCodeAreas é a ordem em que a doc apresenta as áreas.
var errorCodeAreas = []string{"linguagem", "const", "async", "banco", "lock", "limit", "crypto", "check"}
