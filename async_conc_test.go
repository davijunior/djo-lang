package main

import (
	"strings"
	"testing"
	"time"
)

// A suíte inteira de promise e async, de novo, com os promises rodando em outras goroutines:
// o resultado tem de ser idêntico ao da execução em sequência.
func TestConcEquivalenciaComASuiteSequencial(t *testing.T) {
	prev := asyncMax
	asyncMax = 4
	defer func() { asyncMax = prev }()
	for nome, f := range map[string]func(*testing.T){
		"Valores":                     TestPromiseValores,
		"ErroSobeEFinally":            TestPromiseErroSobeEFinally,
		"MapaDoErro":                  TestPromiseMapaDoErro,
		"EntregaNaEspera":             TestPromiseEntregaNaEspera,
		"Isolamento":                  TestPromiseIsolamento,
		"PalavrasContextuais":         TestPromisePalavrasContextuais,
		"Fatais":                      TestPromiseFatais,
		"Passos":                      TestPromisePassos,
		"Aninhado":                    TestPromiseAninhado,
		"FileDoBooster":               TestPromiseFileDoBooster,
		"EmTemplate":                  TestPromiseEmTemplate,
		"SaidaNoLugarEDescartaEmErro": TestPromiseSaidaNoLugarEDescartaEmErro,
		"SaidaNoJob":                  TestPromiseSaidaNoJob,
		"SaidaEmTemplateNoLugar":      TestPromiseSaidaEmTemplateNoLugar,
		"ErroQueSobeSoDeixaOFinally":  TestPromiseErroQueSobeSoDeixaOFinally,
		"AsyncValores":                TestAsyncDevolveHandleEEsperaNoPrimeiroUso,
		"AsyncInstrucao":              TestAsyncInstrucaoSemVarRodaEEhEsperadoNoFimDaFuncao,
		"AsyncErro":                   TestAsyncErroSobeNaEspera,
		"AsyncIsolamento":             TestAsyncIsolamentoComoOPromise,
		"AsyncSoFuncaoDoProjeto":      TestAsyncSoFuncaoDoProjeto,
		"AsyncContextual":             TestAsyncEhContextual,
		"AsyncCoreBooster":            TestAsyncFuncaoDoCoreEDoBooster,
	} {
		t.Run(nome, f)
	}
}

func withAsyncMax(t *testing.T, n int) {
	prev := asyncMax
	asyncMax = n
	t.Cleanup(func() { asyncMax = prev })
}

func TestConcRodaDeVerdadeEmParalelo(t *testing.T) {
	src := "f espera\n    params[n]\n    Time.sleep:300\n    return n\nvar a = async:espera:1\nvar b = async:espera:2\nvar c = async:espera:3\nprint a + b + c\n"
	withAsyncMax(t, 4)
	ini := time.Now()
	out, err := run(t, src)
	dt := time.Since(ini)
	if err != nil || out != "6\n" {
		t.Fatalf("saída %q, erro %v", out, err)
	}
	if dt > 700*time.Millisecond {
		t.Fatalf("três esperas de 300 ms levaram %v: não rodaram em paralelo", dt)
	}
	withAsyncMax(t, 1)
	ini = time.Now()
	run(t, src)
	if dt := time.Since(ini); dt < 850*time.Millisecond {
		t.Fatalf("em sequência levaram só %v (esperava ~900 ms)", dt)
	}
}

func TestConcSaidaNoLugarCerto(t *testing.T) {
	withAsyncMax(t, 4)
	src := "f lento\n    Time.sleep:200\n    print \"B\"\n    return 1\nf rapido\n    print \"C\"\n    return 2\nprint \"A\"\nvar x = async:lento\nvar y = async:rapido\nprint \"D\"\nprint x + y\n"
	out, err := run(t, src)
	if err != nil || out != "A\nB\nC\nD\n3\n" {
		t.Fatalf("saída %q, erro %v", out, err)
	}
}

// 50 async sobre a mesma função, com variáveis de fora, constantes, listas e mapas: roda com -race.
func TestConcEstresse50(t *testing.T) {
	withAsyncMax(t, 8)
	src := `const base = 100
var dados = [1, 2, 3]
var cfg = {"k": 7}
f soma
    params[i]
    var t = 0
    for{
        each[x in dados]
        t = t + x
    }
    return t + cfg["k"] + base + i
var hs = []
var i = 0
while{
    cond[i < 50]
    push:hs:(async:soma:i)
    i++
}
var total = 0
for{
    each[h in hs]
    total = total + h
}
print total
`
	for rodada := 0; rodada < 5; rodada++ {
		out, err := run(t, src)
		// cada soma: 6 + 7 + 100 + i; total = 50*113 + (0..49) = 5650 + 1225
		if err != nil || out != "6875\n" {
			t.Fatalf("rodada %d: saída %q, erro %v", rodada, out, err)
		}
	}
}

func TestConcErroNoMeioCancelaEEspera(t *testing.T) {
	withAsyncMax(t, 4)
	src := "f longo\n    var i = 0\n    while{\n        cond[i < 100000000]\n        i++\n    }\n    return i\nvar a = async:longo\nvar b = async:longo\nreject:\"boom\":\"parou\"\n"
	ini := time.Now()
	_, err := run(t, src)
	if err == nil || !strings.Contains(err.Error(), "parou") {
		t.Fatalf("esperava o erro 'parou', veio %v", err)
	}
	if time.Since(ini) > 5*time.Second {
		t.Fatalf("os clones não foram cancelados (%v)", time.Since(ini))
	}
}
