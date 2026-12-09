package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const errcodesFreeze = "testdata/errcodes-v0.13.txt"

var snakeCode = regexp.MustCompile(`^[a-z]+(_[a-z]+)*$`)

func registryCodes() map[string]errCodeInfo {
	m := map[string]errCodeInfo{}
	for _, c := range errorCodes {
		m[c.Code] = c
	}
	return m
}

func TestCodigosRegistroBemFormado(t *testing.T) {
	seen := map[string]bool{}
	areas := map[string]bool{}
	for _, a := range errorCodeAreas {
		areas[a] = true
	}
	for _, c := range errorCodes {
		if !snakeCode.MatchString(c.Code) {
			t.Errorf("código %q fora do padrão minúsculas_com_sublinhado", c.Code)
		}
		if c.Code == codeGeneric {
			t.Errorf("%q é reservado aos erros sem código próprio e não entra no registro", c.Code)
		}
		if seen[c.Code] {
			t.Errorf("código %q repetido no registro", c.Code)
		}
		seen[c.Code] = true
		if !areas[c.Area] {
			t.Errorf("código %q com área %q que não está em errorCodeAreas", c.Code, c.Area)
		}
		if strings.TrimSpace(c.When) == "" {
			t.Errorf("código %q sem descrição", c.Code)
		}
	}
}

// Todo código que o código-fonte usa precisa estar no registro, e nenhum vai solto como texto.
func TestCodigosDoFonteEstaoNoRegistro(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	constDecl := regexp.MustCompile(`(?m)^\s*code[A-Z][A-Za-z0-9]*\s*=\s*"([^"]*)"`)
	solto := []*regexp.Regexp{
		regexp.MustCompile(`failc\([^,]+,\s*"([^"]*)"`),
		regexp.MustCompile(`Code:\s*"([^"]*)"`),
		regexp.MustCompile(`codedErr\{\s*"([^"]*)"`),
	}
	reg := registryCodes()
	used := map[string]bool{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		for _, m := range constDecl.FindAllStringSubmatch(src, -1) {
			used[m[1]] = true
		}
		for _, re := range solto {
			for _, m := range re.FindAllStringSubmatch(src, -1) {
				t.Errorf("%s: o código %q está escrito solto; use uma constante code... de errhelp.go e ponha no registro", f, m[1])
			}
		}
	}
	for c := range used {
		if c == codeGeneric {
			continue
		}
		if _, ok := reg[c]; !ok {
			t.Errorf("o código %q existe no fonte mas falta em errorCodes (errcodes.go)", c)
		}
	}
	for c := range reg {
		if !used[c] {
			t.Errorf("o código %q está no registro mas não tem constante no fonte", c)
		}
	}
}

// A doc lista exatamente os códigos do registro.
func TestCodigosDocumentados(t *testing.T) {
	b, err := os.ReadFile("docs/01-basico.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	i := strings.Index(doc, "**Códigos estáveis.**")
	if i < 0 {
		t.Fatal("docs/01-basico.md perdeu a seção '**Códigos estáveis.**'")
	}
	sec := doc[i:]
	if j := strings.Index(sec, "**Lançar um erro"); j > 0 {
		sec = sec[:j]
	}
	inDoc := map[string]bool{}
	for _, line := range strings.Split(sec, "\n") {
		if !strings.HasPrefix(line, "| `") || strings.HasPrefix(line, "| `code`") {
			continue
		}
		cell := strings.SplitN(line, "|", 3)[1]
		for _, m := range regexp.MustCompile("`([a-z_]+)`").FindAllStringSubmatch(cell, -1) {
			inDoc[m[1]] = true
		}
	}
	reg := registryCodes()
	for c := range reg {
		if !inDoc[c] {
			t.Errorf("o código %q não está na tabela de códigos estáveis de docs/01-basico.md", c)
		}
	}
	for c := range inDoc {
		if _, ok := reg[c]; !ok {
			t.Errorf("a doc lista %q, que não existe no registro", c)
		}
	}
}

// Auditoria de compatibilidade: nenhum código do congelamento da v0.13 pode sumir ou mudar de nome.
// Código novo é bem-vindo: rode DJO_UPDATE_ERRCODES=1 go test -run TestCodigosCongelados e leve o arquivo na revisão.
func TestCodigosCongelados(t *testing.T) {
	var now []string
	for _, c := range errorCodes {
		now = append(now, c.Code)
	}
	sort.Strings(now)
	if os.Getenv("DJO_UPDATE_ERRCODES") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(errcodesFreeze, []byte(strings.Join(now, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(errcodesFreeze)
	if err != nil {
		t.Fatal(err)
	}
	reg := registryCodes()
	frozen := map[string]bool{}
	for _, c := range strings.Fields(string(b)) {
		frozen[c] = true
		if _, ok := reg[c]; !ok {
			t.Errorf("o código estável %q sumiu ou mudou de nome (códigos não se removem nem se renomeiam)", c)
		}
	}
	for _, c := range now {
		if !frozen[c] {
			t.Errorf("código novo %q: acrescente-o a %s (DJO_UPDATE_ERRCODES=1) para congelá-lo", c, errcodesFreeze)
		}
	}
}
