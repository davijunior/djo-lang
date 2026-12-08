//go:build !noweb

package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFrontServe(t *testing.T) {
	root := frontSite(t, map[string]string{
		"app.djo.script":    "print 1\n",
		"app.djo.style":     "rule{\n    sel[\"p\"]\n    margin:0\n}\n",
		"real.js":           "// de verdade",
		"real.djo.script":   "print 2\n",
		"ruim.djo.script":   "var = 1\n",
		"sub/pag.djo.style": "var a = 1\n",
	})
	srv, err := NewServer(root, true)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	st, body, h := get(t, ts, "/app.js")
	if st != 200 || !strings.Contains(body, "console.log(1);") || !strings.HasPrefix(h.Get("Content-Type"), "text/javascript") {
		t.Fatalf("%d %q %v", st, body, h)
	}
	st, body, h = get(t, ts, "/app.css")
	if st != 200 || !strings.Contains(body, "p {\n  margin: 0;\n}") || !strings.HasPrefix(h.Get("Content-Type"), "text/css") {
		t.Fatalf("%d %q %v", st, body, h)
	}
	if st, body, _ = get(t, ts, "/real.js"); st != 200 || body != "// de verdade" {
		t.Fatalf("o arquivo de verdade deve vencer: %d %q", st, body)
	}
	if st, _, _ = get(t, ts, "/sub/pag.css"); st != 200 {
		t.Fatalf("subpasta: %d", st)
	}
	for _, p := range []string{"/app.djo.script", "/app.djo.style", "/APP.DJO.SCRIPT"} {
		if st, _, _ = get(t, ts, p); st != 404 {
			t.Fatalf("%s cru deveria dar 404, deu %d", p, st)
		}
	}
	st, body, _ = get(t, ts, "/ruim.js")
	if st != 500 || !strings.Contains(body, "ruim.djo.script") {
		t.Fatalf("%d %q", st, body)
	}
	if st, _, _ = get(t, ts, "/nada.js"); st != 404 {
		t.Fatalf("%d", st)
	}
}

func TestFrontServeSemBooster(t *testing.T) {
	ts := site(t, map[string]string{"app.djo.script": "print 1\n"})
	if st, _, _ := get(t, ts, "/app.js"); st != 404 {
		t.Fatalf("sem o booster não compila: %d", st)
	}
	if st, _, _ := get(t, ts, "/app.djo.script"); st != 404 {
		t.Fatalf("%d", st)
	}
}

func TestFrontServeComRotas(t *testing.T) {
	root := frontSite(t, map[string]string{
		"rotas.djo":            "Route.static:\"/assets\":\"publico\"\n",
		"publico/x.djo.script": "print 3\n",
	})
	srv, err := NewServer(root, true)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	if st, body, _ := get(t, ts, "/assets/x.js"); st != 200 || !strings.Contains(body, "console.log(3);") {
		t.Fatalf("%d %q", st, body)
	}
	if st, _, _ := get(t, ts, "/assets/x.djo.script"); st != 404 {
		t.Fatalf("%d", st)
	}
}
