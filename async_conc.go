package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Concorrência real do promise e do async (etapa B).
//
// Com -async-max N (N > 1) um promise ou async pode rodar em outra goroutine, num CLONE do
// interpretador (fork). Por padrão (N = 1) nada disso é usado: tudo roda em sequência, como antes.
//
// O que o clone enxerga:
//   - uma CÓPIA FUNDA das variáveis de fora, tirada na hora em que o promise começa (não depois);
//   - os mesmos programa, funções, structs e constantes (só leitura; a avaliação das constantes é
//     serializada por constMu);
//   - cada banco aberto fora vira um handle próprio do clone sobre a mesma conexão (forkHandle),
//     sem a transação do pai: um banco com Db.begin aberto fora continua proibido dentro;
//   - os próprios jobs retidos (viram do pai só se o promise termina sem erro);
//   - o orçamento (passos, chamadas externas, sleep, escrita) a partir do ponto em que o pai estava;
//     o gasto do clone é somado ao do pai quando o resultado é entregue.
//
// O que o clone nunca faz: alterar a resposta nem a sessão (prom > 0), escrever em variável de fora,
// sobreviver à função que o criou (a página espera e, se saiu por erro, cancela e espera os clones).
// A saída de cada clone entra na página no lugar onde o promise foi escrito (seqWriter).

// asyncMax é o -async-max: promises/async simultâneos por página ou job (1 = sempre em sequência).
var asyncMax = 1

const asyncMaxCap = 32

// configureAsyncMax aplica o -async-max (ou o DJO_ASYNC_MAX, se a flag ficou no padrão).
func configureAsyncMax(flagVal int, env string) error {
	n := flagVal
	if env != "" && n == 1 {
		v, err := strconv.Atoi(env)
		if err != nil {
			return fmt.Errorf("DJO_ASYNC_MAX precisa ser um número de 1 a %d (veio %q)", asyncMaxCap, env)
		}
		n = v
	}
	if n < 1 || n > asyncMaxCap {
		return fmt.Errorf("-async-max vai de 1 a %d (veio %d)", asyncMaxCap, n)
	}
	asyncMax = n
	return nil
}

// concGate é o limite e o registro dos clones de uma página.
type concGate struct {
	sem    chan struct{}
	wg     sync.WaitGroup
	cancel atomic.Bool
}

func (in *Interp) gate() *concGate {
	if in.conc != nil {
		return in.conc
	}
	n := asyncMax
	if n > asyncMaxCap {
		n = asyncMaxCap
	}
	if n <= 1 || in.spec != nil || in.Echo {
		return nil
	}
	in.conc = &concGate{sem: make(chan struct{}, n-1)}
	return in.conc
}

// reapConc cancela e espera os clones que ainda estão rodando (a página ou o job terminou, em geral por erro).
func (in *Interp) reapConc() {
	if g := in.conc; g != nil {
		g.cancel.Store(true)
		g.wg.Wait()
		g.cancel.Store(false)
	}
}

// ---- saída em ordem ----

// seqWriter deixa cada clone escrever depois, mas no lugar certo: Slot reserva a posição de um
// promise; o que vem depois dela espera até a posição ser preenchida.
type seqWriter struct {
	mu    sync.Mutex
	under io.Writer
	segs  []*outSeg
}

type outSeg struct {
	data    []byte
	pending bool
}

func (w *seqWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.segs) == 0 {
		return w.under.Write(p)
	}
	if last := w.segs[len(w.segs)-1]; !last.pending {
		last.data = append(last.data, p...)
	} else {
		w.segs = append(w.segs, &outSeg{data: append([]byte(nil), p...)})
	}
	return len(p), nil
}

func (w *seqWriter) slot() *outSeg {
	w.mu.Lock()
	defer w.mu.Unlock()
	s := &outSeg{pending: true}
	w.segs = append(w.segs, s)
	return s
}

