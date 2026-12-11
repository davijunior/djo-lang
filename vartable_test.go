package main

import (
	"fmt"
	"strings"
	"testing"
)

// A tabela de variáveis troca de lista para mapa passando de varTableMax: nada pode se perder nem mudar de lugar.
func TestVarTableLimiteDeListaParaMapa(t *testing.T) {
	var vt varTable
	for i := 0; i < 3*varTableMax; i++ {
		vt.set(fmt.Sprintf("v%d", i), i)
		for j := 0; j <= i; j++ {
			if v, ok := vt.get(fmt.Sprintf("v%d", j)); !ok || v != j {
				t.Fatalf("depois de %d gravações, v%d = %v, %v", i+1, j, v, ok)
			}
		}
	}
	vt.set("v0", "novo") // regravar não duplica
	n := 0
	vt.each(func(k string, v any) {
		n++
		if k == "v0" && v != "novo" {
			t.Fatalf("v0 = %v", v)
		}
	})
	if n != 3*varTableMax {
		t.Fatalf("each viu %d variáveis, esperava %d", n, 3*varTableMax)
	}
	if _, ok := vt.get("nao_existe"); ok {
		t.Fatal("achou uma variável que não existe")
	}
}

// Um escopo com muitas variáveis, sombra em bloco interno e leitura no externo.
func TestEscopoComMuitasVariaveis(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&sb, "var a%d = %d\n", i, i)
	}
	sb.WriteString("var soma = 0\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&sb, "soma = soma + a%d\n", i)
	}
	sb.WriteString("if{ cond[true] var a1 = 100\n print a1 }\nprint a1\nprint soma\n")
	out, err := run(t, sb.String())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Fields(out)[0] != "100" || strings.Fields(out)[1] != "1" || strings.Fields(out)[2] != "435" {
		t.Fatalf("saída inesperada: %q", out)
	}
}
