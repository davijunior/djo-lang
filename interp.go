package main

import (
	"bufio"
	"fmt"
	"html"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type Env struct {
	vars   varTable
	locked map[string]string // variável -> tipo travado (vem de params tipados)
	consts map[string]bool   // nomes declarados com const neste bloco
	parent *Env
	// promise: uma visão "de fora". Lê (e guarda uma cópia funda) as variáveis de src;
	// escrever nelas é erro (o promise devolve o resultado só pelo return).
	outer bool
	src   *Env
}

func newEnv(parent *Env) *Env {
	// locked nasce nulo: só params tipados e arr/map o usam (ler de um mapa nulo é válido).
	return &Env{parent: parent}
}

// varTable guarda as variáveis de um escopo. Escopos têm poucas variáveis, então uma lista
// com busca linear (sem cálculo de hash, sem alocar mapa) é mais barata que um mapa; passando
// de varTableMax nomes (páginas e scripts grandes) a tabela vira um mapa.
type varTable struct {
	list []varEntry
	m    map[string]any
}

type varEntry struct {
	name string
	val  any
}

const varTableMax = 12

func (t *varTable) get(name string) (any, bool) {
	if t.m != nil {
		v, ok := t.m[name]
		return v, ok
	}
	for i := range t.list {
		if t.list[i].name == name {
			return t.list[i].val, true
		}
	}
	return nil, false
}

func (t *varTable) set(name string, v any) {
	if t.m != nil {
		t.m[name] = v
		return
	}
	for i := range t.list {
		if t.list[i].name == name {
			t.list[i].val = v
			return
		}
	}
	if len(t.list) >= varTableMax {
		t.m = make(map[string]any, 2*varTableMax)
		for _, e := range t.list {
			t.m[e.name] = e.val
		}
		t.m[name] = v
		t.list = nil
		return
	}
	if t.list == nil {
		t.list = make([]varEntry, 0, 3) // uma alocação só para escopos pequenos
	}
	t.list = append(t.list, varEntry{name, v})
}

// each percorre as variáveis (a ordem não é garantida quando a tabela virou mapa).
func (t *varTable) each(f func(string, any)) {
	if t.m != nil {
		for k, v := range t.m {
			f(k, v)
		}
		return
	}
	for _, e := range t.list {
		f(e.name, e.val)
	}
}

// set grava uma variável neste escopo (o mapa só nasce na primeira gravação:
// a maioria dos blocos if e dos corpos de laço não declara nada).
func (e *Env) set(name string, v any) {
	e.vars.set(name, v)
}

// lock trava o tipo de uma variável deste escopo (cria o mapa na primeira vez).
func (e *Env) lock(name, typ string) {
	if e.locked == nil {
		e.locked = map[string]string{}
	}
	e.locked[name] = typ
}

func (e *Env) get(name string) (any, bool) {
	for c := e; c != nil; c = c.parent {
		if v, ok := c.vars.get(name); ok {
			return v, true
		}
		if c.src != nil {
			if v, ok := c.src.get(name); ok {
				v = deepCopy(v)
				c.set(name, v)
				return v, true
			}
		}
	}
	return nil, false
}

// isOuter diz se o nome resolve para uma variável de fora de um promise.
func (e *Env) isOuter(name string) bool {
	for c := e; c != nil; c = c.parent {
		if _, ok := c.vars.get(name); ok {
			return c.outer
		}
		if c.src != nil {
			if _, ok := c.src.get(name); ok {
				return true
			}
		}
	}
	return false
}

type assignResult int

const (
	assigned assignResult = iota
	notFound
	typeLocked
	outerLocked // variável de fora de um promise
	constLocked // constante: não se reatribui
)

// assign respeita o tipo travado; devolve o tipo exigido quando recusa.
func (e *Env) assign(name string, v any) (assignResult, string) {
	for c := e; c != nil; c = c.parent {
		if _, ok := c.vars.get(name); !ok && c.src != nil {
			if _, ok := c.src.get(name); ok {
				return outerLocked, ""
			}
		}
		if _, ok := c.vars.get(name); ok {
			if c.outer {
				return outerLocked, ""
			}
			if c.consts[name] {
				return constLocked, ""
			}
			if typ, ok := c.locked[name]; ok {
				cv, ok := coerce(typ, v)
				if !ok {
					return typeLocked, typ
				}
				v = cv
			}
			c.set(name, v)
			return assigned, ""
		}
	}
	return notFound, ""
}

// Valores: int64, float64, string, bool, nil e *Array.
type Interp struct {
	out        io.Writer
	stdin      *bufio.Reader
	global     *Env
	funcs      map[string]*FuncDecl
	consts     map[string]*constEntry // constantes do core/ do projeto
	structs    map[string]*StructDecl
	interfaces map[string]*InterfaceDecl
	depth      int
	root       string // pasta do site: base do include
	webState
	serial          serialState
	served          bool                // páginas servidas não alcançam endereços internos
	outCalls        int                 // chamadas externas feitas nesta página
	locks           []*lockHold         // travas (lock{}) que esta execução segura agora
	limiter         *limiter            // o djo spec: contadores de Limit próprios (nil: os do processo)
	httpMock        *httpMockSet        // o djo spec: respostas de Http simuladas (nil fora do spec)
	outWaited       time.Duration       // tempo já esperado em chamadas externas nesta página
	slept           int64               // ms de Time.sleep nesta página (servidor)
	wrote           int                 // bytes gravados por File.* nesta página (servidor)
	steps, maxSteps int                 // maxSteps>0 limita a execução (servidor)
	Echo            bool                // REPL: mostra o valor de expressões soltas
	dbList          []*dbHandle         // todos os bancos abertos por esta execução
	ask             *askConfig          // só enquanto o ask.djo é lido
	boosters        map[string]*booster // boosters/ do projeto, pelo nome
	dbRoot          string              // pasta dos bancos SQLite (vazio: a pasta do site); o djo spec usa uma temporária
	deadline        time.Time           // limite de tempo da execução (o djo spec); zero = sem limite
	spec            *specCtx            // só existe sob "djo spec"
	outerLine       int                 // linha, no código do projeto, da última chamada a um booster
	pStructs        map[string]*StructDecl
	pIfaces         map[string]*InterfaceDecl
	cur             *booster           // booster em execução (nil: core ou página)
	job             *jobHost           // Job.run: onde enfileirar (nil fora do servidor e do djo spec)
	sleepMax        int64              // >0: limite de Time.sleep em ms por execução (jobs)
	outMax          int                // >0: limite de chamadas externas por execução (jobs)
	schedLoad       *[]*schedDef       // só enquanto o agenda.djo é lido
	mail            *mailHost          // o que fazer com Mail.send numa página servida (nil: enviar de verdade)
	promOuter       map[*dbHandle]bool // bancos com Db.begin aberto fora do promise em execução
	prom            int                // >0: dentro de um promise (não altera a resposta nem a sessão)
	conc            *concGate          // promises simultâneos desta página (nil: sempre em sequência)
	constDepth      int                // avaliação de constante em andamento (serializa com constMu)
	pend            []*promiseHandle   // promises começados e ainda não entregues (fim da função/página)
}

const maxDepth = 2000

func NewInterp(out io.Writer) *Interp {
	return &Interp{out: out, stdin: bufio.NewReader(os.Stdin), root: ".", global: newEnv(nil), funcs: map[string]*FuncDecl{}, consts: map[string]*constEntry{}, structs: map[string]*StructDecl{}, interfaces: map[string]*InterfaceDecl{}}
}

func (in *Interp) Run(prog []Stmt) (err error) {
	defer in.closeTx() // transação esquecida aberta é desfeita
	defer in.closeSerials()
	defer in.reapConc()
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(haltSignal); ok {
				return // redirect: encerra a página sem erro
			}
			if de, ok := r.(*djoError); ok {
				err = de
				return
			}
			panic(r)
		}
	}()
	in.depth = 0
	in.execBlock(prog, in.global)
	in.awaitPending(0)
	return nil
}

