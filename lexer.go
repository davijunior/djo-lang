package main

import (
	"fmt"
	"strings"
	"unicode"
)

type Kind int

const (
	EOF Kind = iota
	IDENT
	INT
	FLOAT
	STRING
	TEMPLATE // texto com crase: `oi {nome}`

	// palavras-chave
	KwF
	KwVar
	KwConst
	KwPrint
	KwParams
	KwReturn
	KwTrue
	KwFalse
	KwNil
	KwArr
	KwInput
	KwCond
	KwWhile
	KwUntil
	KwEng
	KwIf
	KwElif
	KwElse
	KwMatch
	KwAnd
	KwOr
	KwNot
	KwPick
	KwStruct
	KwSonof
	KwInterface
	KwEnum
	KwFor
	KwMap
	KwAction

	// símbolos
	LBrace
	RBrace
	LBrack
	RBrack
	LParen
	RParen
	Comma
	Colon
	Plus
	Minus
	Star
	Slash
	Percent
	Assign
	Eq
	Neq
	Lt
	Gt
	Lte
	Gte
	PlusPlus
	MinusMinus
	Semi
	Coalesce
	Dot

	// só existem em templates (geradas por ParseTemplate)
	TplText
	TplEcho
	TplEnd
)

var keywords = map[string]Kind{
	"f":         KwF,
	"var":       KwVar,
	"const":     KwConst,
	"print":     KwPrint,
	"params":    KwParams,
	"return":    KwReturn,
	"true":      KwTrue,
	"false":     KwFalse,
	"nil":       KwNil,
	"arr":       KwArr,
	"input":     KwInput,
	"cond":      KwCond,
	"while":     KwWhile,
	"until":     KwUntil,
	"eng":       KwEng,
	"if":        KwIf,
	"elif":      KwElif,
	"else":      KwElse,
	"match":     KwMatch,
	"and":       KwAnd,
	"or":        KwOr,
	"not":       KwNot,
	"pick":      KwPick,
	"struct":    KwStruct,
	"sonof":     KwSonof,
	"interface": KwInterface,
	"enum":      KwEnum,
	"for":       KwFor,
	"map":       KwMap,
	"action":    KwAction,
}

// Token guarda a posição para o parser decidir blocos por indentação
// (Col) e fim de instrução por quebra de linha (First).
type Token struct {
	Kind  Kind
	Text  string
	Line  int
	Col   int
	First bool      // primeiro token da linha
	Parts []TplPart // só em TEMPLATE
}

// TplPart é um pedaço de um texto com crase: um trecho literal ou o código
// de uma expressão entre chaves (Line/Col: onde o código começa).
type TplPart struct {
	Lit    string
	Src    string
	IsExpr bool
	Line   int
	Col    int
}

// skipStr: i aponta para o caractere depois da aspa de abertura; devolve o
// índice depois da aspa de fechamento, ou -1.
func skipStr(rs []rune, i int) int {
	for i < len(rs) {
		switch rs[i] {
		case '\\':
			i += 2
			continue
		case '"':
			return i + 1
		}
		i++
	}
	return -1
}

