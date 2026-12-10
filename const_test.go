package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// constRun roda um programa com core/ opcional e devolve a saída e o erro (da carga, da análise ou da execução).
func constRun(t *testing.T, core map[string]string, src string) (string, error) {
	t.Helper()
	root := t.TempDir()
	for name, c := range core {
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c), 0o644)
	}
	var out bytes.Buffer
	in := NewInterp(&out)
	in.root = root
	if err := in.loadCore(root); err != nil {
		return out.String(), err
	}
	prog, err := Parse(src)
	if err != nil {
		return out.String(), err
	}
	err = in.Run(prog)
	return out.String(), err
}

func codeOf(err error) string {
	var de *djoError
	if errors.As(err, &de) {
		return de.Code
	}
	return ""
}

func TestConstLeituraEContas(t *testing.T) {
	out, err := constRun(t, nil, "const DIA = 24 * 60 * 60\nconst NOME = \"djo\"\nconst DOBRO = DIA * 2\nprint DIA\nprint DOBRO\nprint NOME + \"!\"\n")
	if err != nil || out != "86400\n172800\ndjo!\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestConstComCraseEMatch(t *testing.T) {
	out, err := constRun(t, nil, "const LIM = 3\nprint `limite {LIM}`\nvar r = 0\nmatch\n    val[LIM]\n    case[3]\n        r = 1\nprint r\n")
	if err != nil || !strings.HasPrefix(out, "limite 3\n") {
		t.Fatalf("%q %v", out, err)
	}
}

func TestConstNaoReatribui(t *testing.T) {
	for _, src := range []string{"const A = 1\nA = 2\n", "const A = 1\nA++\n"} {
		_, err := constRun(t, nil, src)
		if codeOf(err) != codeConstAssign {
			t.Errorf("%q: código %q, erro %v", src, codeOf(err), err)
		}
	}
}

func TestConstListaEMapaNaoSeAlteram(t *testing.T) {
	for nome, src := range map[string]string{
		"índice":        "const L = [1, 2]\nL[0] = 9\n",
		"mapa":          "const M = {\"a\": 1}\nM[\"a\"] = 2\n",
		"push":          "const L = [1]\npush:L:2\n",
		"del":           "const M = {\"a\": 1}\ndel:M:\"a\"\n",
		"mapa aninhado": "const M = {\"a\": [1]}\nM[\"a\"][0] = 2\n",
	} {
		_, err := constRun(t, nil, src)
		if codeOf(err) != codeConstAssign {
			t.Errorf("%s: código %q, erro %v", nome, codeOf(err), err)
		}
	}
}

func TestConstLeituraDeListaEhCopia(t *testing.T) {
	src := "const L = [1, 2]\nf mexe\n    params[x]\n    x[0] = 99\n    return x\nvar c = mexe:L\nprint c[0]\nprint L[0]\n"
	out, err := constRun(t, nil, src)
	if err != nil || out != "99\n1\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestConstSoValoresFixos(t *testing.T) {
	for _, src := range []string{"const T = Time.now:\n", "const T = len:\"abc\"\n", "const T = input\n", "f g\n    return 1\nconst T = g:\n"} {
		_, err := constRun(t, nil, src)
		if codeOf(err) != codeConstNotConst {
			t.Errorf("%q: código %q, erro %v", src, codeOf(err), err)
		}
	}
}

func TestConstDuplicadaESombra(t *testing.T) {
	if _, err := constRun(t, nil, "const A = 1\nconst A = 2\n"); codeOf(err) != codeConstDup {
		t.Errorf("duplicada: %q %v", codeOf(err), err)
	}
	if _, err := constRun(t, nil, "const A = 1\nvar A = 2\n"); codeOf(err) != codeConstDup {
		t.Errorf("var depois da const no mesmo bloco: %q %v", codeOf(err), err)
	}
	core := map[string]string{"core/c.djo": "const LIM = 5\n"}
	if _, err := constRun(t, core, "var LIM = 1\n"); codeOf(err) != codeConstShadow {
		t.Errorf("var com nome de const do core: %q", codeOf(err))
	}
	core["core/f.djo"] = "f usa\n    params[LIM]\n    return LIM\n"
	if _, err := constRun(t, core, "print usa:1\n"); codeOf(err) != codeConstShadow {
		t.Errorf("parâmetro com nome de const: %q", codeOf(err))
	}
}

func TestConstNoCoreValeEmTodoOProjetoEForaDeOrdem(t *testing.T) {
	core := map[string]string{
		"core/a.djo": "const TOTAL = LIMITE * 2\n",
		"core/b.djo": "const LIMITE = 50\n\nf quanto\n    return TOTAL + LIMITE\n",
	}
	out, err := constRun(t, core, "print quanto:\nprint TOTAL\n")
	if err != nil || out != "150\n100\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestConstCoreErros(t *testing.T) {
	if _, err := constRun(t, map[string]string{"core/a.djo": "const A = B\nconst B = A\n"}, "print A\n"); codeOf(err) != codeConstCycle {
		t.Errorf("ciclo: %q %v", codeOf(err), err)
	}
	if _, err := constRun(t, map[string]string{"core/a.djo": "const A = 1\n", "core/b.djo": "const A = 2\n"}, "print A\n"); codeOf(err) != codeConstDup {
		t.Errorf("duplicada entre arquivos: %q %v", codeOf(err), err)
	}
	if _, err := constRun(t, map[string]string{"core/a.djo": "f A\n    return 1\nconst A = 2\n"}, "print 1\n"); codeOf(err) != codeConstDup {
		t.Errorf("const com nome de função: %q %v", codeOf(err), err)
	}
	_, err := constRun(t, map[string]string{"core/a.djo": "const A = 1\nA = 2\n"}, "print 1\n")
	if err == nil {
		t.Errorf("código solto no core deveria continuar recusado")
	}
}