func (in *Interp) execBlock(stmts []Stmt, env *Env) (any, bool) {
	for _, s := range stmts { // funções valem antes da declaração
		switch d := s.(type) {
		case *FuncDecl:
			in.funcs[d.Name] = d
		case *StructDecl:
			in.declare(d.Name, d.Line, d, nil)
		case *InterfaceDecl:
			in.declare(d.Name, d.Line, nil, d)
		}
	}
	for _, s := range stmts {
		if v, returned := in.exec(s, env); returned {
			return v, true
		}
	}
	return nil, false
}

// matchCase diz se o valor do match casa com um item do case. Quando o valor é um
// objeto e o item é o nome de uma struct ou variante (Circulo), casa pelo tipo.
func (in *Interp) matchCase(v any, cv Expr, env *Env) bool {
	if inst, ok := v.(*Instance); ok {
		if id, ok := cv.(*Ident); ok {
			if _, shadowed := env.get(id.Name); !shadowed {
				if sd, found := in.structs[id.Name]; found {
					return isA(inst.Def, sd.Name)
				}
			}
		}
	}
	return equal(v, in.eval(cv, env))
}

func (in *Interp) tick() {
	in.steps++
	if in.conc != nil && in.prom > 0 && in.conc.cancel.Load() {
		failFatal(0, "a execução terminou antes deste promise; ele foi cancelado")
	}
	if len(in.locks) > 0 {
		in.lockCheck()
	}
	if in.maxSteps > 0 && in.steps > in.maxSteps {
		if in.spec != nil {
			failFatal(0, "o spec passou do limite de passos (um laço sem fim?) e foi interrompido")
		}
		if in.job != nil && in.job.inJob {
			failFatal(0, "o job passou do limite de passos e foi interrompido")
		}
		failFatal(0, "a página demorou demais e foi interrompida (limite de passos)")
	}
	if in.steps&0x3ff == 0 && !in.deadline.IsZero() && time.Now().After(in.deadline) {
		if in.job != nil && in.job.inJob && in.spec == nil {
			failFatal(0, "o job passou do tempo limite (timeout) e foi interrompido")
		}
		failFatal(0, "o spec demorou demais e foi interrompido (limite de tempo)")
	}
}