// skipExpr: i aponta para o caractere depois de '{'; devolve o índice do '}'
// que o fecha (contando chaves e pulando textos), ou -1.
func skipExpr(rs []rune, i int) int {
	depth := 1
	for i < len(rs) {
		switch rs[i] {
		case '"':
			if i = skipStr(rs, i+1); i < 0 {
				return -1
			}
			continue
		case '`':
			if i = skipTpl(rs, i+1); i < 0 {
				return -1
			}
			continue
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return -1
}

// skipTpl: i aponta para depois da crase de abertura; devolve o índice depois
// da crase de fechamento, ou -1.
func skipTpl(rs []rune, i int) int {
	for i < len(rs) {
		switch rs[i] {
		case '\\':
			i += 2
			continue
		case '`':
			return i + 1
		case '{':
			j := skipExpr(rs, i+1)
			if j < 0 {
				return -1
			}
			i = j
		}
		i++
	}
	return -1
}

func Lex(src string) ([]Token, error) {
	rs := []rune(src)
	var toks []Token
	line, col := 1, 1
	first := true
	i := 0

	adv := func() rune {
		r := rs[i]
		i++
		if r == '\n' {
			line++
			col = 1
			first = true
		} else {
			col++
		}
		return r
	}
	push := func(k Kind, text string, l, c int, f bool) {
		toks = append(toks, Token{Kind: k, Text: text, Line: l, Col: c, First: f})
		first = false
	}

	for i < len(rs) {
		r := rs[i]
		l, c, f := line, col, first
		switch {
		case unicode.IsSpace(r):
			adv()

		case r == '/' && i+1 < len(rs) && rs[i+1] == '/':
			for i < len(rs) && rs[i] != '\n' {
				adv()
			}

		case unicode.IsDigit(r):
			st := i
			kind := INT
			for i < len(rs) && unicode.IsDigit(rs[i]) {
				adv()
			}
			if i+1 < len(rs) && rs[i] == '.' && unicode.IsDigit(rs[i+1]) {
				kind = FLOAT
				adv()
				for i < len(rs) && unicode.IsDigit(rs[i]) {
					adv()
				}
			}
			push(kind, string(rs[st:i]), l, c, f)

		case unicode.IsLetter(r) || r == '_':
			st := i
			for i < len(rs) && (unicode.IsLetter(rs[i]) || unicode.IsDigit(rs[i]) || rs[i] == '_') {
				adv()
			}
			text := string(rs[st:i])
			if k, ok := keywords[text]; ok {
				push(k, text, l, c, f)
			} else {
				push(IDENT, text, l, c, f)
			}

		case r == '"':
			adv()
			var sb strings.Builder
			closed := false
			for i < len(rs) {
				ch := adv()
				if ch == '"' {
					closed = true
					break
				}
				if ch == '\\' {
					if i >= len(rs) {
						break
					}
					e := adv()
					switch e {
					case 'n':
						sb.WriteRune('\n')
					case 't':
						sb.WriteRune('\t')
					case '"':
						sb.WriteRune('"')
					case '\\':
						sb.WriteRune('\\')
					default:
						return nil, &djoError{Line: line, Code: codeInvalidEscape, Msg: fmt.Sprintf("escape inválido '\\%c' na string (os válidos são %s)", e, validEscapes)}
					}
					continue
				}
				sb.WriteRune(ch)
			}
			if !closed {
				return nil, &djoError{Line: l, Msg: "string sem fechar"}
			}
			push(STRING, sb.String(), l, c, f)

		case r == '`':
			adv()
			var parts []TplPart
			var sb strings.Builder
			flush := func() {
				if sb.Len() > 0 {
					parts = append(parts, TplPart{Lit: sb.String()})
					sb.Reset()
				}
			}
			closed := false
			for i < len(rs) {
				ch := adv()
				if ch == '`' {
					closed = true
					break
				}
				if ch == '\\' {
					if i >= len(rs) {
						break
					}
					e := adv()
					switch e {
					case 'n':
						sb.WriteRune('\n')
					case 't':
						sb.WriteRune('\t')
					case '"', '`', '{', '}':
						sb.WriteRune(e)
					case '\\':
						sb.WriteRune('\\')
					default:
						return nil, &djoError{Line: line, Code: codeInvalidEscape, Msg: fmt.Sprintf("escape inválido '\\%c' no texto com crase (os válidos são %s)", e, validEscapesTpl)}
					}
					continue
				}
				if ch == '{' {
					sl, sc := line, col
					j := skipExpr(rs, i)
					if j < 0 {
						return nil, &djoError{Line: sl, Code: codeInterpUnclosed, Msg: "'{' sem '}' no texto com crase (para escrever uma chave literal use \\{)"}
					}
					src := string(rs[i:j])
					if strings.TrimSpace(src) == "" {
						return nil, &djoError{Line: sl, Code: codeInterpEmpty, Msg: "'{}' vazio no texto com crase (ponha uma expressão, ou \\{ \\} para chaves literais)"}
					}
					flush()
					for i < j {
						adv()
					}
					adv() // o '}'
					parts = append(parts, TplPart{Src: src, IsExpr: true, Line: sl, Col: sc})
					continue
				}
				sb.WriteRune(ch)
			}
			if !closed {
				return nil, &djoError{Line: l, Msg: "texto com crase sem fechar"}
			}
			flush()
			toks = append(toks, Token{Kind: TEMPLATE, Line: l, Col: c, First: f, Parts: parts})
			first = false

		default:
			two := ""
			if i+1 < len(rs) {
				two = string(rs[i : i+2])
			}
			twoKinds := map[string]Kind{"==": Eq, "!=": Neq, "<=": Lte, ">=": Gte, "++": PlusPlus, "--": MinusMinus, "??": Coalesce}
			if k, ok := twoKinds[two]; ok {
				adv()
				adv()
				push(k, two, l, c, f)
				continue
			}
			oneKinds := map[rune]Kind{
				'{': LBrace, '}': RBrace, '[': LBrack, ']': RBrack,
				'(': LParen, ')': RParen, ',': Comma, ':': Colon,
				'+': Plus, '-': Minus, '*': Star, '/': Slash, '%': Percent,
				'=': Assign, '<': Lt, '>': Gt, ';': Semi, '.': Dot,
			}
			k, ok := oneKinds[r]
			if !ok {
				return nil, &djoError{Line: l, Msg: fmt.Sprintf("caractere inesperado '%c'", r)}
			}
			adv()
			push(k, string(r), l, c, f)
		}
	}
	push(EOF, "", line, col, true)
	return toks, nil
}
