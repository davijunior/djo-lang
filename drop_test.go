package main

import "testing"

func TestDrop(t *testing.T) {
	runPromiseCases(t, []promiseCase{
		{"lista devolve e tira", "var l = [10, 20, 30]\nprint drop:l:1\nprint l\n", "20\n[10, 30]\n", ""},
		{"primeiro e último", "var l = [1, 2, 3]\ndrop:l:0\ndrop:l:1\nprint l\n", "[2]\n", ""},
		{"mapa devolve o valor", "var m = {\"a\": 1, \"b\": 2}\nprint drop:m:\"a\"\nprint keys:m\n", "1\n[\"b\"]\n", ""},
		{"chave que não existe", "var m = {\"a\": 1}\nprint drop:m:\"z\"\nprint len:m\n", "nil\n1\n", ""},
		{"posição fora da lista", "var l = [1]\ndrop:l:5\n", "", "não existe"},
		{"posição negativa", "var l = [1]\ndrop:l:-1\n", "", "não existe"},
		{"posição não é Int", "var l = [1]\ndrop:l:\"a\"\n", "", "espera a posição"},
		{"texto não serve", "drop:\"abc\":1\n", "", "espera uma lista ou um map"},
		{"const não se altera", "const L = [1, 2]\ndrop:L:0\n", "", "constante"},
	})
}