func (w *seqWriter) fill(s *outSeg, text string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	s.data = []byte(text)
	s.pending = false
	for len(w.segs) > 0 && !w.segs[0].pending {
		if len(w.segs[0].data) > 0 {
			w.under.Write(w.segs[0].data)
		}
		w.segs = w.segs[1:]
	}
}

// seqOut devolve o seqWriter da saída atual, criando-o na primeira vez.
func (in *Interp) seqOut() *seqWriter {
	if sw, ok := in.out.(*seqWriter); ok {
		return sw
	}
	sw := &seqWriter{under: in.out}
	in.out = sw
	return sw
}

// ---- cópia dos bancos ----

type forkKey struct{}

// forkTable dá a cada banco de fora o seu handle dentro do clone (um só por banco).
type forkTable struct {
	owner *Interp // o clone
	from  *Interp // quem o criou
	m     map[*dbHandle]*dbHandle
}

func (ft *forkTable) fork(h *dbHandle) *dbHandle {
	if f, ok := ft.m[h]; ok {
		return f
	}
	f := forkHandle(h, ft.owner)
	ft.m[h] = f
	ft.owner.dbList = append(ft.owner.dbList, f)
	if forkTxOpen(h) || ft.from.promOuter[h] { // transação aberta fora: o clone não usa este banco
		ft.owner.promOuter[f] = true
	}
	return f
}

// ---- cópia das variáveis de fora ----

// snapshotEnv achata a cadeia de ambientes numa cópia funda (um só Env), com os tipos travados e as constantes.
func snapshotEnv(env *Env, seen map[any]any) *Env {
	snap := &Env{vars: map[string]any{}, locked: map[string]string{}, consts: map[string]bool{}}
	var chain []*Env
	for c := env; c != nil; c = c.parent {
		chain = append(chain, c)
	}
	for i := len(chain) - 1; i >= 0; i-- {
		c := chain[i]
		if c.src != nil { // uma visão "de fora" de um promise de cima: o que ela ainda não copiou vem da origem
			s := snapshotEnv(c.src, seen)
			for k, v := range s.vars {
				snap.vars[k] = v
				snap.locked[k] = s.locked[k]
				snap.consts[k] = s.consts[k]
			}
		}
		for k, v := range c.vars {
			snap.vars[k] = deepCopyM(v, seen)
			if t, ok := c.locked[k]; ok {
				snap.locked[k] = t
			} else {
				delete(snap.locked, k)
			}
			snap.consts[k] = c.consts[k]
		}
	}
	for k, t := range snap.locked {
		if t == "" {
			delete(snap.locked, k)
		}
	}
	for k, c := range snap.consts {
		if !c {
			delete(snap.consts, k)
		}
	}
	return snap
}

// ---- o clone ----

// forkBase guarda o orçamento do pai no instante da criação, para somar só o gasto do clone.
type forkBase struct {
	steps, outCalls, wrote, runs int
	slept                        int64
	outWaited                    time.Duration
}

func (in *Interp) fork() *Interp {
	c := &Interp{
		out:        io.Discard,
		stdin:      bufio.NewReader(strings.NewReader("")),
		funcs:      in.funcs,
		consts:     in.consts,
		structs:    in.structs,
		interfaces: in.interfaces,
		root:       in.root,
		webState:   in.webState,
		served:     in.served,
		outCalls:   in.outCalls,
		limiter:    in.limiter,
		httpMock:   in.httpMock,
		outWaited:  in.outWaited,
		slept:      in.slept,
		wrote:      in.wrote,
		steps:      in.steps,
		maxSteps:   in.maxSteps,
		boosters:   in.boosters,
		dbRoot:     in.dbRoot,
		deadline:   in.deadline,
		outerLine:  in.outerLine,
		pStructs:   in.pStructs,
		pIfaces:    in.pIfaces,
		cur:        in.cur,
		sleepMax:   in.sleepMax,
		outMax:     in.outMax,
		mail:       in.mail,
		prom:       1,
		promOuter:  map[*dbHandle]bool{},
		conc:       in.conc,
		depth:      in.depth,
	}
	if in.job != nil {
		c.job = &jobHost{back: in.job.back, hold: in.job.hold, inJob: in.job.inJob, runs: in.job.runs}
	}
	return c
}

