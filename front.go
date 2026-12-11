package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Front-end em djo: o booster 'front' compila .djo.script (JavaScript) e .djo.style (CSS).
// O djo serve compila sob demanda; o djo build compila na hora de empacotar. Sem o booster
// instalado, esses arquivos são ignorados (e nunca servidos crus).

const (
	extScript = ".djo.script"
	extStyle  = ".djo.style"
	frontName = "front"
)

// frontKind diz o que o arquivo é: "script", "style" ou "".
func frontKind(file string) string {
	low := strings.ToLower(file)
	switch {
	case strings.HasSuffix(low, extScript):
		return "script"
	case strings.HasSuffix(low, extStyle):
		return "style"
	}
	return ""
}

// frontOut é o nome da saída: app.djo.script vira app.js, app.djo.style vira app.css.
func frontOut(file string) string {
	switch frontKind(file) {
	case "script":
		return file[:len(file)-len(extScript)] + ".js"
	case "style":
		return file[:len(file)-len(extStyle)] + ".css"
	}
	return file
}

// frontSourceOf é o inverso: dado app.js ou app.css, o nome do fonte que o gera.
func frontSourceOf(out string) string {
	low := strings.ToLower(out)
	switch {
	case strings.HasSuffix(low, ".js"):
		return out[:len(out)-3] + extScript
	case strings.HasSuffix(low, ".css"):
		return out[:len(out)-4] + extStyle
	}
	return ""
}

func frontInstalled(root string) bool {
	fi, err := os.Stat(filepath.Join(root, boostersDir, frontName))
	return err == nil && fi.IsDir()
}

type frontEntry struct {
	mod  time.Time
	size int64
	code string
}

var frontCache sync.Map // caminho -> *frontEntry

// compileFront compila um fonte com o booster front (cache por horário e tamanho do arquivo).
func compileFront(root, file string) (string, error) {
	kind := frontKind(file)
	if kind == "" {
		return "", fmt.Errorf("%s não é .djo.script nem .djo.style", file)
	}
	fi, err := os.Stat(file)
	if err != nil {
		return "", err
	}
	if v, ok := frontCache.Load(file); ok {
		if e := v.(*frontEntry); e.size == fi.Size() && e.mod.Equal(fi.ModTime()) {
			return e.code, nil
		}
	}
	src, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	rel, _ := filepath.Rel(root, file)
	rel = filepath.ToSlash(rel)

	in := NewInterp(io.Discard)
	in.root = root
	if !frontInstalled(root) {
		return "", &djoError{Msg: rel + ": o booster front não está instalado (djo booster add front)"}
	}
	if err := in.loadBoosters(root); err != nil {
		return "", err
	}
	in.global.set("__fonte", string(src))
	in.global.set("__nome", rel)
	prog, err := Parse("var __r = front." + kind + ":__fonte:__nome")
	if err != nil {
		return "", err
	}
	if err := in.Run(prog); err != nil {
		return "", err
	}
	rv, _ := in.global.vars.get("__r")
	r, _ := rv.(*Map)
	if r == nil {
		return "", &djoError{Msg: rel + ": o booster front não devolveu um resultado"}
	}
	if ok, _ := r.get("ok"); ok != true {
		msg, _ := r.get("erro")
		line, _ := r.get("linha")
		l, _ := line.(int64)
		return "", &djoError{Line: int(l), Msg: fmt.Sprintf("%s: %v", rel, msg)}
	}
	code, _ := r.get("code")
	s, _ := code.(string)
	frontCache.Store(file, &frontEntry{fi.ModTime(), fi.Size(), s})
	return s, nil
}

// frontBuild compila os fontes do projeto para o djo build. Devolve o conteúdo compilado
// (pelo nome de saída) e a lista de arquivos sem os fontes e com as saídas.
func frontBuild(root string, files []string) (map[string][]byte, []string, []string) {
	var sources []string
	for _, f := range files {
		if frontKind(f) != "" {
			sources = append(sources, f)
		}
	}
	if len(sources) == 0 {
		return nil, files, nil
	}
	if !frontInstalled(root) {
		var warn []string
		for _, s := range sources {
			warn = append(warn, s+": ignorado, o booster front não está instalado (djo booster add front)")
		}
		keep := files[:0:0]
		for _, f := range files {
			if frontKind(f) == "" {
				keep = append(keep, f)
			}
		}
		return nil, keep, warn
	}
	have := map[string]bool{}
	for _, f := range files {
		have[f] = true
	}
	overlay := map[string][]byte{}
	var problems []string
	for _, s := range sources {
		out := frontOut(s)
		if have[out] {
			problems = append(problems, fmt.Sprintf("%s: já existe um %s de verdade; apague um dos dois", s, out))
			continue
		}
		code, err := compileFront(root, filepath.Join(root, filepath.FromSlash(s)))
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		overlay[out] = []byte(code)
	}
	if len(problems) > 0 {
		return nil, files, problems
	}
	var keep []string
	for _, f := range files {
		if frontKind(f) == "" {
			keep = append(keep, f)
		}
	}
	for out := range overlay {
		keep = append(keep, out)
	}
	sort.Strings(keep)
	return overlay, keep, nil
}