func (in *Interp) exec(s Stmt, env *Env) (any, bool) {
	in.tick()
	switch n := s.(type) {
	case *FuncDecl, *StructDecl, *InterfaceDecl:
		// já registradas em execBlock
	case *ConstStmt:
		if _, dup := env.vars.get(n.Name); dup && !in.Echo {
			failc(n.Line, codeConstDup, "'%s' já foi declarado neste bloco", n.Name)
		}
		in.checkNotShadow(n.Name, n.Line)
		v := in.eval(n.Init, env)
		env.set(n.Name, v)
		delete(env.locked, n.Name)
		if env.consts == nil {
			env.consts = map[string]bool{}
		}
		env.consts[n.Name] = true
	case *VarStmt:
		in.checkNotShadow(n.Name, n.Line)
		if env.consts[n.Name] && !in.Echo {
			failc(n.Line, codeConstDup, "'%s' já é uma constante neste bloco", n.Name)
		}
		v := in.evalValue(n.Init, env)
		if n.IsArr {
			if _, ok := v.(*Array); !ok {
				fail(n.Line, "'arr %s' precisa receber uma lista, mas recebeu %s", n.Name, typeName(v))
			}
			env.lock(n.Name, "Arr")
		}
		if n.IsMap {
			if _, ok := v.(*Map); !ok {
				fail(n.Line, "'map %s' precisa receber um mapa, mas recebeu %s", n.Name, typeName(v))
			}
			env.lock(n.Name, "Map")
		}
		env.set(n.Name, v)
		delete(env.consts, n.Name)
	case *AssignStmt:
		v := in.evalValue(n.Value, env)
		if n.Member != nil {
			in.checkConstRoot(n.Member.X, env, n.Line)
			in.checkOuterRoot(n.Member.X, env, n.Line)
			in.setField(n.Member, v, env)
			break
		}
		if n.Target != nil {
			in.checkConstRoot(n.Target.X, env, n.Line)
			in.checkOuterRoot(n.Target.X, env, n.Line)
			if m, ok := in.eval(n.Target.X, env).(*Map); ok {
				m.set(mapKey(in.eval(n.Target.Idx, env), n.Line), v)
				break
			}
			arr, i := in.indexTarget(n.Target, env)
			arr.Items[i] = v
			break
		}
		switch res, typ := env.assign(n.Name, v); res {
		case notFound:
			fail(n.Line, "variável '%s' não existe; declare com 'var %s = ...'", n.Name, n.Name)
		case typeLocked:
			fail(n.Line, "'%s' é %s e não pode receber %s", n.Name, typ, typeName(v))
		case outerLocked:
			fail(n.Line, outerMsg, n.Name)
		case constLocked:
			failc(n.Line, codeConstAssign, "'%s' é uma constante e não pode receber outro valor", n.Name)
		}
	case *IncStmt:
		if n.Member != nil {
			cur := in.eval(n.Member, env)
			switch x := cur.(type) {
			case int64:
				in.setField(n.Member, x+n.Delta, env)
			case float64:
				in.setField(n.Member, x+float64(n.Delta), env)
			default:
				fail(n.Line, "'++' e '--' só funcionam com número, e '%s' é %s", n.Member.Name, typeName(cur))
			}
			break
		}
		cur, ok := env.get(n.Name)
		if !ok {
			fail(n.Line, "variável '%s' não existe", n.Name)
		}
		var nv any
		switch x := cur.(type) {
		case int64:
			nv = x + n.Delta
		case float64:
			nv = x + float64(n.Delta)
		default:
			fail(n.Line, "'++' e '--' só funcionam com número, e '%s' é %s", n.Name, typeName(cur))
		}
		if res, typ := env.assign(n.Name, nv); res == typeLocked {
			fail(n.Line, "'%s' é %s e não pode receber %s", n.Name, typ, typeName(nv))
		} else if res == outerLocked {
			fail(n.Line, outerMsg, n.Name)
		} else if res == constLocked {
			failc(n.Line, codeConstAssign, "'%s' é uma constante e não pode ser alterada", n.Name)
		}
	case *LockStmt:
		if v, returned := in.execLock(n, env); returned {
			return v, true
		}
	case *WhileStmt:
		loop := newEnv(env)
		for _, s := range n.Init {
			in.exec(s, loop)
		}
		for {
			in.tick()
			if !in.condition(n.Cond, loop, n.Line, "while") {
				break
			}
			if v, returned := in.execBlock(n.Body, newEnv(loop)); returned {
				return v, true
			}
		}
	case *ForStmt:
		var rows [][2]any // [chave ou posição, valor]
		coll := in.eval(n.Iter, env)
		switch c := coll.(type) {
		case *Array:
			for i, v := range c.Items {
				rows = append(rows, [2]any{int64(i), v})
			}
		case *Map:
			for i, k := range c.Keys {
				rows = append(rows, [2]any{k, c.Vals[i]})
			}
		case string:
			for i, r := range []rune(c) {
				rows = append(rows, [2]any{int64(i), string(r)})
			}
		default:
			fail(n.Line, "o for percorre Arr, Map ou String, mas isso é %s", typeName(c))
		}
		_, isMap := coll.(*Map)
		for _, name := range n.Vars {
			in.checkNotShadow(name, n.Line)
		}
		for _, row := range rows {
			in.tick()
			loop := newEnv(env)
			switch {
			case len(n.Vars) == 2:
				loop.set(n.Vars[0], row[0])
				loop.set(n.Vars[1], row[1])
			case isMap:
				loop.set(n.Vars[0], row[0]) // um nome só em mapa: as chaves
			default:
				loop.set(n.Vars[0], row[1])
			}
			if v, returned := in.execBlock(n.Body, loop); returned {
				return v, true
			}
		}
	case *UntilStmt:
		loop := newEnv(env)
		if a, ok := n.Init.(*AssignStmt); ok && a.Target == nil {
			in.checkNotShadow(a.Name, a.Line)
			loop.set(a.Name, in.eval(a.Value, loop)) // 'i=0' declara i no laço
		} else {
			in.exec(n.Init, loop)
		}
		for !in.condition(n.Cond, loop, n.Line, "until") {
			in.tick()
			if v, returned := in.execBlock(n.Body, newEnv(loop)); returned {
				return v, true
			}
			in.exec(n.Step, loop)
		}
	case *IfStmt:
		for _, br := range n.Branches {
			if in.condition(br.Cond, env, n.Line, "if") {
				return in.execBlock(br.Body, newEnv(env))
			}
		}
		if n.HasElse {
			return in.execBlock(n.Else, newEnv(env))
		}
	case *MatchStmt:
		v := in.eval(n.Val, env)
		for _, c := range n.Cases {
			for _, cv := range c.Vals {
				if in.matchCase(v, cv, env) {
					return in.execBlock(c.Body, newEnv(env))
				}
			}
		}
		if n.HasElse {
			return in.execBlock(n.Else, newEnv(env))
		}
	case *EchoStmt:
		var out string
		if v := in.eval(n.Value, env); v != nil {
			out = format(v)
		}
		if !n.Raw {
			out = html.EscapeString(out)
		}
		io.WriteString(in.out, out)
	case *PrintStmt:
		fmt.Fprintln(in.out, format(in.eval(n.Value, env)))
	case *ReturnStmt:
		if n.Value == nil {
			return nil, true
		}
		return in.eval(n.Value, env), true
	case *ExprStmt:
		if pe, ok := n.X.(*PromiseExpr); ok { // instrução: roda agora, entrega no fim da função
			in.runStmtPromise(pe, env)
			break
		}
		if c, ok := n.X.(*Call); ok {
			if pe, isAsync := in.asyncPromise(c); isAsync { // async:f:x como instrução: roda agora, entrega no fim da função
				in.runStmtPromise(pe, env)
				break
			}
		}
		v := in.eval(n.X, env)
		if c, ok := n.X.(*MethodCall); ok && c.Name == "open" { // Db.open solto: o jeito antigo (banco padrão)
			if id, ok := c.X.(*Ident); ok && id.Name == "Db" {
				v = in.legacyOpen(v, c.Line)
			}
		}
		if in.Echo && in.depth == 0 && v != nil {
			fmt.Fprintln(in.out, format(v))
		}
	}
	return nil, false
}