func (in *Interp) forkBase() forkBase {
	b := forkBase{steps: in.steps, outCalls: in.outCalls, slept: in.slept, wrote: in.wrote, outWaited: in.outWaited}
	if in.job != nil {
		b.runs = in.job.runs
	}
	return b
}

// startConc começa o promise numa goroutine, se houver vaga. false: rode em sequência.
func (in *Interp) startConc(pe *PromiseExpr, env *Env) (*promiseHandle, bool) {
	g := in.gate()
	if g == nil || pe.Uniq {
		return nil, false
	}
	select {
	case g.sem <- struct{}{}:
	default:
		return nil, false
	}
	c := in.fork()
	ft := &forkTable{owner: c, from: in, m: map[*dbHandle]*dbHandle{}}
	seen := map[any]any{forkKey{}: ft}
	if in.dbDefault != nil {
		c.dbDefault = ft.fork(in.dbDefault)
	}
	view := &Env{vars: map[string]any{}, locked: map[string]string{}, outer: true, src: snapshotEnv(env, seen)}
	c.global = &Env{vars: map[string]any{}, locked: map[string]string{}, outer: true, src: snapshotEnv(in.global, seen)}
	sw := in.seqOut()
	slot := sw.slot()

	h := &promiseHandle{in: in, done: make(chan struct{}), clone: c, base: in.forkBase()}
	g.wg.Add(1)
	go func() {
		var final string
		defer func() {
			if r := recover(); r != nil { // erro fatal (limite, cancelamento) ou pânico do Go: sobe na espera
				h.sig = r
				final = ""
			}
			c.closeTx()
			c.closeSerials()
			sw.fill(slot, final)
			close(h.done)
			<-g.sem
			g.wg.Done()
		}()
		var val, sig any
		val, sig, final = c.runParts(pe, view)
		h.val, h.sig = val, sig
	}()
	in.pend = append(in.pend, h)
	return h, true
}

// joinConc soma ao pai o que o clone gastou e herda os jobs retidos (se o promise não falhou).
func (in *Interp) joinConc(h *promiseHandle) {
	<-h.done
	if h.merged {
		return
	}
	h.merged = true
	c := h.clone
	in.steps += c.steps - h.base.steps
	in.outCalls += c.outCalls - h.base.outCalls
	in.slept += c.slept - h.base.slept
	in.wrote += c.wrote - h.base.wrote
	in.outWaited += c.outWaited - h.base.outWaited
	if c.job != nil && in.job != nil {
		in.job.runs += c.job.runs - h.base.runs
		if h.sig == nil {
			in.job.held = append(in.job.held, c.job.held...)
			in.job.made = append(in.job.made, c.job.made...)
		} else {
			c.job.discard()
		}
	}
	h.clone = nil
}

func init() { // scripts (djo arquivo.djo) leem só a variável de ambiente; o serve também aceita -async-max
	if v := os.Getenv("DJO_ASYNC_MAX"); v != "" {
		configureAsyncMax(1, v)
	}
}

// outerPromise é um promise de fora, na fotografia que um clone recebe: só se espera quando ele é lido.
type outerPromise struct{ h *promiseHandle }

// read espera o promise terminar e devolve o valor (que ninguém altera: o dono recebe cópia) ou levanta o erro.
func (h *promiseHandle) read() any {
	if h.done != nil {
		<-h.done
	}
	if h.sig != nil {
		panic(copySig(h.sig))
	}
	return h.val
}

// copySig: cada quem que levanta o erro leva o seu (o invoke acrescenta o arquivo, o que não pode ser compartilhado).
func copySig(sig any) any {
	if de, ok := sig.(*djoError); ok {
		c := *de
		return &c
	}
	return sig
}
