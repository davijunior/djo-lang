package main

import "sort"

// Reflexão de tipos declarados: Carro.methods, Carro.fields e Cor.variants.
//
// Valem só com o NOME de uma struct, interface ou enum (o nome de uma variável que o esconda vence). Não valem em
// instâncias, para não colidir com um campo do usuário chamado "methods". Devolvem listas novas a cada chamada:
//
//	Carro.fields   -> [{"name": "marca", "type": "String"}, ...]   (na ordem da declaração, pai primeiro)
//	Carro.methods  -> [{"name": "ligar", "params": [{"name": "n", "type": "Int"}]}, ...]  (em ordem alfabética,
//	                  com os herdados e os de structs incluídas)
//	Cor.variants   -> ["Vermelho", "Azul"]   (só enum)
//
// Interface aceita só methods (os métodos que ela exige). type vazio sai como "Any".

// reflectProps são os nomes reservados na frente do nome de um tipo.
var reflectProps = map[string]bool{"methods": true, "fields": true, "variants": true}

// typeReflect devolve (valor, true) se x.name é uma consulta de reflexão sobre um tipo declarado.
func (in *Interp) typeReflect(x Expr, name string, env *Env, line int) (any, bool) {
	id, ok := x.(*Ident)
	if !ok || !reflectProps[name] {
		return nil, false
	}
	if _, shadow := env.get(id.Name); shadow {
		return nil, false
	}
	if sd, ok := in.structs[id.Name]; ok {
		in.link(sd, line)
		switch name {
		case "fields":
			return fieldsOf(sd), true
		case "methods":
			return in.methodsOf(sd), true
		default:
			if !sd.Enum {
				fail(line, "'%s' não é um enum; 'variants' só vale em enum", sd.Name)
			}
			out := &Array{}
			for _, v := range sd.Variants {
				out.Items = append(out.Items, v)
			}
			return out, true
		}
	}
	if idecl, ok := in.interfaces[id.Name]; ok {
		if name != "methods" {
			fail(line, "'%s' é uma interface; só '.methods' vale nela", idecl.Name)
		}
		out := &Array{}
		for _, m := range idecl.Methods {
			out.Items = append(out.Items, methodInfo(m))
		}
		return out, true
	}
	return nil, false
}

func typeOrAny(t string) string {
	if t == "" {
		return "Any"
	}
	return t
}

func fieldsOf(sd *StructDecl) *Array {
	out := &Array{}
	for _, f := range sd.Fields {
		m := newMap()
		m.set("name", f.Name)
		m.set("type", typeOrAny(f.Type))
		out.Items = append(out.Items, m)
	}
	return out
}

func methodInfo(fd *FuncDecl) *Map {
	m := newMap()
	m.set("name", fd.Name)
	ps := &Array{}
	for _, p := range fd.Params {
		pm := newMap()
		pm.set("name", p.Name)
		pm.set("type", typeOrAny(p.Type))
		ps.Items = append(ps.Items, pm)
	}
	m.set("params", ps)
	return m
}

// methodsOf junta os métodos da struct (próprios e herdados) com os promovidos das structs incluídas.
func (in *Interp) methodsOf(sd *StructDecl) *Array {
	all := map[string]*FuncDecl{}
	var walk func(s *StructDecl, depth int)
	walk = func(s *StructDecl, depth int) {
		if depth > 10 {
			return
		}
		in.link(s, s.Line)
		for _, f := range s.Fields {
			if f.Embed {
				if e, ok := in.structs[f.Type]; ok {
					walk(e, depth+1)
				}
			}
		}
		for k, m := range s.methods { // os da própria struct vencem os promovidos
			all[k] = m
		}
	}
	walk(sd, 0)
	names := make([]string, 0, len(all))
	for k := range all {
		names = append(names, k)
	}
	sort.Strings(names)
	out := &Array{}
	for _, k := range names {
		out.Items = append(out.Items, methodInfo(all[k]))
	}
	return out
}