func (in *Interp) condition(c Expr, env *Env, line int, what string) bool {
	v := in.eval(c, env)
	b, ok := v.(bool)
	if !ok {
		fail(line, "a condição do %s precisa ser Bool, mas é %s", what, typeName(v))
	}
	return b
}

func (in *Interp) boolean(v any, line int, op string) bool {
	b, ok := v.(bool)
	if !ok {
		fail(line, "'%s' precisa de Bool, mas recebeu %s", op, typeName(v))
	}
	return b
}

// indexTarget valida lista[i] para escrita.
func (in *Interp) indexTarget(t *Index, env *Env) (*Array, int) {
	arr, ok := in.eval(t.X, env).(*Array)
	if !ok {
		fail(t.Line, "só dá para atribuir por índice em uma lista (arr)")
	}
	return arr, in.checkIndex(in.eval(t.Idx, env), len(arr.Items), t.Line)
}

func (in *Interp) checkIndex(v any, n int, line int) int {
	i, ok := v.(int64)
	if !ok {
		fail(line, "o índice precisa ser Int, mas é %s", typeName(v))
	}
	if i < 0 || i >= int64(n) {
		fail(line, "índice %d fora da lista (tamanho %d)", i, n)
	}
	return int(i)
}

// readLine lê uma linha da entrada; ok=false no fim da entrada.
func (in *Interp) readLine() (string, bool) {
	line, err := in.stdin.ReadString('\n')
	if err != nil && line == "" {
		return "", false
	}
	return strings.TrimRight(line, "\r\n"), true
}

