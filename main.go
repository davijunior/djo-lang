package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	if zr, f, exe := openSelf(); zr != nil {
		os.Exit(runEmbedded(zr, f, exe, os.Args[1:])) // este executável é um app djo
	}
	if len(os.Args) >= 2 && os.Args[1] == "build" {
		os.Exit(buildCmd(os.Args[2:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "new" {
		os.Exit(newCmd(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) >= 2 && os.Args[1] == "booster" {
		os.Exit(boosterCmd(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) >= 2 && os.Args[1] == "agent" {
		os.Exit(agentMain(os.Args[2:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "check" {
		os.Exit(checkCmd(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) >= 2 && os.Args[1] == "spec" {
		os.Exit(specMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) >= 2 && os.Args[1] == "crypto" {
		os.Exit(cryptoMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) >= 2 && os.Args[1] == "jobs" {
		os.Exit(jobsMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) >= 2 && os.Args[1] == "ask" {
		os.Exit(askMain(os.Args[2:]))
	}
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println(versionInfo())
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "serve" {
		os.Exit(serveCmd(os.Args[2:]))
	}
	if len(os.Args) > 2 || (len(os.Args) == 2 && (os.Args[1] == "-h" || os.Args[1] == "--help")) {
		fmt.Fprintln(os.Stderr, "uso: djo [arquivo.djo | arquivo.djo.html]\n     djo version\n     djo new [-modelo site|script|iot] pasta\n     djo booster list|add pasta|remove nome|verify\n     djo build [-o app] [-runtime djo-de-outra-maquina] [pasta]\n     djo check [--json] [pasta]\n     djo serve [-addr host:porta] [-dev] [pasta]\n     djo agent [-raw] [-post '{...}'] endereço\n     djo ask [--json] [--page N] site \"pergunta\"\n     djo spec [-e filtro] [--json] [--lang en] [--seed N] [pasta | arquivo_spec.djo]\n  sem argumentos abre o REPL")
		os.Exit(2)
	}
	if len(os.Args) == 2 {
		os.Exit(runFile(os.Args[1]))
	}
	repl()
}

// version é carimbada nos releases (-ldflags "-X main.version=v0.1.0").
var version = "dev"

// versionInfo diz qual perfil de build é este binário.
func versionInfo() string {
	profile := "full"
	switch {
	case !hasWeb && !hasDB && !hasNet:
		profile = "nano"
	case !hasWeb && !hasDB:
		profile = "tiny"
	case !hasDB:
		profile = "lite"
	case !hasWeb:
		profile = "noweb"
	}
	yn := func(b bool) string {
		if b {
			return "sim"
		}
		return "não"
	}
	return fmt.Sprintf("djo %s (perfil %s) %s/%s — servidor web: %s, banco SQLite: %s, Http.get/post: %s", version, profile, runtime.GOOS, runtime.GOARCH, yn(hasWeb), yn(hasDB), yn(hasNet))
}

func runFile(path string) int {
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error()+errTrace(err))
		return 1
	}
	var prog []Stmt
	if isTemplate(path) {
		prog, err = ParseTemplate(string(src))
	} else {
		prog, err = Parse(string(src))
	}
	if err == nil {
		in := NewInterp(os.Stdout)
		in.root = filepath.Dir(path)
		if err = in.loadCore(in.root); err == nil {
			err = in.Run(prog)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error()+errTrace(err))
		return 1
	}
	return 0
}

// REPL: uma linha por vez; começando com 'f', 'while', 'until', 'if' ou 'match', lê o bloco até uma linha em
// branco ou até uma linha sem recuo que não continue o bloco (veja blockContinues).
func repl() {
	in := NewInterp(os.Stdout)
	in.Echo = true
	replRun(in, os.Stdout)
}

func replRun(in *Interp, w io.Writer) {
	fmt.Fprintln(w, "djo — digite código, ctrl+d para sair")
	pending, havePending := "", false // a linha sem recuo que encerrou o bloco anterior já é a próxima entrada
	for {
		var src string
		if havePending {
			src, havePending = pending, false
		} else {
			fmt.Fprint(w, "> ")
			line, ok := in.readLine()
			if !ok {
				fmt.Fprintln(w)
				return
			}
			src = line
		}
		if multiline(src) {
			for {
				fmt.Fprint(w, "… ")
				line, ok := in.readLine()
				if !ok || strings.TrimSpace(line) == "" {
					break
				}
				if !blockContinues(src, line) {
					pending, havePending = line, true
					break
				}
				src += "\n" + line
			}
		}
		prog, err := Parse(src)
		if err == nil {
			err = in.Run(prog)
		}
		if err != nil {
			fmt.Fprintln(w, err)
		}
	}
}

// blockContinues diz se a linha digitada continua o bloco em andamento. Uma linha com recuo continua; uma sem
// recuo encerra o bloco (e vira a próxima entrada), exceto dentro de chaves abertas, em '}' e nas palavras que
// continuam um bloco no mesmo nível (elif, else, success, error, finally).
func blockContinues(src, line string) bool {
	if line[0] == ' ' || line[0] == '\t' || line[0] == '}' {
		return true
	}
	if braceDepth(src) > 0 {
		return true
	}
	word := line
	if i := strings.IndexFunc(line, func(r rune) bool { return !(r >= 'a' && r <= 'z') }); i >= 0 {
		word = line[:i]
	}
	switch word {
	case "elif", "else", "success", "error", "finally":
		return true
	}
	return false
}

// braceDepth conta as chaves ainda abertas em src, ignorando textos entre aspas e comentários //.
func braceDepth(src string) int {
	depth, inStr := 0, false
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case inStr:
			if c == '\\' {
				i++
			} else if c == '"' {
				inStr = false
			}
		case c == '"':
			inStr = true
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '{':
			depth++
		case c == '}':
			depth--
		}
	}
	return depth
}

func multiline(src string) bool {
	w := strings.Fields(src)
	if len(w) == 0 {
		return false
	}
	switch strings.TrimRight(strings.SplitN(w[0], "{", 2)[0], " ") {
	case "f", "while", "until", "for", "if", "match", "struct", "interface", "action":
		return true
	}
	return false
}
