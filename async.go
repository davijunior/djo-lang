package main

// async:f:args é o atalho de promise{ return f:args }: começa a função agora, devolve um handle e é
// esperado no primeiro uso ou no fim da função que o criou. Tem as mesmas regras do promise (cópia
// dos valores de fora, sem escrever neles, o erro sobe na espera). Palavra contextual: uma função do
// projeto chamada async continua valendo. Só aceita função do projeto (ou do próprio booster).

// asyncPromise monta o promise equivalente a uma chamada async:f:args; ok é falso se não é um async.
func (in *Interp) asyncPromise(n *Call) (*PromiseExpr, bool) {
	if n.Name != "async" {
		return nil, false
	}
	if in.cur != nil {
		if _, own := in.cur.funcs["async"]; own {
			return nil, false
		}
		if _, own := in.cur.priv["async"]; own {
			return nil, false
		}
	} else if _, own := in.funcs["async"]; own {
		return nil, false
	}
	if len(n.Args) == 0 {
		failc(n.Line, codeAsyncNotFunc, "async precisa do nome de uma função sua: async:buscar:empresa")
	}
	id, isName := n.Args[0].(*Ident)
	if !isName {
		failc(n.Line, codeAsyncNotFunc, "o primeiro argumento de async é o nome de uma função sua (async:buscar:empresa); para outra coisa use promise{ }")
	}
	known := false
	if in.cur != nil {
		_, a := in.cur.funcs[id.Name]
		_, b := in.cur.priv[id.Name]
		known = a || b
	} else {
		_, known = in.funcs[id.Name]
	}
	if !known {
		failc(n.Line, codeAsyncUnknown, "async só chama funções do projeto, e '%s' não é uma delas (nativas e funções de booster ficam de fora; para elas use promise{ })", id.Name)
	}
	call := &Call{Name: id.Name, Args: n.Args[1:], Line: n.Line}
	return &PromiseExpr{Body: []Stmt{&ReturnStmt{Value: call}}, Line: n.Line}, true
}