func (in *Interp) eval(e Expr, env *Env) any {
	switch n := e.(type) {
	case *IntLit:
		return n.Val
	case *FloatLit:
		return n.Val
	case *StrLit:
		return n.Val
	case *StrInterp:
		var sb strings.Builder
		for _, part := range n.Parts {
			v := in.eval(part, env)
			if str, ok := v.(string); ok {
				sb.WriteString(str)
			} else {
				sb.WriteString(format(v))
			}
		}
		return sb.String()
	case *BoolLit:
		return n.Val
	case *NilLit:
		return nil
	case *Ident:
		v, ok := env.get(n.Name)
		if ok {
			switch v.(type) {
			case *Array, *Map:
				if in.isConstName(n.Name, env) {
					v = deepCopy(v) // a constante nunca sai por referência
				}
			}
		}
		if !ok {
			if cv, isC := in.lookupConst(n.Name); isC {
				return constRead(cv)
			}
			if _, isFn := in.funcs[n.Name]; isFn {
				fail(n.Line, "'%s' é uma função; para chamar use '%s:'", n.Name, n.Name)
			}
			if _, isNS := natives[n.Name]; isNS {
				failc(n.Line, codeNamespaceValue, "'%s' é um namespace, não um valor: chame uma função dele (%s.nome:...). Se isto estava dentro de outra chamada, ponha-a entre parênteses: Http.json:(Json.decode:x)", n.Name, n.Name)
			}
			failc(n.Line, codeUnknownName, "variável '%s' não existe%s", n.Name, didYouMean(n.Name, in.visibleNames(env)))
		}
		if h, isP := v.(*promiseHandle); isP {
			return in.await(h)
		}
		return v
	case *PromiseExpr:
		return in.await(in.startPromise(n, env))
	case *Logical:
		if n.Op == Coalesce {
			if l := in.eval(n.L, env); l != nil {
				return l
			}
			return in.eval(n.R, env)
		}
		word := map[Kind]string{KwAnd: "and", KwOr: "or"}[n.Op]
		lb := in.boolean(in.eval(n.L, env), n.Line, word)
		if (n.Op == KwAnd && !lb) || (n.Op == KwOr && lb) {
			return lb // curto-circuito
		}
		return in.boolean(in.eval(n.R, env), n.Line, word)
	case *Pick:
		if in.condition(n.Cond, env, n.Line, "pick") {
			return in.eval(n.A, env)
		}
		return in.eval(n.B, env)
	case *Unary:
		if n.Op == KwNot {
			return !in.boolean(in.eval(n.X, env), n.Line, "not")
		}
		switch v := in.eval(n.X, env).(type) {
		case int64:
			return -v
		case float64:
			return -v
		default:
			fail(n.Line, "não dá para negar %s", typeName(v))
		}
	case *ArrayLit:
		arr := &Array{}
		for _, el := range n.Elems {
			arr.Items = append(arr.Items, in.eval(el, env))
		}
		return arr
	case *MapLit:
		m := newMap()
		for i := range n.Keys {
			k := mapKey(in.eval(n.Keys[i], env), n.Line)
			m.set(k, in.eval(n.Vals[i], env))
		}
		return m
	case *Member:
		return in.member(n, env)
	case *MethodCall:
		return in.methodCall(n, env)
	case *ValLit:
		return n.V
	case *Placeholder:
		fail(n.Line, "o '.' (valor padrão) só vale ao criar uma struct, como em Post:.:\"texto\"")
	case *Index:
		base := in.eval(n.X, env)
		idx := in.eval(n.Idx, env)
		switch b := base.(type) {
		case *Map:
			v, _ := b.get(mapKey(idx, n.Line))
			return v
		case *Array:
			return b.Items[in.checkIndex(idx, len(b.Items), n.Line)]
		case string:
			rs := []rune(b)
			return string(rs[in.checkIndex(idx, len(rs), n.Line)])
		}
		if base == nil {
			if d := exprDesc(n.X); d != "" {
				failc(n.Line, codeNilIndex, "só dá para usar [ ] em Arr, Map ou String, mas %s é nil (a chave existe? o Db.one achou a linha?)", d)
			}
		}
		failc(n.Line, codeNilIndex, "só dá para usar [ ] em Arr, Map ou String, e isso é %s", typeName(base))
	case *Input:
		if n.Prompt != nil {
			fmt.Fprint(in.out, in.eval(n.Prompt, env))
		}
		line, _ := in.readLine()
		return line
	case *Binary:
		return in.binary(n, env)
	case *Call:
		return in.call(n, env)
	}
	panic(fmt.Sprintf("expressão desconhecida: %T", e))
}

