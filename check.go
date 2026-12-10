package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// djo check [--json] [pasta]
//
// Lê o projeto inteiro sem executá-lo e acusa o que o djo build acusa (sintaxe, core/, boosters, rotas,
// ask, agenda) mais o que só dá para ver no código: o jeito antigo do Db (o banco padrão da execução),
// que foi removido na v0.13. Sai com 1 se achar algum erro.

// Finding é um problema achado pelo djo check.
type Finding struct {
	File  string `json:"file,omitempty"`
	Line  int    `json:"line,omitempty"`
	Level string `json:"level"` // "erro"
	Code  string `json:"code,omitempty"`
	Msg   string `json:"msg"`
}

const (
	codeCheckDbOpen = "db_open_global"
	codeCheckDbCall = "db_global_call"
	codeSyntax      = "syntax"
)

func checkCmd(args []string, stdout, stderr io.Writer) int {
	set := flag.NewFlagSet("check", flag.ContinueOnError)
	set.SetOutput(stderr)
	asJSON := set.Bool("json", false, "saída em JSON (uma lista de achados)")
	if err := set.Parse(args); err != nil {
		return 2
	}
	dir := "."
	if set.NArg() > 0 {
		dir = set.Arg(0)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		fmt.Fprintf(stderr, "djo check: '%s' não é uma pasta\n", dir)
		return 1
	}
	findings, nfiles := checkDir(abs)
	if *asJSON {
		out := struct {
			OK       bool      `json:"ok"`
			Files    int       `json:"files"`
			Errors   int       `json:"errors"`
			Findings []Finding `json:"findings"`
		}{len(findings) == 0, nfiles, len(findings), findings}
		if out.Findings == nil {
			out.Findings = []Finding{}
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Fprintln(stdout, string(b))
	} else {
		for _, f := range findings {
			fmt.Fprintln(stdout, f.String())
		}
		if len(findings) == 0 {
			fmt.Fprintf(stdout, "ok: nenhum problema em %d arquivo(s)\n", nfiles)
		} else {
			fmt.Fprintf(stdout, "%d erro(s) em %d arquivo(s)\n", len(findings), nfiles)
		}
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}

func (f Finding) String() string {
	var b strings.Builder
	if f.File != "" {
		b.WriteString(f.File)
		if f.Line > 0 {
			fmt.Fprintf(&b, ":%d", f.Line)
		}
		b.WriteString(": ")
	}
	b.WriteString(f.Level)
	if f.Code != "" {
		b.WriteString(" [" + f.Code + "]")
	}
	b.WriteString(": " + f.Msg)
	return b.String()
}

// checkFiles lista os .djo e .djo.html do projeto (inclui spec/; fora ficam dist/, _saida/, node_modules/,
// pastas e arquivos ocultos e o que o .djoignore listar).
func checkFiles(dir string) ([]string, error) {
	ignore := readIgnore(dir)
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		inSpec := rel == "spec" || strings.HasPrefix(rel, "spec/")
		skip := false
		if inSpec {
			skip = strings.HasPrefix(filepath.Base(rel), ".")
		} else {
			skip = buildExcluded(rel, d, ignore)
		}
		if skip {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && (strings.HasSuffix(rel, ".djo") || strings.HasSuffix(rel, ".djo.html")) {
			files = append(files, rel)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

// checkDir faz toda a verificação e devolve os achados (em ordem) e quantos arquivos leu.
func checkDir(dir string) ([]Finding, int) {
	files, err := checkFiles(dir)
	var out []Finding
	if err != nil {
		out = append(out, Finding{Level: "erro", Msg: err.Error()})
	}
	for _, rel := range files {
		src, rerr := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if rerr != nil {
			out = append(out, Finding{File: rel, Level: "erro", Msg: rerr.Error()})
			continue
		}
		tpl := strings.HasSuffix(rel, ".djo.html")
		var toks []Token
		var lerr error
		if tpl {
			toks, lerr = lexTemplate(string(src))
		} else {
			toks, lerr = Lex(string(src))
		}
		if lerr != nil {
			ef := errFinding(rel, lerr)
			if ef.Code == "" {
				ef.Code = codeSyntax
			}
			out = append(out, ef)
			continue
		}
		if _, perr := runParser(&Parser{toks: toks, tpl: tpl}); perr != nil {
			ef := errFinding(rel, perr)
			if ef.Code == "" {
				ef.Code = codeSyntax
			}
			out = append(out, ef)
		}
		out = append(out, lintOldDb(rel, toks)...)
	}
	// o que olha o projeto como um todo: nomes do core/, boosters, rotas, ask e agenda
	if err := NewInterp(io.Discard).loadCore(dir); err != nil {
		out = append(out, errFinding("", err))
	}
	for _, p := range verifyBoosters(dir) {
		out = append(out, Finding{Level: "erro", Msg: p})
	}
	for _, err := range []error{checkRoutes(dir), checkAsk(dir), checkAgenda(dir)} {
		if err != nil {
			out = append(out, errFinding("", err))
		}
	}
	return dedupFindings(out), len(files)
}

func errFinding(file string, err error) Finding {
	f := Finding{File: file, Level: "erro", Msg: err.Error()}
	var de *djoError
	if errors.As(err, &de) {
		f.Line, f.Code, f.Msg = de.Line, de.Code, de.Msg
	}
	return f
}

// dedupFindings tira repetidos (o mesmo erro de sintaxe pode vir do arquivo e da carga do core/).
func dedupFindings(in []Finding) []Finding {
	seen := map[string]bool{}
	var out []Finding
	for _, f := range in {
		k := fmt.Sprintf("%s|%d|%s|%s", f.File, f.Line, f.Code, f.Msg)
		if f.File == "" { // a carga do core/ já põe o arquivo no começo da mensagem
			for _, o := range in {
				if o.File != "" && strings.Contains(f.Msg, o.File+": ") && strings.HasSuffix(f.Msg, o.Msg) {
					k = "dup"
				}
			}
		}
		if k == "dup" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, f)
	}
	return out
}

const dbOldRecipe = "abra o banco com var db = Db.open:\"arquivo.db\" e passe-o como 1º argumento: Db.query:db:\"SELECT ...\""

// lintOldDb acusa o jeito antigo do Db (removido na v0.13): Db.open solto, que define o banco padrão, e as
// chamadas sem o banco no 1º argumento (com o SQL literal ou sem argumento nenhum).
func lintOldDb(file string, toks []Token) []Finding {
	var out []Finding
	for i := 0; i+3 < len(toks); i++ {
		t := toks[i]
		if t.Kind != IDENT || t.Text != "Db" || toks[i+1].Kind != Dot || toks[i+2].Kind != IDENT || toks[i+3].Kind != Colon {
			continue
		}
		fn := toks[i+2].Text
		next := Token{Kind: EOF, First: true}
		if i+4 < len(toks) {
			next = toks[i+4]
		}
		noArg := next.Kind == EOF || next.First || next.Kind == RBrace || next.Kind == RParen || next.Kind == RBrack || next.Kind == Semi || next.Kind == Comma
		switch fn {
		case "open":
			if t.First {
				out = append(out, Finding{File: file, Line: t.Line, Level: "erro", Code: codeCheckDbOpen,
					Msg: "Db.open solto: o banco global foi removido (v0.13): " + dbOldRecipe})
			}
		case "query", "exec", "one", "page":
			if next.Kind == STRING || next.Kind == TEMPLATE {
				out = append(out, Finding{File: file, Line: t.Line, Level: "erro", Code: codeCheckDbCall,
					Msg: "Db." + fn + " sem o banco no 1º argumento: o banco global foi removido (v0.13): " + dbOldRecipe})
			}
		case "begin", "commit", "rollback":
			if noArg {
				out = append(out, Finding{File: file, Line: t.Line, Level: "erro", Code: codeCheckDbCall,
					Msg: "Db." + fn + " sem o banco: o banco global foi removido (v0.13); passe o banco, Db." + fn + ":db"})
			}
		}
	}
	return out
}
