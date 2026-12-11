package main

import "sync"

// const: constantes. O valor é fixo (literais, contas e outras constantes), é avaliado na primeira
// leitura (então a ordem dos arquivos do core/ não importa) e não se reatribui nem se altera por dentro.
// No core/ do projeto vale em todo o projeto; no booster, só nele; numa página, num script ou numa
// função, vale no bloco, como um var.

// constMu serializa a avaliação preguiçosa das constantes quando há promises simultâneos.
var constMu sync.Mutex

// constEntry guarda uma constante do core/ (do projeto ou de um booster) até ser lida pela primeira vez.
type constEntry struct {
	decl  *ConstStmt
	val   any
	state int // 0 = ainda não avaliada, 1 = avaliando (ciclo), 2 = pronta
}

// constImpure devolve a primeira parte da expressão que não é um valor fixo, e o motivo.
func constImpure(e Expr) (Expr, string) {
	switch x := e.(type) {
	case nil, *IntLit, *FloatLit, *StrLit, *BoolLit, *NilLit, *Ident:
		return nil, ""
	case *StrInterp:
		for _, p := range x.Parts {
			if bad, why := constImpure(p); bad != nil {
				return bad, why
			}
		}
	case *ArrayLit:
		for _, p := range x.Elems {
			if bad, why := constImpure(p); bad != nil {
				return bad, why
			}
		}
	case *MapLit:
		for i := range x.Keys {
			if bad, why := constImpure(x.Keys[i]); bad != nil {
				return bad, why
			}
			if bad, why := constImpure(x.Vals[i]); bad != nil {
				return bad, why
			}
		}
	case *Unary:
		return constImpure(x.X)
	case *Binary:
		if bad, why := constImpure(x.L); bad != nil {
			return bad, why
		}
		return constImpure(x.R)
	case *Logical:
		if bad, why := constImpure(x.L); bad != nil {
			return bad, why
		}
		return constImpure(x.R)
	case *Pick:
		for _, p := range []Expr{x.Cond, x.A, x.B} {
			if bad, why := constImpure(p); bad != nil {
				return bad, why
			}
		}
	case *Index:
		if bad, why := constImpure(x.X); bad != nil {
			return bad, why
		}
		return constImpure(x.Idx)
	case *Call:
		return e, "chama a função '" + x.Name + "'"
	case *MethodCall:
		return e, "chama o método '" + x.Name + "'"
	case *Input:
		return e, "usa 'input'"
	default:
		return e, "usa uma expressão que não é fixa"
	}
	return nil, ""
}

// constTable é a tabela de constantes visível agora: a do booster, se a execução está nele, ou a do projeto.
func (in *Interp) constTable() map[string]*constEntry {
	if in.cur != nil {
		return in.cur.consts
	}
	return in.consts
}

// hasConst diz se há uma constante do core/ com esse nome (sem avaliá-la).
func (in *Interp) hasConst(name string) bool {
	_, ok := in.constTable()[name]
	return ok
}

// lookupConst devolve o valor de uma constante do core/ (avalia na primeira vez, com detecção de ciclo).
func (in *Interp) lookupConst(name string) (any, bool) {
	e, ok := in.constTable()[name]
	if !ok {
		return nil, false
	}
	if in.conc != nil { // promises simultâneos dividem a tabela: uma avaliação por vez
		if in.constDepth == 0 {
			constMu.Lock()
			defer constMu.Unlock()
		}
		in.constDepth++
		defer func() { in.constDepth-- }()
	}
	switch e.state {
	case 2:
		return e.val, true
	case 1:
		failc(e.decl.Line, codeConstCycle, "a constante '%s' depende de si mesma (direta ou por outras constantes)", name)
	}
	e.state = 1
	defer func() {
		if e.state == 1 { // o cálculo falhou: não deixa a constante presa em "avaliando"
			e.state = 0
		}
	}()
	e.val = in.eval(e.decl.Init, newEnv(nil))
	e.state = 2
	return e.val, true
}

// addConst registra uma constante do core/ numa tabela; nome repetido ou igual ao de uma função é erro.
func (in *Interp) addConst(tab map[string]*constEntry, d *ConstStmt, funcs ...map[string]*FuncDecl) error {
	if _, dup := tab[d.Name]; dup {
		return &djoError{Line: d.Line, Code: codeConstDup, Msg: "a constante '" + d.Name + "' já existe"}
	}
	for _, f := range funcs {
		if _, isFn := f[d.Name]; isFn {
			return &djoError{Line: d.Line, Code: codeConstDup, Msg: "'" + d.Name + "' já é o nome de uma função"}
		}
	}
	tab[d.Name] = &constEntry{decl: d}
	return nil
}

// isConstName diz se o nome é uma constante agora: a do bloco mais próximo, ou a do core/ se nenhuma variável a esconde.
func (in *Interp) isConstName(name string, env *Env) bool {
	for c := env; c != nil; c = c.parent {
		if _, ok := c.vars.get(name); ok {
			return c.consts[name]
		}
	}
	return in.hasConst(name)
}

// checkConstRoot recusa escrever dentro de uma constante (lista[0] = x, mapa["a"] = x, obj.campo = x).
func (in *Interp) checkConstRoot(root Expr, env *Env, line int) {
	for {
		switch x := root.(type) {
		case *Ident:
			if in.isConstName(x.Name, env) {
				failc(line, codeConstAssign, "'%s' é uma constante e não pode ser alterada", x.Name)
			}
			return
		case *Index:
			root = x.X
		case *Member:
			root = x.X
		default:
			return
		}
	}
}

// checkNotShadow recusa um var, parâmetro ou constante com o nome de uma constante visível.
func (in *Interp) checkNotShadow(name string, line int) {
	if in.hasConst(name) {
		failc(line, codeConstShadow, "'%s' é uma constante; escolha outro nome para a variável", name)
	}
}

// constDeepCopy: lista, mapa e struct saem da constante como cópia, então ninguém a altera por referência.
func constRead(v any) any {
	switch v.(type) {
	case *Array, *Map:
		return deepCopy(v)
	}
	return v
}
