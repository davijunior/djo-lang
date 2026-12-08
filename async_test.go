package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAsyncDevolveHandleEEsperaNoPrimeiroUso(t *testing.T) {
	runPromiseCases(t, []promiseCase{
		{"var a = async", "f dobro\n    params[n]\n    return n * 2\nvar a = async:dobro:21\nprint a\n", "42\n", ""},
		{"vários async, cada um com o seu valor", "f soma\n    params[a, b]\n    return a + b\nvar x = async:soma:1:2\nvar y = async:soma:10:20\nprint x + y\n", "33\n", ""},
		{"sem argumentos", "f um\n    return 1\nvar a = async:um\nprint a\n", "1\n", ""},
		{"dentro de outra expressão espera já", "f dobro\n    params[n]\n    return n * 2\nprint (async:dobro:4) + 1\n", "9\n", ""},
		{"com crase", "f dobro\n    params[n]\n    return n * 2\nvar a = async:dobro:3\nprint `valor {a}`\n", "valor 6\n", ""},
	})
}

func TestAsyncInstrucaoSemVarRodaEEhEsperadoNoFimDaFuncao(t *testing.T) {
	runPromiseCases(t, []promiseCase{
		{"efeito acontece", "f avisa\n    print \"aviso\"\n    return nil\nasync:avisa\nprint \"depois\"\n", "aviso\ndepois\n", ""},
		{"erro sem var sobe no fim", "f quebra\n    reject:\"boom\":\"nao\"\nasync:quebra\nprint \"depois\"\n", "", "nao"},
	})
}

func TestAsyncErroSobeNaEspera(t *testing.T) {
	runPromiseCases(t, []promiseCase{
		{"sobe no primeiro uso", "f quebra\n    reject:\"boom\":\"deu ruim\"\nvar a = async:quebra\nprint \"antes\"\nprint a\n", "", "deu ruim"},
		{"pode ser tratado com promise", "f quebra\n    reject:\"boom\":\"deu ruim\"\nvar r = promise{\n    var a = async:quebra\n    return a\n}error{\n    [e]\n    return e[\"code\"]\n}\nprint r\n", "boom\n", ""},
	})
}

func TestAsyncIsolamentoComoOPromise(t *testing.T) {
	runPromiseCases(t, []promiseCase{
		{"recebe cópia da lista", "f mexe\n    params[l]\n    l[0] = 99\n    return l[0]\nvar lista = [1]\nvar a = async:mexe:lista\nprint a\nprint lista[0]\n", "99\n1\n", ""},
		{"a função não escreve em variável de fora", "var total = 0\nf soma\n    total = 5\n    return 1\nvar a = async:soma\nprint a\n", "", "variáveis de fora"},
	})
}

func TestAsyncSoFuncaoDoProjeto(t *testing.T) {
	for nome, src := range map[string]string{
		"nativa":             "var a = async:len:\"abc\"\n",
		"sem nome":           "var a = async:\n",
		"não é nome":         "var a = async:(1 + 2)\n",
		"função inexistente": "var a = async:nao_existe:1\n",
	} {
		_, err := asyncRun(t, nil, src)
		if c := asyncCode(err); c != codeAsyncUnknown && c != codeAsyncNotFunc {
			t.Errorf("%s: código %q erro %v", nome, c, err)
		}
	}
}

func TestAsyncEhContextual(t *testing.T) {
	out, err := asyncRun(t, nil, "var async = 5\nprint async\n")
	if err != nil || out != "5\n" {
		t.Fatalf("variável async: %q %v", out, err)
	}
	out, err = asyncRun(t, nil, "f async\n    params[x]\n    return x + 1\nprint async:1\n")
	if err != nil || out != "2\n" {
		t.Fatalf("função do usuário chamada async tem prioridade: %q %v", out, err)
	}
}

func TestAsyncFuncaoDoCoreEDoBooster(t *testing.T) {
	core := map[string]string{"core/c.djo": "f triplo\n    params[n]\n    return n * 3\n"}
	out, err := asyncRun(t, core, "var a = async:triplo:5\nprint a\n")
	if err != nil || out != "15\n" {
		t.Fatalf("core: %q %v", out, err)
	}
	root := t.TempDir()
	mkBooster(t, root, "mat", "", map[string]string{"main.djo": "f dobro\n    params[n]\n    return n * 2\n\nf quadruplo\n    params[n]\n    var a = async:dobro:n\n    return a * 2\n"})
	out2, err := runWith(t, root, "print mat.quadruplo:3\nvar b = async:mat.dobro:1\n")
	_ = out2
	if err == nil {
		t.Errorf("async de função de booster fora do booster deveria ser recusado")
	}
	out3, err := runWith(t, root, "print mat.quadruplo:3\n")
	if err != nil || out3 != "12\n" {
		t.Fatalf("async dentro do booster, na própria função: %q %v", out3, err)
	}
}

func asyncRun(t *testing.T, core map[string]string, src string) (string, error) {
	t.Helper()
	root := t.TempDir()
	for name, c := range core {
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c), 0o644)
	}
	var out bytes.Buffer
	in := NewInterp(&out)
	in.root = root
	if err := in.loadCore(root); err != nil {
		return out.String(), err
	}
	prog, err := Parse(src)
	if err != nil {
		return out.String(), err
	}
	err = in.Run(prog)
	return out.String(), err
}

func asyncCode(err error) string {
	var de *djoError
	if errors.As(err, &de) {
		return de.Code
	}
	return ""
}