func TestConstDentroDeFuncaoEDoPromise(t *testing.T) {
	out, err := constRun(t, nil, "f g\n    const K = 7\n    return K + 1\nprint g:\nvar p = promise{\n    return g:\n}success{\n    [d]\n    return d * 2\n}\nprint p\n")
	if err != nil || out != "8\n16\n" {
		t.Fatalf("%q %v", out, err)
	}
	if _, err := constRun(t, nil, "f g\n    const K = 7\n    K = 8\n    return K\nprint g:\n"); codeOf(err) != codeConstAssign {
		t.Errorf("reatribuir const local: %q %v", codeOf(err), err)
	}
}

func TestConstNomeInexistenteSugereConstante(t *testing.T) {
	_, err := constRun(t, map[string]string{"core/c.djo": "const LIMITE = 5\n"}, "print LIMTE\n")
	if codeOf(err) != codeUnknownName || !strings.Contains(err.Error(), "LIMITE") {
		t.Errorf("%q %v", codeOf(err), err)
	}
}

func TestConstDoBoosterEhPrivada(t *testing.T) {
	root := t.TempDir()
	mkBooster(t, root, "mat", `{"nome":"mat","versao":"1.0.0","descricao":"t"}`, map[string]string{
		"main.djo": "const PI2 = 6\n\nf area\n    params[r]\n    return PI2 * r\n",
	})
	out, err := runWith(t, root, "print mat.area:2\n")
	if err != nil || out != "12\n" {
		t.Fatalf("%q %v", out, err)
	}
	if _, err := runWith(t, root, "print PI2\n"); codeOf(err) != codeUnknownName {
		t.Errorf("o projeto não enxerga a constante do booster: %q %v", codeOf(err), err)
	}
	// o projeto tem uma constante com o mesmo nome: cada mundo usa a sua
	os.MkdirAll(filepath.Join(root, "core"), 0o755)
	os.WriteFile(filepath.Join(root, "core", "c.djo"), []byte("const PI2 = 1000\n"), 0o644)
	out, err = runWith(t, root, "print mat.area:2\nprint PI2\n")
	if err != nil || out != "12\n1000\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestConstNoReplPodeRedeclarar(t *testing.T) {
	out := runRepl(t, "const A = 1\nconst A = 2\nprint A\nA = 3\n")
	if !strings.Contains(out, "2\n") || !strings.Contains(out, "const_assign") && !strings.Contains(out, "constante") {
		t.Errorf("%q", out)
	}
}

func TestConstPalavraReservada(t *testing.T) {
	if _, err := constRun(t, nil, "var const = 1\n"); err == nil {
		t.Errorf("const deve ser palavra reservada")
	}
}

// As variáveis de laço e os parâmetros do success/error também não escondem uma const do core/.
func TestConstSombraEmLacoEClausulas(t *testing.T) {
	core := map[string]string{"core/c.djo": "const LIM = 5\n"}
	casos := map[string]string{
		"each com um nome":     "for{ each[LIM in [1, 2]]\n    print LIM\n}\n",
		"each valor do mapa":   "for{ each[k, LIM in {\"a\": 1}]\n    print k\n}\n",
		"each chave do mapa":   "for{ each[LIM, v in {\"a\": 1}]\n    print v\n}\n",
		"each em texto":        "for{ each[LIM in \"ab\"]\n    print LIM\n}\n",
		"parâmetro do success": "promise{ return 1 } success{ [LIM] print LIM }\n",
		"parâmetro do error":   "promise{ reject:\"x\" } error{ [LIM] print LIM }\n",
	}
	for nome, src := range casos {
		if _, err := constRun(t, core, src); codeOf(err) != codeConstShadow {
			t.Errorf("%s: esperava const_shadow, veio %q (%v)", nome, codeOf(err), err)
		}
	}
	// nome diferente continua valendo, e a const segue legível fora do laço
	out, err := constRun(t, core, "for{ each[x in [1, 2]]\n    print x + LIM\n}\n")
	if err != nil || strings.TrimSpace(out) != "6\n7" {
		t.Errorf("laço normal: %q %v", out, err)
	}
	// until: o início do laço também não esconde a const, e o laço normal segue valendo
	if _, err := constRun(t, core, "until{ eng[LIM = 0 ; LIM == 2 ; LIM++]\n    print LIM\n}\n"); codeOf(err) != codeConstShadow {
		t.Errorf("until com nome de const: %q %v", codeOf(err), err)
	}
	if out, err := constRun(t, core, "until{ eng[i = 0 ; i == 2 ; i++]\n    print i\n}\n"); err != nil || strings.TrimSpace(out) != "0\n1" {
		t.Errorf("until normal: %q %v", out, err)
	}
}
