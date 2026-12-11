package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// A pasta core/ do projeto guarda as structs e funções do sistema (o "core do
// sistema", diferente do core da linguagem). Tudo que está nela vale em todas
// as páginas, sem require nem include. Ela só declara: código solto é erro.

// coreList guarda a lista de arquivos do core/ por pasta, para não varrer o disco a cada requisição quando
// progRecheck está ligado (a lista é relida de tempos em tempos, então arquivo novo ou apagado vale em até esse tempo).
type coreList struct {
	files []string
	at    time.Time
}

var coreLists sync.Map // pasta do core -> *coreList

// coreFiles lista os .djo do core/ (subpastas incluídas) em ordem alfabética do caminho.
func coreFiles(dir string) []string {
	if progRecheck > 0 {
		if v, ok := coreLists.Load(dir); ok {
			if l := v.(*coreList); time.Since(l.at) < progRecheck {
				return l.files
			}
		}
	}
	var files []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && strings.HasSuffix(p, ".djo") {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	if progRecheck > 0 {
		coreLists.Store(dir, &coreList{files: files, at: time.Now()})
	}
	return files
}

// loadCore registra as declarações de root/core/**/*.djo no interpretador.
func (in *Interp) loadCore(root string) error {
	if err := in.loadBoosters(root); err != nil {
		return err
	}
	dir := filepath.Join(root, "core")
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil // projeto sem core
	}
	for _, f := range coreFiles(dir) {
		prog, err := loadProgram(f)
		if err != nil {
			return coreError(root, f, err)
		}
		for _, s := range prog {
			switch d := s.(type) {
			case *FuncDecl:
				d.File, _ = filepath.Rel(root, f)
				if prev, ok := in.funcs[d.Name]; ok && prev.File != "" {
					return coreError(root, f, &djoError{Line: d.Line, Code: codeFuncDup, Msg: fmt.Sprintf("a função '%s' já existe no core (%s, linha %d); funções soltas não podem repetir o nome", d.Name, prev.File, prev.Line)})
				}
				in.funcs[d.Name] = d
			case *StructDecl:
				if err := in.declareErr(d.Name, d.Line, d, nil); err != nil {
					return coreError(root, f, err)
				}
			case *InterfaceDecl:
				if err := in.declareErr(d.Name, d.Line, nil, d); err != nil {
					return coreError(root, f, err)
				}
			case *ConstStmt:
				if err := in.addConst(in.consts, d, in.funcs); err != nil {
					return coreError(root, f, err)
				}
			default:
				return coreError(root, f, &djoError{Line: lineOf(s), Msg: "o core só declara funções, structs, interfaces e constantes (f, struct, interface e const); código solto não é permitido"})
			}
		}
	}
	return nil
}

func coreError(root, file string, err error) error {
	rel, _ := filepath.Rel(root, file)
	if de, ok := err.(*djoError); ok {
		if de.Line == 0 {
			return &djoError{Line: 0, Code: de.Code, Msg: rel + ": " + de.Msg}
		}
		return &djoError{Line: de.Line, Code: de.Code, Msg: rel + ": " + de.Msg}
	}
	return &djoError{Line: 0, Msg: rel + ": " + err.Error()}
}

func lineOf(s Stmt) int {
	switch n := s.(type) {
	case *VarStmt:
		return n.Line
	case *ConstStmt:
		return n.Line
	case *AssignStmt:
		return n.Line
	case *IfStmt:
		return n.Line
	case *MatchStmt:
		return n.Line
	case *WhileStmt:
		return n.Line
	case *UntilStmt:
		return n.Line
	case *LockStmt:
		return n.Line
	}
	return 0
}
