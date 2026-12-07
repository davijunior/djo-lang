package main

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func TestTextoComCrase(t *testing.T) {
	casos := []struct{ nome, src, want string }{
		{"variavel", "var n = \"Davi\"\nprint `oi {n}!`", "oi Davi!\n"},
		{"numero sem str", "var n = 3\nprint `{n} itens`", "3 itens\n"},
		{"conta", "print `{2 + 3 * 4}`", "14\n"},
		{"float e bool", "print `{1.5} {true}`", "1.5 true\n"},
		{"nil", "print `[{nil}]`", "[nil]\n"},
		{"lista", "print `{[1, 2]}`", "[1, 2]\n"},
		{"mapa indice", "var m = {\"a\": \"x\"}\nprint `{m[\"a\"]}`", "x\n"},
		{"texto dentro", "print `{\"}\"}`", "}\n"},
		{"chamada com dois pontos", "f dobro {\n    params[x]\n    return x * 2\n}\nprint `{dobro:4}`", "8\n"},
		{"str dentro sem parenteses", "var n = 3\nprint `a{str:n}b`", "a3b\n"},
		{"aninhado", "var n = \"x\"\nprint `a{`<{n}>`}b`", "a<x>b\n"},
		{"escapes", "print `\\{ \\} \\` \\\" \\\\ \\t|`", "{ } ` \" \\ \t|\n"},
		{"varias linhas", "var n = 1\nprint `a\n{n}\nb`", "a\n1\nb\n"},
		{"expressao em varias linhas", "print `{1 +\n2}`", "3\n"},
		{"chave solta literal", "print `a } b`", "a } b\n"},
		{"sem interpolar", "print `oi`", "oi\n"},
		{"vazio", "print ``", "\n"},
		{"texto comum nao muda", "var n = 1\nprint \"{n} ${n} #{n}\"", "{n} ${n} #{n}\n"},
		{"concatena com +", "var n = 2\nprint `a{n}` + \"b\"", "a2b\n"},
		{"argumento", "print len:`ab{1}`", "3\n"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			out, err := run(t, c.src)
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			if out != c.want {
				t.Fatalf("saiu %q, esperava %q", out, c.want)
			}
		})
	}
}

func TestTextoComCraseErros(t *testing.T) {
	casos := []struct{ nome, src, code, frag string }{
		{"sem fechar chave", "print `oi {nome`", "interp_unclosed", "sem '}'"},
		{"vazio", "print `oi {}`", "interp_empty", "vazio"},
		{"so espaco", "print `oi { }`", "interp_empty", "vazio"},
		{"escape ruim", "print `\\q`", "invalid_escape", "crase"},
		{"sem fechar crase", "print `abc", "", "sem fechar"},
		{"sobra", "print `{1 2}`", "", "sobrou"},
		{"expressao incompleta", "print `{1 +}`", "", "expressão"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := run(t, c.src)
			if err == nil {
				t.Fatal("esperava erro")
			}
			if !strings.Contains(err.Error(), c.frag) {
				t.Fatalf("erro %q não contém %q", err, c.frag)
			}
			var de *djoError
			if c.code != "" && (!errors.As(err, &de) || de.Code != c.code) {
				t.Fatalf("code %v, esperava %s", err, c.code)
			}
		})
	}
}

func TestTextoComCraseLinhaDoErro(t *testing.T) {
	_, err := run(t, "var a = 1\nprint `x\n{a +}`")
	var de *djoError
	if !errors.As(err, &de) || de.Line != 3 {
		t.Fatalf("esperava erro na linha 3, veio %v", err)
	}
	_, err = run(t, "var a = 1\n\nprint `x {naoexiste}`")
	if err == nil || !strings.Contains(err.Error(), "naoexiste") {
		t.Fatalf("esperava variável inexistente, veio %v", err)
	}
}

func TestTextoComCraseInput(t *testing.T) {
	prog, err := Parse("var n = 2\nvar r = input `idade de {n}: `\nprint r")
	if err != nil {
		t.Fatal(err)
	}
	var buf strings.Builder
	in := NewInterp(&buf)
	in.stdin = bufio.NewReader(strings.NewReader("42\n"))
	if err := in.Run(prog); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "idade de 2: 42\n" {
		t.Fatalf("saiu %q", buf.String())
	}
}

// Na página o eco escapa o texto inteiro, inclusive o que veio da interpolação.
func TestTextoComCraseNoTemplate(t *testing.T) {
	prog, err := ParseTemplate("<p>{{ `oi {n} {v}` }}</p><p>{{! `<i>{n}</i>` }}</p>")
	if err != nil {
		t.Fatal(err)
	}
	var buf strings.Builder
	in := NewInterp(&buf)
	in.global.vars["n"] = int64(2)
	in.global.vars["v"] = "<b>"
	if err := in.Run(prog); err != nil {
		t.Fatal(err)
	}
	if want := "<p>oi 2 &lt;b&gt;</p><p><i>2</i></p>"; buf.String() != want {
		t.Fatalf("saiu %q, esperava %q", buf.String(), want)
	}
}
