package main

import "testing"

const reflTipos = `struct Veiculo{
    placa[String]
    f descrever
        return "v"
    f ligar
        return 1
}

struct Motor{
    cv[Int] = 100
    f acelerar
        params[n[Int], modo]
        return n
}

struct Carro sonof Veiculo{
    Motor
    portas[Int] = 4
    f descrever
        return "c"
}

interface Pagavel{
    f preco
    f desconto
        params[pct[Int]]
}
`

func TestReflexaoDeTipos(t *testing.T) {
	runPromiseCases(t, []promiseCase{
		{"campos na ordem, pai primeiro", reflTipos + "var fs = Carro.fields\nfor{ each[f2 in fs]\n    print f2[\"name\"] + \":\" + f2[\"type\"]\n}\n", "placa:String\nMotor:Motor\nportas:Int\n", ""},
		{"métodos: próprios, herdados e promovidos, em ordem", reflTipos + "for{ each[m in Carro.methods]\n    print m[\"name\"]\n}\n", "acelerar\ndescrever\nligar\n", ""},
		{"parâmetros e tipo vazio vira Any", reflTipos + "var ms = Motor.methods\nvar ps = ms[0][\"params\"]\nprint ps[0][\"name\"] + \":\" + ps[0][\"type\"]\nprint ps[1][\"name\"] + \":\" + ps[1][\"type\"]\n", "n:Int\nmodo:Any\n", ""},
		{"com os dois pontos também vale", reflTipos + "print len:(Carro.methods:)\n", "3\n", ""},
		{"interface lista o que exige", reflTipos + "for{ each[m in Pagavel.methods]\n    print m[\"name\"] + \" \" + (str:(len:m[\"params\"]))\n}\n", "preco 0\ndesconto 1\n", ""},
		{"enum lista as variantes e os métodos", enumForma + "print Forma.variants\nprint (Forma.methods)[0][\"name\"]\nprint len:(Circulo.fields)\n", "[\"Circulo\", \"Quadrado\", \"Ponto\"]\ndescreve\n1\n", ""},
		{"devolve cópia nova a cada vez", reflTipos + "var a = Carro.fields\npush:a:1\nprint len:(Carro.fields)\n", "3\n", ""},
		{"variável com o nome do tipo vence", reflTipos + "var Carro = {\"fields\": 7}\nprint Carro[\"fields\"]\n", "7\n", ""},
		{"campo do usuário chamado methods não é afetado", "struct Dado{\n    methods[Int]\n}\nvar d = Dado:5\nprint d.methods\n", "5\n", ""},
		{"variants fora de enum", reflTipos + "print Carro.variants\n", "", "só vale em enum"},
		{"interface só tem methods", reflTipos + "print Pagavel.fields\n", "", "só '.methods' vale"},
	})
}
