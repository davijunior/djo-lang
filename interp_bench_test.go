package main

import (
	"io"
	"testing"
)

// benchProg parseia uma vez e roda b.N vezes (mede só a execução da árvore).
func benchProg(b *testing.B, src string) {
	prog, err := Parse(src)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := NewInterp(io.Discard).Run(prog); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkLacoComChamada: 1000 voltas, cada uma com uma chamada de função e uma soma.
func BenchmarkLacoComChamada(b *testing.B) {
	benchProg(b, `f dobro
    params[n]
    return n * 2
var t = 0
for{ each[i in range:0:1000] t = t + (dobro:i) }
`)
}

// BenchmarkLacoComIf: 1000 voltas com if/else (cada ramo é um bloco).
func BenchmarkLacoComIf(b *testing.B) {
	benchProg(b, `var t = 0
for{ each[i in range:0:1000]
    if{ cond[i > 500] t = t + 1 } else{ t = t + 2 }
}
`)
}

// BenchmarkRecursao: fib(18).
func BenchmarkRecursao(b *testing.B) {
	benchProg(b, `f fib
    params[n]
    if{ cond[n < 2] return n }
    return (fib:n - 1) + (fib:n - 2)
var r = fib:18
`)
}
