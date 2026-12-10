package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// coreGrande monta um projeto com n structs de 3 métodos, em 20 subpastas de core/.
func coreGrande(tb testing.TB, n int) string {
	root := tb.TempDir()
	for i := 0; i < n; i++ {
		d := filepath.Join(root, "core", fmt.Sprintf("s%02d", i%20))
		os.MkdirAll(d, 0o755)
		src := fmt.Sprintf("struct Item%d\n    id[Int]\n    nome[String]\n    f a\n        return self.nome\n    f b\n        params[x]\n        return x + self.id\n    f c\n        return 1\n", i)
		if err := os.WriteFile(filepath.Join(d, fmt.Sprintf("item%d.djo", i)), []byte(src), 0o644); err != nil {
			tb.Fatal(err)
		}
	}
	return root
}

// BenchmarkCarregaCore mede o custo de carregar um core/ de 200 arquivos a cada requisição.
func BenchmarkCarregaCore(b *testing.B) {
	for _, rc := range []time.Duration{0, progRecheckServe} {
		b.Run(fmt.Sprintf("recheck=%v", rc), func(b *testing.B) {
			prev := progRecheck
			progRecheck = rc
			defer func() { progRecheck = prev }()
			root := coreGrande(b, 200)
			NewInterp(io.Discard).loadCore(root)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := NewInterp(io.Discard).loadCore(root); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// Com o recheck ligado, uma edição vale em até esse tempo, e um arquivo novo também.
func TestCoreRecheckEdicaoVale(t *testing.T) {
	prev := progRecheck
	progRecheck = 150 * time.Millisecond
	defer func() { progRecheck = prev }()
	root := coreGrande(t, 3)
	load := func() *Interp {
		in := NewInterp(io.Discard)
		if err := in.loadCore(root); err != nil {
			t.Fatal(err)
		}
		return in
	}
	if _, ok := load().structs["Item0"]; !ok {
		t.Fatal("Item0 devia existir")
	}
	// muda o arquivo e cria outro: dentro do intervalo ainda vale o cache
	p := filepath.Join(root, "core", "s00", "item0.djo")
	os.WriteFile(p, []byte("struct Item0\n    id[Int]\n    novo[String]\n"), 0o644)
	os.WriteFile(filepath.Join(root, "core", "extra.djo"), []byte("struct Extra\n    x[Int]\n"), 0o644)
	in := load()
	if _, ok := in.structs["Extra"]; ok {
		t.Log("arquivo novo já visível (o intervalo pode ter vencido): ok")
	}
	time.Sleep(200 * time.Millisecond)
	in = load()
	if _, ok := in.structs["Extra"]; !ok {
		t.Error("arquivo novo devia valer depois do intervalo")
	}
	hasNovo := false
	for _, f := range in.structs["Item0"].Fields {
		if f.Name == "novo" {
			hasNovo = true
		}
	}
	if !hasNovo {
		t.Error("a edição devia valer depois do intervalo")
	}
}