func (in *Interp) call(n *Call, env *Env) any {
	if (n.Name == "push" || n.Name == "del" || n.Name == "drop") && len(n.Args) > 0 {
		if id, ok := n.Args[0].(*Ident); ok && in.isConstName(id.Name, env) {
			if _, own := in.funcs[n.Name]; !own { // função do usuário com o mesmo nome tem prioridade
				failc(n.Line, codeConstAssign, "'%s' é uma constante e não pode ser alterada (%s)", id.Name, n.Name)
			}
		}
	}
	if pe, isAsync := in.asyncPromise(n); isAsync { // async:f:x dentro de outra expressão: espera já
		return in.await(in.startPromise(pe, env))
	}
	if in.cur != nil { // dentro de um booster: só enxerga as próprias funções (o core não)
		if fd, ok := in.cur.funcs[n.Name]; ok {
			return in.invoke(fd, n.Name, n.Args, env, nil, n.Line)
		}
		if fd, ok := in.cur.priv[n.Name]; ok {
			return in.invoke(fd, n.Name, n.Args, env, nil, n.Line)
		}
		if sd, ok := in.structs[n.Name]; ok { // in.structs já é o mundo do booster
			return in.construct(sd, n, env)
		}
		if b, ok := builtins[n.Name]; ok {
			return in.callBuiltin(b, n, env)
		}
		fail(n.Line, "o booster '%s' não tem a função '%s' (um booster não enxerga o core do projeto)", in.cur.name, n.Name)
	}
	if fd, ok := in.funcs[n.Name]; ok {
		return in.invoke(fd, n.Name, n.Args, env, nil, n.Line)
	}
	if sd, ok := in.structs[n.Name]; ok {
		return in.construct(sd, n, env)
	}
	if b, ok := builtins[n.Name]; ok {
		return in.callBuiltin(b, n, env)
	}
	var cands []string
	for k := range in.funcs {
		cands = append(cands, k)
	}
	for k := range in.structs {
		cands = append(cands, k)
	}
	for k := range builtins {
		cands = append(cands, k)
	}
	failc(n.Line, codeUnknownName, "função ou struct '%s' não existe%s", n.Name, didYouMean(n.Name, cands))
	return nil
}

func (in *Interp) callBuiltin(b builtin, n *Call, env *Env) any {
	if b.args >= 0 && len(n.Args) != b.args {
		extra := ""
		if len(n.Args) > b.args {
			extra = in.nestedCallSuspect(n.Args, env)
		}
		failc(n.Line, codeArity, "'%s' espera %d argumento(s), recebeu %d%s", n.Name, b.args, len(n.Args), extra)
	}
	if in.prom > 0 {
		in.promiseGuard(n.Name, n.Line)
	}
	args := make([]any, len(n.Args))
	for i, a := range n.Args {
		if bin, ok := a.(*Binary); ok && len(n.Args) == 1 {
			args[i] = in.evalArgOp(bin, n, env)
			continue
		}
		args[i] = in.eval(a, env)
	}
	return b.fn(in, env, n.Line, args)
}

