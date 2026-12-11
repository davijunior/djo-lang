package main

import (
	"strings"
	"testing"
)

func TestFuncSoltaRepetidaNoCoreEErro(t *testing.T) {
	casos := []struct {
		nome string
		core map[string]string
	}{
		{"arquivos diferentes", map[string]string{"core/a.djo": "f teste\n    return 1\n", "core/b.djo": "f teste\n    return 2\n"}},
		{"subpasta e raiz", map[string]string{"core/a.djo": "f teste\n    return 1\n", "core/x/b.djo": "f teste\n    return 2\n"}},
		{"mesmo arquivo", map[string]string{"core/a.djo": "f teste\n    return 1\nf teste\n    return 2\n"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := runDjo(t, c.core, "print 1\n")
			if err == nil || codeOf(err) != codeFuncDup {
				t.Fatalf("esperava %s, veio %v", codeFuncDup, err)
			}
			if !strings.Contains(err.Error(), "'teste'") || !strings.Contains(err.Error(), "core/") {
				t.Fatalf("a mensagem deve dizer o nome e o arquivo da primeira: %v", err)
			}
		})
	}
}

func TestFuncDeNomesDiferentesNoCoreNaoEErro(t *testing.T) {
	err := runDjo(t, map[string]string{"core/a.djo": "f um\n    return 1\n", "core/b.djo": "f dois\n    return 2\n"}, "print (um:) + (dois:)\n")
	if err != nil {
		t.Fatal(err)
	}
}

// A f de página que repete o nome de uma do core continua valendo só para aquela página.
func TestFuncDePaginaPodeCobrirADoCore(t *testing.T) {
	err := runDjo(t, map[string]string{"core/a.djo": "f teste\n    return 1\n"}, "f teste\n    return 2\nprint teste:\n")
	if err != nil {
		t.Fatal(err)
	}
}
