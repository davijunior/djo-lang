//go:build !noweb

package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// lock_busy sem captura vira 503 com Retry-After (pressão, não defeito); outro erro continua 500.
func TestLockBusyViraServiceUnavailable(t *testing.T) {
	d := newMap()
	d.set("key", "k")
	d.set("wait_s", int64(5))
	busy := &djoError{Code: "lock_busy", Data: d, Msg: "a trava \"k\" está ocupada"}
	s := &Server{}
	w := httptest.NewRecorder()
	s.serverError(w, httptest.NewRequest("GET", "/x", nil), busy)
	if w.Code != 503 || w.Header().Get("Retry-After") != "5" || !strings.Contains(w.Body.String(), "503") {
		t.Errorf("lock_busy: code=%d retry=%q body=%q", w.Code, w.Header().Get("Retry-After"), w.Body.String())
	}
	d.set("wait_s", int64(0))
	w = httptest.NewRecorder()
	s.serverError(w, httptest.NewRequest("GET", "/x", nil), busy)
	if w.Header().Get("Retry-After") != "1" {
		t.Errorf("espera 0 deve sugerir 1s, veio %q", w.Header().Get("Retry-After"))
	}
	w = httptest.NewRecorder()
	s.serverError(w, httptest.NewRequest("GET", "/x", nil), &djoError{Code: "outro", Msg: "x"})
	if w.Code != 500 || w.Header().Get("Retry-After") != "" {
		t.Errorf("erro comum: code=%d retry=%q", w.Code, w.Header().Get("Retry-After"))
	}
}

func TestSetcookieMaxAge(t *testing.T) {
	ts := site(t, map[string]string{
		"a.djo": "Http.setcookie:\"a\":\"1\":{\"max_age\": 3600}\nHttp.setcookie:\"b\":\"2\"\nHttp.setcookie:\"c\":\"3\":{\"max_age\": 0}\nprint \"ok\"",
		"x.djo": "Http.setcookie:\"a\":\"1\":{\"validade\": 5}\nprint \"ok\"",
		"y.djo": "Http.setcookie:\"a\":\"1\":{\"max_age\": \"1h\"}\nprint \"ok\"",
		"z.djo": "Http.setcookie:\"a\":\"1\":5\nprint \"ok\"",
	})
	res, err := ts.Client().Get(ts.URL + "/a")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	got := map[string]int{}
	for _, c := range res.Cookies() {
		got[c.Name] = c.MaxAge
	}
	if got["a"] != 3600 || got["b"] != 0 || got["c"] != -1 {
		t.Errorf("max_age: %v (esperado a=3600, b=0 sem atributo, c=-1 apagado)", got)
	}
	for _, p := range []string{"/x", "/y", "/z"} {
		if code, _, _ := get(t, ts, p); code != 500 {
			t.Errorf("%s deveria falhar (500), veio %d", p, code)
		}
	}
}