// evalArgOp avalia uma conta usada como único argumento de uma função (len:serie * 12 é lido como
// len:(serie * 12)). Se a conta falha por tipo, a mensagem ganha a dica dos parênteses.
func (in *Interp) evalArgOp(bin *Binary, n *Call, env *Env) any {
	defer func() {
		if r := recover(); r != nil {
			if de, ok := r.(*djoError); ok && de.Code == codeOpTypes && !strings.Contains(de.Msg, "foi lido como") {
				de.Msg += fmt.Sprintf("; %s:... pega tudo o que vem depois, então isto foi lido como %s:(...); para usar o resultado de %s numa conta, ponha a chamada entre parênteses: (%s:x) * 2", n.Name, n.Name, n.Name, n.Name)
			}
			panic(r)
		}
	}()
	return in.eval(bin, env)
}

// invoke executa uma função ou método; self é a instância (nil em funções).
func (in *Interp) invoke(fd *FuncDecl, label string, args []Expr, env *Env, self *Instance, line int) any {
	if len(args) != len(fd.Params) {
		extra := ""
		if len(args) > len(fd.Params) {
			extra = in.nestedCallSuspect(args, env)
		}
		failc(line, codeArity, "'%s' espera %d argumento(s) (%s), recebeu %d%s", label, len(fd.Params), paramList(fd.Params), len(args), extra)
	}
	local := newEnv(in.global)
	if self != nil {
		local.set("self", self)
		if fd.Owner != nil && fd.Owner.ParentSD != nil {
			local.set("super", &superRef{self, fd.Owner.ParentSD})
		}
	}
	for i, p := range fd.Params {
		raw := in.eval(args[i], env)
		v, ok := coerce(p.Type, raw)
		if !ok {
			fail(line, "o parâmetro '%s' de '%s' deve ser %s, mas recebeu %s%s", p.Name, label, p.Type, typeName(raw), hint(p.Type, raw))
		}
		in.checkNotShadow(p.Name, line)
		local.set(p.Name, v)
		if p.Type != "Any" {
			local.lock(p.Name, p.Type)
		}
	}
	in.depth++
	defer func() { in.depth-- }()
	defer func() { // o erro que passa por aqui anota a função na pilha
		if r := recover(); r != nil {
			if de, ok := r.(*djoError); ok {
				file := fd.File
				if fd.Booster != nil {
					file = boostersDir + "/" + fd.Booster.name
				}
				de.addFrame(label, file, line)
			}
			panic(r)
		}
	}()
	if in.depth > maxDepth {
		failFatal(line, "recursão funda demais em '%s'", label)
	}
	if fd.Booster != nil { // os argumentos já foram avaliados fora do booster
		prev, prevS, prevI := in.cur, in.structs, in.interfaces
		if prev == nil { // vindo do projeto: guarda a linha e o mundo do projeto (o Spec.try volta para ele)
			in.outerLine, in.pStructs, in.pIfaces = line, prevS, prevI
		}
		in.cur, in.structs, in.interfaces = fd.Booster, fd.Booster.structs, fd.Booster.interfaces
		defer func() {
			in.cur, in.structs, in.interfaces = prev, prevS, prevI
			if r := recover(); r != nil { // o erro que nasce no booster diz de onde veio (o "file" do promise)
				if de, ok := r.(*djoError); ok && de.File == "" {
					de.File = boostersDir + "/" + fd.Booster.name
				}
				panic(r)
			}
		}()
	}
	mark := len(in.pend)
	defer func() { // saiu por erro: os promises pendentes desta função se perdem
		if len(in.pend) > mark {
			in.pend = in.pend[:mark]
		}
	}()
	ret, _ := in.execBlock(fd.Body, local)
	in.awaitPending(mark)
	return ret
}

