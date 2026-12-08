//go:build !noweb

package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// frontSource: /app.js ou /app.css sem arquivo de verdade, mas com app.djo.script ou app.djo.style
// ao lado e o booster front instalado, devolve o caminho do fonte; senão, "".
func (s *Server) frontSource(dir, rest string) string {
	if !frontInstalled(s.root) {
		return ""
	}
	src := frontSourceOf(rest)
	if src == "" {
		return ""
	}
	full := filepath.Join(dir, filepath.FromSlash(src))
	real, err := filepath.EvalSymlinks(full)
	if err != nil || !withinRoot(s.realRoot, real) || !isFile(real) {
		return ""
	}
	return real
}

// serveFront compila o fonte e responde como JavaScript ou CSS.
func (s *Server) serveFront(w http.ResponseWriter, r *http.Request, file string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}
	ctype := "text/css; charset=utf-8"
	if frontKind(file) == "script" {
		ctype = "text/javascript; charset=utf-8"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	code, err := compileFront(s.root, file)
	if err != nil {
		metaOf(r).errCode = "front_compile"
		if s.logger != nil {
			s.logger.Printf("ERRO ao compilar %s: %v", filepath.Base(file), err)
		}
		w.Header().Del("Content-Length")
		w.WriteHeader(http.StatusInternalServerError)
		if !s.dev {
			fmt.Fprint(w, "/* 500 erro interno */")
			return
		}
		msg := strings.ReplaceAll(err.Error(), "*/", "* /")
		if frontKind(file) == "script" {
			fmt.Fprintf(w, "console.error(%q);\n", "djo: "+err.Error())
			return
		}
		fmt.Fprintf(w, "/* erro: %s */", msg)
		return
	}
	fi, _ := os.Stat(file)
	http.ServeContent(w, r, filepath.Base(frontOut(file)), fi.ModTime(), bytes.NewReader([]byte(code)))
}
