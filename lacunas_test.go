package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// expect.raises_code confere o CÓDIGO do erro (do reject: ou o estável da djo); Spec.try aceita "booster.funcao".
func TestSpecRaisesCodeEBooster(t *testing.T) {
	root := specProject(t, map[string]string{
		"core/m.djo":                "f falha\n    reject:\"meu_codigo\":\"deu ruim\"\n\nf bem\n    return 1\n",
		"boosters/lib/booster.json": `{"nome":"lib","versao":"1.0.0","descricao":"t"}`,
		"boosters/lib/main.djo":     "f boom\n    reject:\"lib_erro\":\"falhou na lib\"\n",
		"spec/a_spec.djo": `f it_codigo_ok
    expect.raises_code:"falha":[]:"meu_codigo"

f it_codigo_errado
    expect.raises_code:"falha":[]:"outro"

f it_sem_erro
    expect.raises_code:"bem":[]:"meu_codigo"

f it_booster_ok
    expect.raises_code:"lib.boom":[]:"lib_erro"
    expect.raises:"lib.boom":[]:"falhou na lib"

f it_booster_inexistente
    expect.raises:"lib.nada":[]:""
`})
	_, out, _ := runSpec(t, "--json", root)
	var doc struct {
		Specs []struct{ Nome, Status, Mensagem string }
	}
	json.Unmarshal([]byte(out), &doc)
	want := map[string]string{"codigo ok": "passou", "codigo errado": "falhou", "sem erro": "falhou", "booster ok": "passou", "booster inexistente": "erro"}
	if len(doc.Specs) != len(want) {
		t.Fatalf("saída:\n%s", out)
	}
	for _, s := range doc.Specs {
		if want[s.Nome] != s.Status {
			t.Errorf("%s: %s (%s)", s.Nome, s.Status, s.Mensagem)
		}
		if s.Nome == "codigo errado" && !strings.Contains(s.Mensagem, "código") {
			t.Errorf("a mensagem devia falar do código: %q", s.Mensagem)
		}
		if s.Nome == "booster inexistente" && !strings.Contains(s.Mensagem, "booster.funcao") {
			t.Errorf("a mensagem devia citar o formato booster.funcao: %q", s.Mensagem)
		}
	}
}

// len:serie * 12 é lido como len:(serie * 12): o erro de tipo ganha a dica dos parênteses, e só nesse caso.
func TestDicaParentesesEmContaComChamada(t *testing.T) {
	_, err := run(t, "var serie = [1, 2]\nprint len:serie * 12")
	if err == nil || !strings.Contains(err.Error(), "(len:x) * 2") || !strings.Contains(err.Error(), "len:(...)") {
		t.Fatalf("faltou a dica: %v", err)
	}
	out, err := run(t, "var serie = [1, 2]\nprint (len:serie) * 12")
	if err != nil || out != "24\n" {
		t.Fatalf("com parênteses funciona: %q %v", out, err)
	}
	// um erro de tipo comum, sem chamada, não ganha a dica
	_, err = run(t, "var a = [1]\nprint a * 3")
	if err == nil || strings.Contains(err.Error(), "foi lido como") || strings.Contains(err.Error(), "(len:x)") {
		t.Fatalf("não devia ter a dica: %v", err)
	}
}