func (in *Interp) binary(n *Binary, env *Env) any {
	l, r := in.eval(n.L, env), in.eval(n.R, env)

	dateMixCheck(l, r, n.Line)
	if res, ok := dateBinary(n.Op, l, r, n.Line); ok {
		return res
	}

	switch n.Op {
	case Eq:
		return equal(l, r)
	case Neq:
		return !equal(l, r)
	}

	// '+' com texto e número: o texto precisa ser um número ("2" + 2 = 4)
	if n.Op == Plus {
		_, lStr := l.(string)
		_, rStr := r.(string)
		if lStr != rStr {
			a, aok := asNumber(l)
			b, bok := asNumber(r)
			if aok && bok {
				if ai, ok := a.(int64); ok {
					if bi, ok := b.(int64); ok {
						return ai + bi
					}
				}
				af, _ := toFloat(a)
				bf, _ := toFloat(b)
				return af + bf
			}
		}
	}

	// string + string
	if ls, ok := l.(string); ok {
		if rs, ok := r.(string); ok {
			switch n.Op {
			case Plus:
				return ls + rs
			case Lt:
				return ls < rs
			case Gt:
				return ls > rs
			case Lte:
				return ls <= rs
			case Gte:
				return ls >= rs
			}
		}
	}

	li, lInt := l.(int64)
	ri, rInt := r.(int64)
	if lInt && rInt {
		switch n.Op {
		case Plus:
			return li + ri
		case Minus:
			return li - ri
		case Star:
			return li * ri
		case Slash:
			if ri == 0 {
				fail(n.Line, "divisão por zero")
			}
			return li / ri
		case Percent:
			if ri == 0 {
				fail(n.Line, "divisão por zero")
			}
			return li % ri
		case Lt:
			return li < ri
		case Gt:
			return li > ri
		case Lte:
			return li <= ri
		case Gte:
			return li >= ri
		}
	}

	lf, lNum := toFloat(l)
	rf, rNum := toFloat(r)
	if lNum && rNum {
		switch n.Op {
		case Plus:
			return lf + rf
		case Minus:
			return lf - rf
		case Star:
			return lf * rf
		case Slash:
			if rf == 0 {
				fail(n.Line, "divisão por zero")
			}
			return lf / rf
		case Lt:
			return lf < rf
		case Gt:
			return lf > rf
		case Lte:
			return lf <= rf
		case Gte:
			return lf >= rf
		}
	}

	failc(n.Line, codeOpTypes, "não dá para usar '%s' entre %s e %s%s",
		opText(n.Op), typeName(l), typeName(r), opHint(n.Op, l, r))
	return nil
}

// asNumber aceita Int, Float e texto que seja número ("2", "3.5").
func asNumber(v any) (any, bool) {
	switch x := v.(type) {
	case int64, float64:
		return x, true
	case string:
		t := strings.TrimSpace(x)
		if i, err := strconv.ParseInt(t, 10, 64); err == nil {
			return i, true
		}
		if f, err := strconv.ParseFloat(t, 64); err == nil {
			return f, true
		}
	}
	return nil, false
}

func opText(k Kind) string {
	return map[Kind]string{Plus: "+", Minus: "-", Star: "*", Slash: "/", Percent: "%",
		Lt: "<", Gt: ">", Lte: "<=", Gte: ">="}[k]
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

func equal(a, b any) bool {
	if af, ok := toFloat(a); ok {
		if bf, ok := toFloat(b); ok {
			return af == bf
		}
		return false
	}
	return a == b
}

func typeName(v any) string {
	switch x := v.(type) {
	case *Instance:
		return x.Def.Name
	case int64:
		return "Int"
	case float64:
		return "Float"
	case string:
		return "String"
	case bool:
		return "Bool"
	case *Array:
		return "Arr"
	case *Map:
		return "Map"
	case Date:
		return "Date"
	case DateTime:
		return "DateTime"
	case *dbHandle:
		return "Db"
	case nil:
		return "Nil"
	}
	return "?"
}

// coerce confere o tipo declarado em params; Int é aceito onde se pede Float.
func coerce(typ string, v any) (any, bool) {
	switch typ {
	case "Any":
		return v, true
	case "Float":
		if i, ok := v.(int64); ok {
			return float64(i), true
		}
	}
	if v == nil && (!validTypes[typ] || typ == "Date" || typ == "DateTime") {
		return nil, true // campo do tipo de uma struct pode estar vazio
	}
	if inst, ok := v.(*Instance); ok {
		if isA(inst.Def, typ) {
			return v, true
		}
		if w := inst.Def.in; w != nil {
			if id, found := w.interfaces[typ]; found && w.missing(inst.Def, id) == "" {
				return v, true
			}
		}
	}
	return v, typeName(v) == typ
}

func format(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case *Instance:
		parts := make([]string, len(x.Vals))
		for i, f := range x.Def.Fields {
			val := format(x.Vals[i])
			if str, ok := x.Vals[i].(string); ok {
				val = strconv.Quote(str)
			}
			parts[i] = f.Name + ": " + val
		}
		return x.Def.Name + "(" + strings.Join(parts, ", ") + ")"
	case *Map:
		return formatMap(x)
	case *Array:
		parts := make([]string, len(x.Items))
		for i, it := range x.Items {
			if str, ok := it.(string); ok {
				parts[i] = strconv.Quote(str)
			} else {
				parts[i] = format(it)
			}
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case Date:
		return x.String()
	case DateTime:
		return x.String()
	case *dbHandle:
		return x.String()
	case float64:
		s := strconv.FormatFloat(x, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eIN") {
			s += ".0"
		}
		return s
	}
	return fmt.Sprint(v)
}
