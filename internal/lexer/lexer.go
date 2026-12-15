package lexer

import (
	"unicode"

	"github.com/radnyx/c2go/internal/token"
)

// Lexer tokenizes preprocessed C source code.
type Lexer struct {
	file string
	src  string
	pos  int
	line int
	col  int
}

// New creates a new Lexer for the given source string.
func New(file, src string) *Lexer {
	return &Lexer{
		file: file,
		src:  src,
		pos:  0,
		line: 1,
		col:  1,
	}
}

// Tokenize scans all tokens from the input, ending with EOF.
func (l *Lexer) Tokenize() []token.Token {
	var tokens []token.Token
	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == token.EOF {
			break
		}
	}
	return tokens
}

func (l *Lexer) curPos() token.Pos {
	return token.Pos{File: l.file, Line: l.line, Col: l.col}
}

func (l *Lexer) peek() byte {
	if l.pos >= len(l.src) {
		return 0
	}
	return l.src[l.pos]
}

func (l *Lexer) peekNext() byte {
	if l.pos+1 >= len(l.src) {
		return 0
	}
	return l.src[l.pos+1]
}

func (l *Lexer) peekAt(offset int) byte {
	i := l.pos + offset
	if i >= len(l.src) {
		return 0
	}
	return l.src[i]
}

func (l *Lexer) advance() byte {
	if l.pos >= len(l.src) {
		return 0
	}
	ch := l.src[l.pos]
	l.pos++
	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return ch
}

func (l *Lexer) skipWhitespaceAndComments() {
	for l.pos < len(l.src) {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' || ch == '\v' || ch == '\f' {
			l.advance()
			continue
		}
		if ch == '/' && l.peekNext() == '/' {
			for l.pos < len(l.src) && l.peek() != '\n' {
				l.advance()
			}
			continue
		}
		if ch == '/' && l.peekNext() == '*' {
			l.advance()
			l.advance()
			for l.pos < len(l.src) {
				if l.peek() == '*' && l.peekNext() == '/' {
					l.advance()
					l.advance()
					break
				}
				l.advance()
			}
			continue
		}
		break
	}
}

// NextToken returns the next token from the source.
func (l *Lexer) NextToken() token.Token {
	l.skipWhitespaceAndComments()
	if l.pos >= len(l.src) {
		return token.Token{Type: token.EOF, Pos: l.curPos()}
	}

	pos := l.curPos()
	ch := l.advance()

	// Identifiers and keywords
	if isIdentStart(ch) {
		start := l.pos - 1
		for l.pos < len(l.src) && isIdentPart(l.peek()) {
			l.advance()
		}
		lit := l.src[start:l.pos]
		// Check for wide/utf string or char prefixes like L"..." or u"..."
		if (lit == "L" || lit == "u" || lit == "U" || lit == "u8") && (l.peek() == '"' || l.peek() == '\'') {
			q := l.advance()
			if q == '"' {
				return token.Token{Type: token.STRING, Lit: l.readQuoted('"'), Pos: pos}
			}
			return token.Token{Type: token.CHAR, Lit: l.readQuoted('\''), Pos: pos}
		}
		return token.Token{Type: token.LookupIdent(lit), Lit: lit, Pos: pos}
	}

	// Numbers
	if isDigit(ch) || (ch == '.' && isDigit(l.peek())) {
		return l.readNumber(ch, pos)
	}

	// String literal
	if ch == '"' {
		return token.Token{Type: token.STRING, Lit: l.readQuoted('"'), Pos: pos}
	}

	// Char literal
	if ch == '\'' {
		return token.Token{Type: token.CHAR, Lit: l.readQuoted('\''), Pos: pos}
	}

	// Operators & punctuation
	switch ch {
	case '+':
		if l.peek() == '+' {
			l.advance()
			return token.Token{Type: token.INC, Lit: "++", Pos: pos}
		}
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.PLUS_EQ, Lit: "+=", Pos: pos}
		}
		return token.Token{Type: token.PLUS, Lit: "+", Pos: pos}
	case '-':
		if l.peek() == '-' {
			l.advance()
			return token.Token{Type: token.DEC, Lit: "--", Pos: pos}
		}
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.MINUS_EQ, Lit: "-=", Pos: pos}
		}
		if l.peek() == '>' {
			l.advance()
			return token.Token{Type: token.ARROW, Lit: "->", Pos: pos}
		}
		return token.Token{Type: token.MINUS, Lit: "-", Pos: pos}
	case '*':
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.STAR_EQ, Lit: "*=", Pos: pos}
		}
		return token.Token{Type: token.STAR, Lit: "*", Pos: pos}
	case '/':
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.SLASH_EQ, Lit: "/=", Pos: pos}
		}
		return token.Token{Type: token.SLASH, Lit: "/", Pos: pos}
	case '%':
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.PERCENT_EQ, Lit: "%=", Pos: pos}
		}
		return token.Token{Type: token.PERCENT, Lit: "%", Pos: pos}
	case '&':
		if l.peek() == '&' {
			l.advance()
			return token.Token{Type: token.AND, Lit: "&&", Pos: pos}
		}
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.AMP_EQ, Lit: "&=", Pos: pos}
		}
		return token.Token{Type: token.AMP, Lit: "&", Pos: pos}
	case '|':
		if l.peek() == '|' {
			l.advance()
			return token.Token{Type: token.OR, Lit: "||", Pos: pos}
		}
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.PIPE_EQ, Lit: "|=", Pos: pos}
		}
		return token.Token{Type: token.PIPE, Lit: "|", Pos: pos}
	case '^':
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.CARET_EQ, Lit: "^=", Pos: pos}
		}
		return token.Token{Type: token.CARET, Lit: "^", Pos: pos}
	case '~':
		return token.Token{Type: token.TILDE, Lit: "~", Pos: pos}
	case '!':
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.NE, Lit: "!=", Pos: pos}
		}
		return token.Token{Type: token.BANG, Lit: "!", Pos: pos}
	case '=':
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.EQ, Lit: "==", Pos: pos}
		}
		return token.Token{Type: token.ASSIGN, Lit: "=", Pos: pos}
	case '<':
		if l.peek() == '<' {
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return token.Token{Type: token.SHL_EQ, Lit: "<<=", Pos: pos}
			}
			return token.Token{Type: token.SHL, Lit: "<<", Pos: pos}
		}
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.LE, Lit: "<=", Pos: pos}
		}
		return token.Token{Type: token.LT, Lit: "<", Pos: pos}
	case '>':
		if l.peek() == '>' {
			l.advance()
			if l.peek() == '=' {
				l.advance()
				return token.Token{Type: token.SHR_EQ, Lit: ">>=", Pos: pos}
			}
			return token.Token{Type: token.SHR, Lit: ">>", Pos: pos}
		}
		if l.peek() == '=' {
			l.advance()
			return token.Token{Type: token.GE, Lit: ">=", Pos: pos}
		}
		return token.Token{Type: token.GT, Lit: ">", Pos: pos}
	case '?':
		return token.Token{Type: token.QUESTION, Lit: "?", Pos: pos}
	case ':':
		return token.Token{Type: token.COLON, Lit: ":", Pos: pos}
	case ';':
		return token.Token{Type: token.SEMICOLON, Lit: ";", Pos: pos}
	case ',':
		return token.Token{Type: token.COMMA, Lit: ",", Pos: pos}
	case '.':
		if l.peek() == '.' && l.peekAt(1) == '.' {
			l.advance()
			l.advance()
			return token.Token{Type: token.ELLIPSIS, Lit: "...", Pos: pos}
		}
		return token.Token{Type: token.DOT, Lit: ".", Pos: pos}
	case '(':
		return token.Token{Type: token.LPAREN, Lit: "(", Pos: pos}
	case ')':
		return token.Token{Type: token.RPAREN, Lit: ")", Pos: pos}
	case '{':
		return token.Token{Type: token.LBRACE, Lit: "{", Pos: pos}
	case '}':
		return token.Token{Type: token.RBRACE, Lit: "}", Pos: pos}
	case '[':
		return token.Token{Type: token.LBRACKET, Lit: "[", Pos: pos}
	case ']':
		return token.Token{Type: token.RBRACKET, Lit: "]", Pos: pos}
	default:
		return token.Token{Type: token.ILLEGAL, Lit: string(ch), Pos: pos}
	}
}

