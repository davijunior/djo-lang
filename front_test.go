package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// frontDir é onde está o booster front (boosters-oficiais/front). DJO_FRONT_DIR aponta para outra cópia. Sem ele, os testes pulam.
func frontDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("DJO_FRONT_DIR")
	if dir == "" {
		dir = filepath.Join("boosters-oficiais", "front")
	}
	if _, err := os.Stat(filepath.Join(dir, "booster.json")); err != nil {
		t.Skip("booster front não encontrado (defina DJO_FRONT_DIR)")
	}
	return dir
}

func frontSite(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	var o, e strings.Builder
	if code := boosterAdd(root, frontDir(t), "local", &o, &e); code != 0 {
		t.Fatalf("booster add front: %s %s", o.String(), e.String())
	}
	for name, content := range files {
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestFrontNomes(t *testing.T) {
	if frontOut("a/x.djo.script") != "a/x.js" || frontOut("x.djo.style") != "x.css" || frontOut("x.html") != "x.html" {
		t.Fatal("frontOut errado")
	}
	if frontSourceOf("x.js") != "x.djo.script" || frontSourceOf("x.css") != "x.djo.style" || frontSourceOf("x.png") != "" {
		t.Fatal("frontSourceOf errado")
	}
	if frontKind("A.DJO.SCRIPT") != "script" || frontKind("x.djo") != "" {
		t.Fatal("frontKind errado")
	}
}

func TestFrontCompila(t *testing.T) {
	root := frontSite(t, map[string]string{
		"app.djo.script": "f dobro\n    params[n]\n    return n * 2\nprint dobro:4\n",
		"app.djo.style":  "var cor = #fff\nrule{\n    sel[\".a\"]\n    color:cor\n}\n",
	})
	js, err := compileFront(root, filepath.Join(root, "app.djo.script"))
	if err != nil || !strings.Contains(js, "function dobro(n)") || !strings.Contains(js, "console.log(dobro(4));") {
		t.Fatalf("%v\n%s", err, js)
	}
	css, err := compileFront(root, filepath.Join(root, "app.djo.style"))
	if err != nil || !strings.Contains(css, ".a {\n  color: #fff;\n}") {
		t.Fatalf("%v\n%s", err, css)
	}
}

func TestFrontErroTemLinha(t *testing.T) {
	root := frontSite(t, map[string]string{"x.djo.script": "var a = 1\nvar = 2\n"})
	_, err := compileFront(root, filepath.Join(root, "x.djo.script"))
	de, ok := err.(*djoError)
	if !ok || de.Line != 2 || !strings.Contains(de.Msg, "x.djo.script") {
		t.Fatalf("%#v", err)
	}
}

func TestFrontSemBooster(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "x.djo.script"), []byte("print 1\n"), 0o644)
	if _, err := compileFront(root, filepath.Join(root, "x.djo.script")); err == nil || !strings.Contains(err.Error(), "front não está instalado") {
		t.Fatalf("%v", err)
	}
	overlay, files, msgs := frontBuild(root, []string{"x.djo.script", "index.html"})
	if overlay != nil || len(files) != 1 || files[0] != "index.html" || len(msgs) != 1 {
		t.Fatalf("%v %v %v", overlay, files, msgs)
	}
}

func TestFrontBuild(t *testing.T) {
	root := frontSite(t, map[string]string{"a.djo.script": "print 1\n", "b.djo.style": "var x = 1\n", "index.html": "<p>"})
	overlay, files, msgs := frontBuild(root, []string{"a.djo.script", "b.djo.style", "index.html"})
	if len(msgs) != 0 || len(overlay) != 2 || strings.Join(files, ",") != "a.js,b.css,index.html" {
		t.Fatalf("%v %v %v", overlay, files, msgs)
	}
	// conflito com um .js de verdade
	_, _, msgs = frontBuild(root, []string{"a.djo.script", "a.js"})
	if len(msgs) != 1 || !strings.Contains(msgs[0], "já existe") {
		t.Fatalf("%v", msgs)
	}
	// erro de sintaxe barra o build
	os.WriteFile(filepath.Join(root, "ruim.djo.script"), []byte("var = 1\n"), 0o644)
	_, _, msgs = frontBuild(root, []string{"ruim.djo.script"})
	if len(msgs) != 1 || !strings.Contains(msgs[0], "ruim.djo.script") {
		t.Fatalf("%v", msgs)
	}
}
