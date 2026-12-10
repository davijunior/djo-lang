package main

import (
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// progRecheck é de quanto em quanto tempo um arquivo já em cache é conferido de novo (stat) e a lista de arquivos
// do core/ é relida. 0 (o padrão, e o de -dev, de scripts e de testes) confere a cada uso, como sempre foi. O
// 'djo serve' sem -dev usa progRecheckServe: a edição de um arquivo vale em até esse tempo, e em troca cada
// requisição deixa de fazer um stat por arquivo do core/.
var progRecheck time.Duration

const progRecheckServe = time.Second

// Cache dos programas já interpretados (lexer + parser), por arquivo. Um arquivo
// só é lido de novo quando o horário de modificação ou o tamanho mudam, então
// editar com 'djo serve' continua valendo na hora, e o servidor não refaz o
// mesmo trabalho a cada requisição.
//
// A árvore é compartilhada entre requisições. Só a struct muda depois de
// carregada (o 'link' liga pai, campos e métodos), então cada uso recebe uma cópia
// das structs; o resto da árvore é somente leitura.

type progEntry struct {
	mod     time.Time
	size    int64
	prog    []Stmt
	checked atomic.Int64 // quando o stat conferiu o arquivo pela última vez (UnixNano)
}

var progCache sync.Map // caminho -> *progEntry

// loadProgram lê e compila um arquivo .djo (código) ou .djo.html (template).
func loadProgram(file string) ([]Stmt, error) {
	if progRecheck > 0 { // conferido há pouco: não faz o stat
		if v, ok := progCache.Load(file); ok {
			e := v.(*progEntry)
			if time.Since(time.Unix(0, e.checked.Load())) < progRecheck {
				return cloneProg(e.prog), nil
			}
		}
	}
	fi, err := os.Stat(file)
	if err != nil || !fi.Mode().IsRegular() {
		return parseFile(file) // devolve o erro de sempre
	}
	if v, ok := progCache.Load(file); ok {
		if e := v.(*progEntry); e.size == fi.Size() && e.mod.Equal(fi.ModTime()) {
			e.checked.Store(time.Now().UnixNano())
			return cloneProg(e.prog), nil
		}
	}
	prog, err := parseFile(file)
	if err != nil {
		progCache.Delete(file)
		return nil, err
	}
	e := &progEntry{mod: fi.ModTime(), size: fi.Size(), prog: prog}
	e.checked.Store(time.Now().UnixNano())
	progCache.Store(file, e)
	return cloneProg(prog), nil
}

// cloneProg copia a lista de instruções e as structs (que o interpretador altera).
func cloneProg(prog []Stmt) []Stmt {
	out := make([]Stmt, len(prog))
	for i, s := range prog {
		if sd, ok := s.(*StructDecl); ok {
			s = cloneStruct(sd)
		}
		out[i] = s
	}
	return out
}

func cloneStruct(sd *StructDecl) *StructDecl {
	c := *sd
	c.linked, c.linking, c.in, c.ParentSD = false, false, nil, nil
	c.Methods = make([]*FuncDecl, len(sd.Methods))
	c.methods = make(map[string]*FuncDecl, len(sd.methods))
	ms := make([]FuncDecl, len(sd.Methods)) // uma alocação só para todos os métodos
	for i, m := range sd.Methods {
		ms[i] = *m
		ms[i].Owner = &c
		c.Methods[i] = &ms[i]
		c.methods[ms[i].Name] = &ms[i]
	}
	return &c
}
