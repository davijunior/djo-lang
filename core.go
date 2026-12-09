package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// A pasta core/ do projeto guarda as structs e funções do sistema (o "core do
// sistema", diferente do core da linguagem). Tudo que está nela vale em todas
// as páginas, sem require nem include. Ela só declara: código solto é erro.

// loadCore registra as declarações de root/core/**/*.djo no interpretador.
func (in *Interp) loadCore(root string) error {
	if err := in.loadBoosters(root); err != nil {
		return err
	}
	dir := filepath.Join(root, "core")
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil // projeto sem core
	}
	var files []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && strings.HasSuffix(p, ".djo") {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	for _, f := range files {
		prog, err := loadProgram(f)
		if err != nil {
			return coreError(root, f, err)
		}
		for _, s := range prog {
			switch d := s.(type) {
			case *FuncDecl:
				d.File, _ = filepath.Rel(root, f)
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
