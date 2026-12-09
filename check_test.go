package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkProj(t *testing.T, files map[string]string) ([]Finding, int) {
	t.Helper()
	root := t.TempDir()
	for name, c := range files {
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return checkDir(root)
}

func hasCode(fs []Finding, code string, line int) bool {
	for _, f := range fs {
		if f.Code == code && (line == 0 || f.Line == line) {
			return true
		}
	}
	return false
}

func TestCheckProjetoLimpo(t *testing.T) {
	fs, n := checkProj(t, map[string]string{
		"index.djo":     "var db = Db.open:\"a.db\"\nvar r = Db.query:db:\"SELECT 1\"\nDb.begin:db\nDb.commit:db\nprint r\n",
		"core/util.djo": "f soma\n    params[a, b]\n    return a + b\n",
		"p.djo.html":    "<p>{{ 1 + 2 }}</p>\n",
	})
	if len(fs) != 0 || n != 3 {
		t.Fatalf("esperava projeto limpo com 3 arquivos, veio %d arquivos e %v", n, fs)
	}
}

func TestCheckAcusaODbAntigo(t *testing.T) {
	fs, _ := checkProj(t, map[string]string{
		"a.djo":      "Db.open:\"a.db\"\nvar r = Db.query:\"SELECT 1\"\nDb.exec:\"X\"\nDb.begin:\nDb.commit:\nDb.rollback:\n",
		"b.djo.html": "<p>{% Db.one:\"SELECT 1\" %}</p>\n",
		"spec/s.djo": "Db.open:\"s.db\"\n",
	})
	for _, c := range []struct {
		code string
		line int
	}{{codeCheckDbOpen, 1}, {codeCheckDbCall, 2}, {codeCheckDbCall, 3}, {codeCheckDbCall, 4}, {codeCheckDbCall, 5}, {codeCheckDbCall, 6}} {
		if !hasCode(fs, c.code, c.line) {
			t.Errorf("faltou %s na linha %d: %v", c.code, c.line, fs)
		}
	}
	var gotTpl, gotSpec bool
	for _, f := range fs {
		gotTpl = gotTpl || (f.File == "b.djo.html" && f.Code == codeCheckDbCall)
		gotSpec = gotSpec || (f.File == "spec/s.djo" && f.Code == codeCheckDbOpen)
	}
	if !gotTpl || !gotSpec {
		t.Errorf("template (%v) e spec/ (%v) também são conferidos: %v", gotTpl, gotSpec, fs)
	}
}

func TestCheckNaoConfundeOJeitoNovo(t *testing.T) {
	fs, _ := checkProj(t, map[string]string{
		"a.djo": "var db = Db.open:\"a.db\"\nreturn_ok = 1\nvar x = Db.one:db:\"SELECT 1\"\nDb.exec:db:\"X\"\nDb.close:db\nvar k = Db.kind:db\n",
	})
	if len(fs) != 0 {
		t.Fatalf("o jeito novo não devia ser acusado: %v", fs)
	}
}

func TestCheckErrosDeSintaxeENomes(t *testing.T) {
	fs, _ := checkProj(t, map[string]string{
		"ruim.djo":       "var enum = 1\n",
		"ruim2.djo":      "var const = 1\n",
		"t.djo.html":     "{{ 1 + }}\n",
		"core/tipos.djo": "enum E\n    A\nstruct A\n    x[Int]\n",
	})
	if !hasCode(fs, "reserved_name", 1) {
		t.Errorf("enum/const como nome de variável deviam dar reserved_name: %v", fs)
	}
	if !hasCode(fs, codeSyntax, 1) {
		t.Errorf("faltou o erro de sintaxe do template: %v", fs)
	}
	if !hasCode(fs, codeTypeDup, 0) {
		t.Errorf("faltou type_duplicate no core/: %v", fs)
	}
}

func TestCheckIgnoraOQueOBuildIgnora(t *testing.T) {
	fs, n := checkProj(t, map[string]string{
		".djoignore":    "velho.djo\n",
		"velho.djo":     "Db.open:\"a.db\"\n",
		"dist/x.djo":    "Db.open:\"a.db\"\n",
		".oculto/y.djo": "Db.open:\"a.db\"\n",
		"ok.djo":        "print 1\n",
	})
	if len(fs) != 0 || n != 1 {
		t.Fatalf("esperava só ok.djo, sem achados; veio %d arquivos e %v", n, fs)
	}
}

func TestCheckCmdSaidaECodigo(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "a.djo"), []byte("Db.open:\"a.db\"\n"), 0o644)
	var out, errb bytes.Buffer
	if code := checkCmd([]string{root}, &out, &errb); code != 1 || !strings.Contains(out.String(), "a.djo:1: erro [db_open_global]") || !strings.Contains(out.String(), "1 erro(s)") {
		t.Fatalf("código %d, saída %q", code, out.String())
	}
	out.Reset()
	if code := checkCmd([]string{"--json", root}, &out, &errb); code != 1 {
		t.Fatalf("código %d", code)
	}
	var j struct {
		OK       bool
		Errors   int
		Findings []Finding
	}
	if err := json.Unmarshal(out.Bytes(), &j); err != nil || j.OK || j.Errors != 1 || len(j.Findings) != 1 {
		t.Fatalf("json inesperado (%v): %s", err, out.String())
	}
	os.WriteFile(filepath.Join(root, "a.djo"), []byte("print 1\n"), 0o644)
	out.Reset()
	if code := checkCmd([]string{root}, &out, &errb); code != 0 || !strings.HasPrefix(out.String(), "ok:") {
		t.Fatalf("código %d, saída %q", code, out.String())
	}
	if code := checkCmd([]string{filepath.Join(root, "nao-existe")}, &out, &errb); code != 1 {
		t.Fatalf("pasta que não existe devia dar 1, deu %d", code)
	}
}
