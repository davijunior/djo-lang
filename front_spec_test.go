//go:build !noweb && !nodb

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Os specs do booster front (boosters-oficiais-specs/front/spec) rodam num projeto com o front e o expect.
func TestSpecBoosterFront(t *testing.T) {
	front := frontDir(t)
	root := t.TempDir()
	for _, b := range []string{filepath.Join("boosters-oficiais", "expect"), front} {
		var o, e strings.Builder
		if code := boosterAdd(root, b, "local", &o, &e); code != 0 {
			t.Fatalf("booster add %s: %s %s", b, o.String(), e.String())
		}
	}
	data, err := os.ReadFile("boosters-oficiais-specs/front/spec/front_spec.djo")
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(root, "spec"), 0o755)
	if err := os.WriteFile(filepath.Join(root, "spec", "front_spec.djo"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errw := runSpec(t, root)
	if code != 0 || errw != "" || !strings.Contains(out, "0 falhas, 0 erros, 0 pulados") || strings.Contains(out, " 0 specs") {
		t.Fatalf("%d %q\n%s", code, errw, out)
	}
}