func (l *Lexer) readQuoted(quote byte) string {
	start := l.pos - 1
	for l.pos < len(l.src) {
		c := l.advance()
		if c == '\\' && l.pos < len(l.src) {
			l.advance()
			continue
		}
		if c == quote {
			break
		}
	}
	return l.src[start:l.pos]
}

func (l *Lexer) readNumber(first byte, pos token.Pos) token.Token {
	start := l.pos - 1
	isFloat := first == '.'

	if first == '0' && (l.peek() == 'x' || l.peek() == 'X') {
		l.advance()
		for isHexDigit(l.peek()) || l.peek() == '_' {
			l.advance()
		}
		if l.peek() == '.' {
			isFloat = true
			l.advance()
			for isHexDigit(l.peek()) {
				l.advance()
			}
		}
		if l.peek() == 'p' || l.peek() == 'P' {
			isFloat = true
			l.advance()
			if l.peek() == '+' || l.peek() == '-' {
				l.advance()
			}
			for isDigit(l.peek()) {
				l.advance()
			}
		}
	} else if first == '0' && (l.peek() == 'b' || l.peek() == 'B') {
		l.advance()
		for l.peek() == '0' || l.peek() == '1' || l.peek() == '_' {
			l.advance()
		}
	} else {
		for isDigit(l.peek()) || l.peek() == '\'' {
			l.advance()
		}
		if l.peek() == '.' {
			isFloat = true
			l.advance()
			for isDigit(l.peek()) {
				l.advance()
			}
		}
		if l.peek() == 'e' || l.peek() == 'E' {
			isFloat = true
			l.advance()
			if l.peek() == '+' || l.peek() == '-' {
				l.advance()
			}
			for isDigit(l.peek()) {
				l.advance()
			}
		}
	}

	// Consume integer/float suffixes (u, U, l, L, f, F)
	for {
		c := l.peek()
		if c == 'f' || c == 'F' {
			isFloat = true
			l.advance()
		} else if c == 'u' || c == 'U' || c == 'l' || c == 'L' {
			l.advance()
		} else {
			break
		}
	}

	typ := token.INT
	if isFloat {
		typ = token.FLOAT
	}
	return token.Token{Type: typ, Lit: l.src[start:l.pos], Pos: pos}
}

func isIdentStart(ch byte) bool {
	return ch == '_' || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || unicode.IsLetter(rune(ch))
}

func isIdentPart(ch byte) bool {
	return isIdentStart(ch) || isDigit(ch)
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isHexDigit(ch byte) bool {
	return isDigit(ch) || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}
