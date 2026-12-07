package main

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func runRepl(t *testing.T, entrada string) string {
	t.Helper()
	var saida bytes.Buffer
	in := NewInterp(&saida)
	in.Echo = true
	in.stdin = bufio.NewReader(strings.NewReader(entrada))
	replRun(in, &saida)
	return saida.String()
}

// O caso do Davi: depois do corpo da função, a próxima linha sem recuo (teste:) encerra o bloco e roda.
func TestReplBlocoTerminaComLinhaSemRecuo(t *testing.T) {
	for nome, entrada := range map[string]string{
		"sem linha em branco": "f teste\n    print \"teste\"\nteste:\n",
		"com linha em branco": "f teste\n    print \"teste\"\n\nteste:\n",
	} {
		out := runRepl(t, entrada)
		if strings.Count(out, "teste\n") != 1 || strings.Contains(out, "erro") {
			t.Errorf("%s: %q", nome, out)
		}
	}
	// a linha que encerrou o bloco pode abrir outro bloco
	out := runRepl(t, "f a\n    print \"A\"\nf b\n    print \"B\"\na:\nb:\n")
	if !strings.Contains(out, "A\n") || !strings.Contains(out, "B\n") || strings.Contains(out, "erro") {
		t.Errorf("%q", out)
	}
}

func TestReplBlocoContinuaOndeDeve(t *testing.T) {
	// else no mesmo nível do if
	out := runRepl(t, "var n = 1\nif\n    cond[n == 2]\n    print \"dois\"\nelse\n    print \"outro\"\n\n")
	if !strings.Contains(out, "outro\n") || strings.Contains(out, "erro") {
		t.Errorf("else: %q", out)
	}
	// chaves abertas e '}' no começo da linha
	out = runRepl(t, "if{\ncond[1 == 1]\nprint \"ok\"\n}\n")
	if !strings.Contains(out, "ok\n") || strings.Contains(out, "erro") {
		t.Errorf("chaves: %q", out)
	}
}

func TestBraceDepth(t *testing.T) {
	for src, want := range map[string]int{"if{": 1, "if{ }": 0, "x = \"{\"": 0, "x // {": 0, "f{\n  g{\n}": 1, "\"a\\\"{\"": 0} {
		if got := braceDepth(src); got != want {
			t.Errorf("%q: %d, queria %d", src, got, want)
		}
	}
}
