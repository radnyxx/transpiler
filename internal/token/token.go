package token

import "fmt"

// Type identifies a C lexical token.
type Type int

const (
	ILLEGAL Type = iota
	EOF

	// Literals & identifiers
	IDENT
	INT
	FLOAT
	CHAR
	STRING

	// Keywords
	AUTO
	BOOL
	BREAK
	CASE
	CHAR_KW
	CONST
	CONTINUE
	DEFAULT
	DO
	DOUBLE
	ELSE
	ENUM
	EXTERN
	FLOAT_KW
	FOR
	GOTO
	IF
	INLINE
	INT_KW
	LONG
	REGISTER
	RESTRICT
	RETURN
	SHORT
	SIGNED
	SIZEOF
	STATIC
	STRUCT
	SWITCH
	TYPEDEF
	UNION
	UNSIGNED
	VOID
	VOLATILE
	WHILE

	// Operators & punctuation
	PLUS        // +
	MINUS       // -
	STAR        // *
	SLASH       // /
	PERCENT     // %
	AMP         // &
	PIPE        // |
	CARET       // ^
	TILDE       // ~
	BANG        // !
	ASSIGN      // =
	LT          // <
	GT          // >
	QUESTION    // ?
	COLON       // :
	SEMICOLON   // ;
	COMMA       // ,
	DOT         // .
	ELLIPSIS    // ...
	LPAREN      // (
	RPAREN      // )
	LBRACE      // {
	RBRACE      // }
	LBRACKET    // [
	RBRACKET    // ]
	INC         // ++
	DEC         // --
	ARROW       // ->
	SHL         // <<
	SHR         // >>
	LE          // <=
	GE          // >=
	EQ          // ==
	NE          // !=
	AND         // &&
	OR          // ||
	PLUS_EQ     // +=
	MINUS_EQ    // -=
	STAR_EQ     // *=
	SLASH_EQ    // /=
	PERCENT_EQ  // %=
	AMP_EQ      // &=
	PIPE_EQ     // |=
	CARET_EQ    // ^=
	SHL_EQ      // <<=
	SHR_EQ      // >>=
)

var keywords = map[string]Type{
	"auto":     AUTO,
	"_Bool":    BOOL,
	"bool":     BOOL,
	"break":    BREAK,
	"case":     CASE,
	"char":     CHAR_KW,
	"const":    CONST,
	"continue": CONTINUE,
	"default":  DEFAULT,
	"do":       DO,
	"double":   DOUBLE,
	"else":     ELSE,
	"enum":     ENUM,
	"extern":   EXTERN,
	"float":    FLOAT_KW,
	"for":      FOR,
	"goto":     GOTO,
	"if":       IF,
	"inline":   INLINE,
	"int":      INT_KW,
	"long":     LONG,
	"register": REGISTER,
	"restrict": RESTRICT,
	"return":   RETURN,
	"short":    SHORT,
	"signed":   SIGNED,
	"sizeof":   SIZEOF,
	"static":   STATIC,
	"struct":   STRUCT,
	"switch":   SWITCH,
	"typedef":  TYPEDEF,
	"union":    UNION,
	"unsigned": UNSIGNED,
	"void":     VOID,
	"volatile": VOLATILE,
	"while":    WHILE,
}

// LookupIdent returns the keyword token type if ident is a C keyword, else IDENT.
func LookupIdent(ident string) Type {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

// Pos represents a source position.
type Pos struct {
	File string
	Line int
	Col  int
}

func (p Pos) String() string {
	if p.File != "" {
		return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
	}
	return fmt.Sprintf("%d:%d", p.Line, p.Col)
}

// Token represents a single lexical token.
type Token struct {
	Type Type
	Lit  string
	Pos  Pos
}

func (t Token) String() string {
	return fmt.Sprintf("%s(%q)@%s", t.Type.String(), t.Lit, t.Pos)
}

var tokenNames = map[Type]string{
	ILLEGAL:    "ILLEGAL",
	EOF:        "EOF",
	IDENT:      "IDENT",
	INT:        "INT",
	FLOAT:      "FLOAT",
	CHAR:       "CHAR",
	STRING:     "STRING",
	AUTO:       "auto",
	BOOL:       "bool",
	BREAK:      "break",
	CASE:       "case",
	CHAR_KW:    "char",
	CONST:      "const",
	CONTINUE:   "continue",
	DEFAULT:    "default",
	DO:         "do",
	DOUBLE:     "double",
	ELSE:       "else",
	ENUM:       "enum",
	EXTERN:     "extern",
	FLOAT_KW:   "float",
	FOR:        "for",
	GOTO:       "goto",
	IF:         "if",
	INLINE:     "inline",
	INT_KW:     "int",
	LONG:       "long",
	REGISTER:   "register",
	RESTRICT:   "restrict",
	RETURN:     "return",
	SHORT:      "short",
	SIGNED:     "signed",
	SIZEOF:     "sizeof",
	STATIC:     "static",
	STRUCT:     "struct",
	SWITCH:     "switch",
	TYPEDEF:    "typedef",
	UNION:      "union",
	UNSIGNED:   "unsigned",
	VOID:       "void",
	VOLATILE:   "volatile",
	WHILE:      "while",
	PLUS:       "+",
	MINUS:      "-",
	STAR:       "*",
	SLASH:      "/",
	PERCENT:    "%",
	AMP:        "&",
	PIPE:       "|",
	CARET:      "^",
	TILDE:      "~",
	BANG:       "!",
	ASSIGN:     "=",
	LT:         "<",
	GT:         ">",
	QUESTION:   "?",
	COLON:      ":",
	SEMICOLON:  ";",
	COMMA:      ",",
	DOT:        ".",
	ELLIPSIS:   "...",
	LPAREN:     "(",
	RPAREN:     ")",
	LBRACE:     "{",
	RBRACE:     "}",
	LBRACKET:   "[",
	RBRACKET:   "]",
	INC:        "++",
	DEC:        "--",
	ARROW:      "->",
	SHL:        "<<",
	SHR:        ">>",
	LE:         "<=",
	GE:         ">=",
	EQ:         "==",
	NE:         "!=",
	AND:        "&&",
	OR:         "||",
	PLUS_EQ:    "+=",
	MINUS_EQ:   "-=",
	STAR_EQ:    "*=",
	SLASH_EQ:   "/=",
	PERCENT_EQ: "%=",
	AMP_EQ:     "&=",
	PIPE_EQ:    "|=",
	CARET_EQ:   "^=",
	SHL_EQ:     "<<=",
	SHR_EQ:     ">>=",
}

func (t Type) String() string {
	if s, ok := tokenNames[t]; ok {
		return s
	}
	return fmt.Sprintf("Token(%d)", int(t))
}
