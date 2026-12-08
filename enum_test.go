package main

import "testing"

const enumForma = `enum Forma
    Circulo
        raio[Float]
    Quadrado
        lado[Float]
    Ponto
    f descreve
        return "forma"
`

func TestEnumVariantesEMetodos(t *testing.T) {
	runPromiseCases(t, []promiseCase{
		{"campos das variantes", enumForma + "var c = Circulo:2.5\nvar q = Quadrado:3.0\nprint c.raio\nprint q.lado\n", "2.5\n3.0\n", ""},
		{"método do enum vale nas variantes", enumForma + "print (Circulo:1.0).descreve:\nprint (Ponto:).descreve:\n", "forma\nforma\n", ""},
		{"is pelo enum e pela variante", enumForma + "var c = Circulo:1.0\nprint is:c:\"Forma\"\nprint is:c:\"Circulo\"\nprint is:c:\"Quadrado\"\n", "true\ntrue\nfalse\n", ""},
		{"match casa pelo tipo", enumForma + "for{\n    each[s in [Circulo:1.0, Quadrado:2.0, Ponto:]]\n    match\n        val[s]\n        case[Circulo] print \"c\"\n        case[Quadrado] print \"q\"\n        else print \"outro\"\n}\n", "c\nq\noutro\n", ""},
		{"case com o enum casa qualquer variante", enumForma + "match\n    val[Quadrado:2.0]\n    case[Forma] print \"é forma\"\n    else print \"não\"\n", "é forma\n", ""},
		{"variável com o nome da variante vence", enumForma + "var Circulo = 5\nmatch\n    val[5]\n    case[Circulo] print \"igual\"\n    else print \"diferente\"\n", "igual\n", ""},
		{"o valor que não é objeto não casa com a variante", enumForma + "match\n    val[3]\n    case[1] print \"um\"\n    else print \"outro\"\n", "outro\n", ""},
	})
}

func TestEnumErros(t *testing.T) {
	runPromiseCases(t, []promiseCase{
		{"não se instancia o enum", enumForma + "var x = Forma:\n", "", "é um enum"},
		{"precisa de variante", "enum Vazio\n    f x\n        return 1\n", "", "pelo menos uma variante"},
		{"campo antes da variante", "enum E\n    raio[Float]\n    A\n", "", "depois do nome de uma variante"},
		{"variante repetida", "enum E\n    A\n    A\n", "", "aparece duas vezes"},
		{"variante com o nome do enum", "enum E\n    E\n", "", "mesmo nome do enum"},
		{"nome em minúscula", "enum forma\n    A\n", "", "maiúscula"},
		{"campo repetido na variante", "enum E\n    A\n        x[Int]\n        x[Int]\n", "", "aparece duas vezes"},
		{"coisa estranha dentro", "enum E\n    A\n    print 1\n", "", "só cabem variantes"},
		{"enum não é nome de variável", "var enum = 1\n", "", "palavra reservada"},
	})
}

func TestEnumNoCoreDoProjeto(t *testing.T) {
	out, err := constRun(t, map[string]string{"core/formas.djo": enumForma}, "var c = Circulo:2.0\nprint c.descreve:\nprint is:c:\"Forma\"\n")
	if err != nil || out != "forma\ntrue\n" {
		t.Fatalf("saída %q, erro %v", out, err)
	}
}
