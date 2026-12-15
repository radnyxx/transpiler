package parser

import (
	"fmt"
	"strings"

	"github.com/radnyx/c2go/internal/ast"
	"github.com/radnyx/c2go/internal/token"
)

// Parser parses a slice of C tokens into an AST.
type Parser struct {
	tokens   []token.Token
	pos      int
	typedefs map[string]bool
}

// New creates a Parser with common standard C typedefs pre-registered.
func New(tokens []token.Token) *Parser {
	p := &Parser{
		tokens:   tokens,
		typedefs: make(map[string]bool),
	}
	// Pre-register standard POSIX / C99 / stdint typedefs
	stdTypedefs := []string{
		"int8_t", "int16_t", "int32_t", "int64_t",
		"uint8_t", "uint16_t", "uint32_t", "uint64_t",
		"size_t", "ssize_t", "ptrdiff_t", "intptr_t", "uintptr_t",
		"off_t", "time_t", "clock_t", "FILE", "wchar_t",
		"int_fast8_t", "int_fast16_t", "int_fast32_t", "int_fast64_t",
		"uint_fast8_t", "uint_fast16_t", "uint_fast32_t", "uint_fast64_t",
		"int_least8_t", "int_least16_t", "int_least32_t", "int_least64_t",
		"uint_least8_t", "uint_least16_t", "uint_least32_t", "uint_least64_t",
	}
	for _, t := range stdTypedefs {
		p.typedefs[t] = true
	}
	return p
}

// ParseFile parses an entire translation unit.
func (p *Parser) ParseFile() (*ast.File, error) {
	file := &ast.File{}
	for p.cur().Type != token.EOF {
		// Skip stray semicolons at top level
		if p.cur().Type == token.SEMICOLON {
			p.advance()
			continue
		}
		decl, err := p.parseTopLevelDecl()
		if err != nil {
			return nil, err
		}
		if decl != nil {
			file.Decls = append(file.Decls, decl)
		}
	}
	return file, nil
}

func (p *Parser) cur() token.Token {
	if p.pos >= len(p.tokens) {
		return token.Token{Type: token.EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) peek(offset int) token.Token {
	i := p.pos + offset
	if i < 0 || i >= len(p.tokens) {
		return token.Token{Type: token.EOF}
	}
	return p.tokens[i]
}

func (p *Parser) advance() token.Token {
	tok := p.cur()
	if p.pos < len(p.tokens) {
		p.pos++
	}
	return tok
}

func (p *Parser) match(t token.Type) bool {
	if p.cur().Type == t {
		p.advance()
		return true
	}
	return false
}

func (p *Parser) expect(t token.Type) (token.Token, error) {
	tok := p.cur()
	if tok.Type != t {
		return tok, fmt.Errorf("%s: expected %s, got %s (%q)", tok.Pos, t, tok.Type, tok.Lit)
	}
	p.advance()
	return tok, nil
}

func (p *Parser) isTypeStart(tok token.Token) bool {
	switch tok.Type {
	case token.VOID, token.CHAR_KW, token.SHORT, token.INT_KW, token.LONG,
		token.FLOAT_KW, token.DOUBLE, token.SIGNED, token.UNSIGNED, token.BOOL,
		token.CONST, token.VOLATILE, token.RESTRICT, token.STATIC, token.EXTERN,
		token.INLINE, token.REGISTER, token.AUTO,
		token.STRUCT, token.UNION, token.ENUM, token.TYPEDEF:
		return true
	case token.IDENT:
		return p.typedefs[tok.Lit]
	}
	return false
}

func (p *Parser) parseBaseType() (*ast.Type, bool, error) {
	t := &ast.Type{}
	isTypedef := false
	var parts []string

	for {
		tok := p.cur()
		switch tok.Type {
		case token.TYPEDEF:
			isTypedef = true
			p.advance()
		case token.CONST:
			t.IsConst = true
			p.advance()
		case token.STATIC:
			t.IsStatic = true
			p.advance()
		case token.EXTERN:
			t.IsExtern = true
			p.advance()
		case token.INLINE:
			t.IsInline = true
			p.advance()
		case token.VOLATILE, token.RESTRICT, token.REGISTER, token.AUTO:
			p.advance()
		case token.SIGNED, token.UNSIGNED, token.SHORT, token.LONG,
			token.INT_KW, token.CHAR_KW, token.FLOAT_KW, token.DOUBLE,
			token.VOID, token.BOOL:
			parts = append(parts, tok.Lit)
			p.advance()
		case token.STRUCT, token.UNION:
			if len(parts) > 0 || t.IsStruct || t.IsUnion || t.IsEnum {
				goto done
			}
			isUnion := tok.Type == token.UNION
			p.advance()
			if isUnion {
				t.IsUnion = true
			} else {
				t.IsStruct = true
			}
			if p.cur().Type == token.IDENT {
				t.Name = p.advance().Lit
			}
			if p.cur().Type == token.LBRACE {
				fields, err := p.parseStructBody()
				if err != nil {
					return nil, false, err
				}
				t.Fields = fields
			}
			goto done
		case token.ENUM:
			if len(parts) > 0 || t.IsStruct || t.IsUnion || t.IsEnum {
				goto done
			}
			p.advance()
			t.IsEnum = true
			if p.cur().Type == token.IDENT {
				t.Name = p.advance().Lit
			}
			if p.cur().Type == token.LBRACE {
				vals, err := p.parseEnumBody()
				if err != nil {
					return nil, false, err
				}
				t.EnumVals = vals
			}
			goto done
		case token.IDENT:
			if len(parts) == 0 && p.typedefs[tok.Lit] {
				t.Name = tok.Lit
				p.advance()
			}
			goto done
		default:
			goto done
		}
	}

done:
	if len(parts) > 0 {
		t.Name = strings.Join(parts, " ")
	}
	return t, isTypedef, nil
}

func cloneType(t *ast.Type) *ast.Type {
	c := *t
	if t.ArrayDims != nil {
		c.ArrayDims = make([]ast.Expr, len(t.ArrayDims))
		copy(c.ArrayDims, t.ArrayDims)
	}
	return &c
}

func (p *Parser) parseStructBody() ([]ast.Field, error) {
	if _, err := p.expect(token.LBRACE); err != nil {
		return nil, err
	}
	var fields []ast.Field
	for p.cur().Type != token.RBRACE && p.cur().Type != token.EOF {
		if p.cur().Type == token.SEMICOLON {
			p.advance()
			continue
		}
		base, _, err := p.parseBaseType()
		if err != nil {
			return nil, err
		}
		for {
			ft := cloneType(base)
			for p.match(token.STAR) {
				ft.Pointer++
				for p.cur().Type == token.CONST || p.cur().Type == token.RESTRICT || p.cur().Type == token.VOLATILE {
					p.advance()
				}
			}
			var name string
			if p.cur().Type == token.IDENT {
				name = p.advance().Lit
			}
			// Array dimensions
			for p.match(token.LBRACKET) {
				var dim ast.Expr
				if p.cur().Type != token.RBRACKET {
					dim, err = p.parseAssignExpr()
					if err != nil {
						return nil, err
					}
				}
				if _, err := p.expect(token.RBRACKET); err != nil {
					return nil, err
				}
				ft.ArrayDims = append(ft.ArrayDims, dim)
			}
			// Optional bitfield width `: N`
			if p.match(token.COLON) {
				_, _ = p.parseAssignExpr()
			}
			if name != "" {
				fields = append(fields, ast.Field{Name: name, Type: ft})
			}
			if !p.match(token.COMMA) {
				break
			}
		}
		if _, err := p.expect(token.SEMICOLON); err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(token.RBRACE); err != nil {
		return nil, err
	}
	return fields, nil
}

func (p *Parser) parseEnumBody() ([]ast.EnumValue, error) {
	if _, err := p.expect(token.LBRACE); err != nil {
		return nil, err
	}
	var vals []ast.EnumValue
	for p.cur().Type != token.RBRACE && p.cur().Type != token.EOF {
		nameTok, err := p.expect(token.IDENT)
		if err != nil {
			return nil, err
		}
		var val ast.Expr
		if p.match(token.ASSIGN) {
			val, err = p.parseAssignExpr()
			if err != nil {
				return nil, err
			}
		}
		vals = append(vals, ast.EnumValue{Name: nameTok.Lit, Value: val})
		if !p.match(token.COMMA) {
			break
		}
	}
	if _, err := p.expect(token.RBRACE); err != nil {
		return nil, err
	}
	return vals, nil
}

func (p *Parser) parseDeclarator(base *ast.Type) (string, *ast.Type, error) {
	t := cloneType(base)
	for p.match(token.STAR) {
		t.Pointer++
		for p.cur().Type == token.CONST || p.cur().Type == token.RESTRICT || p.cur().Type == token.VOLATILE {
			p.advance()
		}
	}

	// Function pointer declarator: `ret (*name)(params...)`
	if p.cur().Type == token.LPAREN && p.peek(1).Type == token.STAR {
		p.advance() // (
		p.advance() // *
		name := ""
		if p.cur().Type == token.IDENT {
			name = p.advance().Lit
		}
		if _, err := p.expect(token.RPAREN); err != nil {
			return "", nil, err
		}
		if _, err := p.expect(token.LPAREN); err != nil {
			return "", nil, err
		}
		params, variadic, err := p.parseParamList()
		if err != nil {
			return "", nil, err
		}
		if _, err := p.expect(token.RPAREN); err != nil {
			return "", nil, err
		}
		ft := &ast.Type{
			FuncRet:  t,
			FuncArgs: params,
			Variadic: variadic,
		}
		return name, ft, nil
	}

	name := ""
	if p.cur().Type == token.IDENT {
		name = p.advance().Lit
	}

	// Array suffix
	for p.match(token.LBRACKET) {
		var dim ast.Expr
		var err error
		if p.cur().Type != token.RBRACKET {
			dim, err = p.parseAssignExpr()
			if err != nil {
				return "", nil, err
			}
		}
		if _, err := p.expect(token.RBRACKET); err != nil {
			return "", nil, err
		}
		t.ArrayDims = append(t.ArrayDims, dim)
	}
	return name, t, nil
}

func (p *Parser) parseParamList() ([]ast.Param, bool, error) {
	if p.cur().Type == token.RPAREN {
		return nil, false, nil
	}
	if p.cur().Type == token.VOID && p.peek(1).Type == token.RPAREN {
		p.advance()
		return nil, false, nil
	}

	var params []ast.Param
	variadic := false
	for {
		if p.match(token.ELLIPSIS) {
			variadic = true
			break
		}
		base, _, err := p.parseBaseType()
		if err != nil {
			return nil, false, err
		}
		name, pt, err := p.parseDeclarator(base)
		if err != nil {
			return nil, false, err
		}
		// Function parameter array `int a[]` decays to pointer/slice
		params = append(params, ast.Param{Name: name, Type: pt})
		if !p.match(token.COMMA) {
			break
		}
	}
	return params, variadic, nil
}

func (p *Parser) parseTopLevelDecl() (ast.Decl, error) {
	pos := p.cur().Pos
	base, isTypedef, err := p.parseBaseType()
	if err != nil {
		return nil, err
	}

	// Handle `typedef ...;`
	if isTypedef {
		name, tdType, err := p.parseDeclarator(base)
		if err != nil {
			return nil, err
		}
		if name != "" {
			p.typedefs[name] = true
		}
		// Skip additional comma-separated typedef names if present
		for p.match(token.COMMA) {
			extra, _, err := p.parseDeclarator(base)
			if err != nil {
				return nil, err
			}
			if extra != "" {
				p.typedefs[extra] = true
			}
		}
		if _, err := p.expect(token.SEMICOLON); err != nil {
			return nil, err
		}
		return &ast.TypedefDecl{Pos: pos, Name: name, Type: tdType}, nil
	}

	// Standalone struct/union/enum declaration: `struct Foo { ... };`
	if p.cur().Type == token.SEMICOLON {
		p.advance()
		if base.IsStruct || base.IsUnion {
			return &ast.StructDecl{
				Pos:     pos,
				Name:    base.Name,
				IsUnion: base.IsUnion,
				Fields:  base.Fields,
			}, nil
		}
		if base.IsEnum {
			return &ast.EnumDecl{
				Pos:    pos,
				Name:   base.Name,
				Values: base.EnumVals,
			}, nil
		}
		return nil, nil
	}

	name, declType, err := p.parseDeclarator(base)
	if err != nil {
		return nil, err
	}

	// Function declaration or definition
	if p.cur().Type == token.LPAREN {
		p.advance()
		params, variadic, err := p.parseParamList()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(token.RPAREN); err != nil {
			return nil, err
		}
		fd := &ast.FuncDecl{
			Pos:      pos,
			Name:     name,
			RetType:  declType,
			Params:   params,
			Variadic: variadic,
			IsStatic: base.IsStatic,
			IsExtern: base.IsExtern,
		}
		if p.match(token.SEMICOLON) {
			return fd, nil
		}
		body, err := p.parseBlockStmt()
		if err != nil {
			return nil, err
		}
		fd.Body = body
		return fd, nil
	}

	// Global variable declaration (may have multiple comma-separated items)
	vd := &ast.VarDecl{
		Pos:      pos,
		IsStatic: base.IsStatic,
		IsExtern: base.IsExtern,
		IsConst:  base.IsConst,
	}
	var initExpr ast.Expr
	if p.match(token.ASSIGN) {
		initExpr, err = p.parseInitializer()
		if err != nil {
			return nil, err
		}
	}
	vd.Items = append(vd.Items, ast.VarItem{Name: name, Type: declType, Init: initExpr})
	for p.match(token.COMMA) {
		n, dt, err := p.parseDeclarator(base)
		if err != nil {
			return nil, err
		}
		var ie ast.Expr
		if p.match(token.ASSIGN) {
			ie, err = p.parseInitializer()
			if err != nil {
				return nil, err
			}
		}
		vd.Items = append(vd.Items, ast.VarItem{Name: n, Type: dt, Init: ie})
	}
	if _, err := p.expect(token.SEMICOLON); err != nil {
		return nil, err
	}
	return vd, nil
}

func (p *Parser) parseBlockStmt() (*ast.BlockStmt, error) {
	pos := p.cur().Pos
	if _, err := p.expect(token.LBRACE); err != nil {
		return nil, err
	}
	block := &ast.BlockStmt{Pos: pos}
	for p.cur().Type != token.RBRACE && p.cur().Type != token.EOF {
		stmt, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			block.Stmts = append(block.Stmts, stmt)
		}
	}
	if _, err := p.expect(token.RBRACE); err != nil {
		return nil, err
	}
	return block, nil
}

func (p *Parser) parseStmt() (ast.Stmt, error) {
	tok := p.cur()
	switch tok.Type {
	case token.SEMICOLON:
		p.advance()
		return &ast.EmptyStmt{Pos: tok.Pos}, nil
	case token.LBRACE:
		return p.parseBlockStmt()
	case token.RETURN:
		p.advance()
		rs := &ast.ReturnStmt{Pos: tok.Pos}
		if p.cur().Type != token.SEMICOLON {
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			rs.Expr = expr
		}
		if _, err := p.expect(token.SEMICOLON); err != nil {
			return nil, err
		}
		return rs, nil
	case token.IF:
		return p.parseIfStmt()
	case token.WHILE:
		return p.parseWhileStmt()
	case token.DO:
		return p.parseDoWhileStmt()
	case token.FOR:
		return p.parseForStmt()
	case token.SWITCH:
		return p.parseSwitchStmt()
	case token.BREAK:
		p.advance()
		if _, err := p.expect(token.SEMICOLON); err != nil {
			return nil, err
		}
		return &ast.BreakStmt{Pos: tok.Pos}, nil
	case token.CONTINUE:
		p.advance()
		if _, err := p.expect(token.SEMICOLON); err != nil {
			return nil, err
		}
		return &ast.ContinueStmt{Pos: tok.Pos}, nil
	case token.GOTO:
		p.advance()
		lbl, err := p.expect(token.IDENT)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(token.SEMICOLON); err != nil {
			return nil, err
		}
		return &ast.GotoStmt{Pos: tok.Pos, Label: lbl.Lit}, nil
	}

	// Label statement: `ident: stmt`
	if tok.Type == token.IDENT && p.peek(1).Type == token.COLON && !p.typedefs[tok.Lit] {
		p.advance() // ident
		p.advance() // :
		inner, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		return &ast.LabelStmt{Pos: tok.Pos, Label: tok.Lit, Stmt: inner}, nil
	}

	// Local variable declaration
	if p.isTypeStart(tok) {
		vd, err := p.parseVarDeclStmt()
		if err != nil {
			return nil, err
		}
		return vd, nil
	}

	// Expression statement
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.SEMICOLON); err != nil {
		return nil, err
	}
	return &ast.ExprStmt{Expr: expr}, nil
}

func (p *Parser) parseVarDeclStmt() (*ast.VarDecl, error) {
	pos := p.cur().Pos
	base, _, err := p.parseBaseType()
	if err != nil {
		return nil, err
	}
	vd := &ast.VarDecl{
		Pos:      pos,
		IsStatic: base.IsStatic,
		IsExtern: base.IsExtern,
		IsConst:  base.IsConst,
	}
	for {
		name, dt, err := p.parseDeclarator(base)
		if err != nil {
			return nil, err
		}
		var initExpr ast.Expr
		if p.match(token.ASSIGN) {
			initExpr, err = p.parseInitializer()
			if err != nil {
				return nil, err
			}
		}
		vd.Items = append(vd.Items, ast.VarItem{Name: name, Type: dt, Init: initExpr})
		if !p.match(token.COMMA) {
			break
		}
	}
	if _, err := p.expect(token.SEMICOLON); err != nil {
		return nil, err
	}
	return vd, nil
}

func (p *Parser) parseIfStmt() (*ast.IfStmt, error) {
	pos := p.cur().Pos
	p.advance() // if
	if _, err := p.expect(token.LPAREN); err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.RPAREN); err != nil {
		return nil, err
	}
	thenStmt, err := p.parseStmt()
	if err != nil {
		return nil, err
	}
	var elseStmt ast.Stmt
	if p.match(token.ELSE) {
		elseStmt, err = p.parseStmt()
		if err != nil {
			return nil, err
		}
	}
	return &ast.IfStmt{Pos: pos, Cond: cond, Then: thenStmt, Else: elseStmt}, nil
}

func (p *Parser) parseWhileStmt() (*ast.WhileStmt, error) {
	pos := p.cur().Pos
	p.advance() // while
	if _, err := p.expect(token.LPAREN); err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.RPAREN); err != nil {
		return nil, err
	}
	body, err := p.parseStmt()
	if err != nil {
		return nil, err
	}
	return &ast.WhileStmt{Pos: pos, Cond: cond, Body: body}, nil
}

func (p *Parser) parseDoWhileStmt() (*ast.DoWhileStmt, error) {
	pos := p.cur().Pos
	p.advance() // do
	body, err := p.parseStmt()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.WHILE); err != nil {
		return nil, err
	}
	if _, err := p.expect(token.LPAREN); err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.RPAREN); err != nil {
		return nil, err
	}
	if _, err := p.expect(token.SEMICOLON); err != nil {
		return nil, err
	}
	return &ast.DoWhileStmt{Pos: pos, Body: body, Cond: cond}, nil
}

func (p *Parser) parseForStmt() (*ast.ForStmt, error) {
	pos := p.cur().Pos
	p.advance() // for
	if _, err := p.expect(token.LPAREN); err != nil {
		return nil, err
	}

	var initStmt ast.Stmt
	if p.match(token.SEMICOLON) {
		initStmt = nil
	} else if p.isTypeStart(p.cur()) {
		vd, err := p.parseVarDeclStmt()
		if err != nil {
			return nil, err
		}
		initStmt = vd
	} else {
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(token.SEMICOLON); err != nil {
			return nil, err
		}
		initStmt = &ast.ExprStmt{Expr: e}
	}

	var cond ast.Expr
	var err error
	if p.cur().Type != token.SEMICOLON {
		cond, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(token.SEMICOLON); err != nil {
		return nil, err
	}

	var post ast.Expr
	if p.cur().Type != token.RPAREN {
		post, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.expect(token.RPAREN); err != nil {
		return nil, err
	}

	body, err := p.parseStmt()
	if err != nil {
		return nil, err
	}
	return &ast.ForStmt{Pos: pos, Init: initStmt, Cond: cond, Post: post, Body: body}, nil
}

func (p *Parser) parseSwitchStmt() (*ast.SwitchStmt, error) {
	pos := p.cur().Pos
	p.advance() // switch
	if _, err := p.expect(token.LPAREN); err != nil {
		return nil, err
	}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.RPAREN); err != nil {
		return nil, err
	}
	if _, err := p.expect(token.LBRACE); err != nil {
		return nil, err
	}

	sw := &ast.SwitchStmt{Pos: pos, Expr: expr}
	for p.cur().Type != token.RBRACE && p.cur().Type != token.EOF {
		if p.cur().Type == token.CASE || p.cur().Type == token.DEFAULT {
			cc := ast.CaseClause{Pos: p.cur().Pos}
			if p.match(token.CASE) {
				ce, err := p.parseTernaryExpr()
				if err != nil {
					return nil, err
				}
				cc.Expr = ce
			} else {
				p.advance() // default
			}
			if _, err := p.expect(token.COLON); err != nil {
				return nil, err
			}
			for p.cur().Type != token.CASE && p.cur().Type != token.DEFAULT && p.cur().Type != token.RBRACE && p.cur().Type != token.EOF {
				st, err := p.parseStmt()
				if err != nil {
					return nil, err
				}
				if st != nil {
					cc.Stmts = append(cc.Stmts, st)
				}
			}
			sw.Cases = append(sw.Cases, cc)
		} else {
			p.advance()
		}
	}
	if _, err := p.expect(token.RBRACE); err != nil {
		return nil, err
	}
	return sw, nil
}

func (p *Parser) parseInitializer() (ast.Expr, error) {
	if p.cur().Type == token.LBRACE {
		return p.parseInitList()
	}
	return p.parseAssignExpr()
}

func (p *Parser) parseInitList() (*ast.InitListExpr, error) {
	pos := p.cur().Pos
	if _, err := p.expect(token.LBRACE); err != nil {
		return nil, err
	}
	list := &ast.InitListExpr{Pos: pos}
	for p.cur().Type != token.RBRACE && p.cur().Type != token.EOF {
		var item ast.InitItem
		if p.match(token.DOT) {
			fld, err := p.expect(token.IDENT)
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(token.ASSIGN); err != nil {
				return nil, err
			}
			item.Field = fld.Lit
		} else if p.match(token.LBRACKET) {
			idx, err := p.parseAssignExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(token.RBRACKET); err != nil {
				return nil, err
			}
			if _, err := p.expect(token.ASSIGN); err != nil {
				return nil, err
			}
			item.Index = idx
		}
		val, err := p.parseInitializer()
		if err != nil {
			return nil, err
		}
		item.Value = val
		list.Items = append(list.Items, item)
		if !p.match(token.COMMA) {
			break
		}
	}
	if _, err := p.expect(token.RBRACE); err != nil {
		return nil, err
	}
	return list, nil
}

// Expression parsing (precedence climbing)

func (p *Parser) parseExpr() (ast.Expr, error) {
	first, err := p.parseAssignExpr()
	if err != nil {
		return nil, err
	}
	if p.cur().Type != token.COMMA {
		return first, nil
	}
	exprs := []ast.Expr{first}
	for p.match(token.COMMA) {
		e, err := p.parseAssignExpr()
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, e)
	}
	return &ast.CommaExpr{Pos: p.cur().Pos, Exprs: exprs}, nil
}

func isAssignOp(t token.Type) bool {
	switch t {
	case token.ASSIGN, token.PLUS_EQ, token.MINUS_EQ, token.STAR_EQ,
		token.SLASH_EQ, token.PERCENT_EQ, token.AMP_EQ, token.PIPE_EQ,
		token.CARET_EQ, token.SHL_EQ, token.SHR_EQ:
		return true
	}
	return false
}

func (p *Parser) parseAssignExpr() (ast.Expr, error) {
	lhs, err := p.parseTernaryExpr()
	if err != nil {
		return nil, err
	}
	if isAssignOp(p.cur().Type) {
		op := p.advance()
		rhs, err := p.parseAssignExpr()
		if err != nil {
			return nil, err
		}
		return &ast.BinaryExpr{Pos: op.Pos, Op: op.Type, LHS: lhs, RHS: rhs}, nil
	}
	return lhs, nil
}

func (p *Parser) parseTernaryExpr() (ast.Expr, error) {
	cond, err := p.parseBinaryExpr(1)
	if err != nil {
		return nil, err
	}
	if p.match(token.QUESTION) {
		pos := p.cur().Pos
		thenExpr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(token.COLON); err != nil {
			return nil, err
		}
		elseExpr, err := p.parseTernaryExpr()
		if err != nil {
			return nil, err
		}
		return &ast.TernaryExpr{Pos: pos, Cond: cond, Then: thenExpr, Else: elseExpr}, nil
	}
	return cond, nil
}

func binaryPrec(t token.Type) int {
	switch t {
	case token.OR:
		return 1
	case token.AND:
		return 2
	case token.PIPE:
		return 3
	case token.CARET:
		return 4
	case token.AMP:
		return 5
	case token.EQ, token.NE:
		return 6
	case token.LT, token.LE, token.GT, token.GE:
		return 7
	case token.SHL, token.SHR:
		return 8
	case token.PLUS, token.MINUS:
		return 9
	case token.STAR, token.SLASH, token.PERCENT:
		return 10
	}
	return 0
}

func (p *Parser) parseBinaryExpr(minPrec int) (ast.Expr, error) {
	lhs, err := p.parseUnaryExpr()
	if err != nil {
		return nil, err
	}
	for {
		op := p.cur()
		prec := binaryPrec(op.Type)
		if prec < minPrec {
			break
		}
		p.advance()
		rhs, err := p.parseBinaryExpr(prec + 1)
		if err != nil {
			return nil, err
		}
		lhs = &ast.BinaryExpr{Pos: op.Pos, Op: op.Type, LHS: lhs, RHS: rhs}
	}
	return lhs, nil
}

func (p *Parser) looksLikeTypeName() bool {
	tok := p.cur()
	switch tok.Type {
	case token.VOID, token.CHAR_KW, token.SHORT, token.INT_KW, token.LONG,
		token.FLOAT_KW, token.DOUBLE, token.SIGNED, token.UNSIGNED, token.BOOL,
		token.CONST, token.VOLATILE, token.STRUCT, token.UNION, token.ENUM:
		return true
	case token.IDENT:
		return p.typedefs[tok.Lit]
	}
	return false
}

func (p *Parser) parseTypeName() (*ast.Type, error) {
	base, _, err := p.parseBaseType()
	if err != nil {
		return nil, err
	}
	for p.match(token.STAR) {
		base.Pointer++
		for p.cur().Type == token.CONST || p.cur().Type == token.RESTRICT || p.cur().Type == token.VOLATILE {
			p.advance()
		}
	}
	for p.match(token.LBRACKET) {
		var dim ast.Expr
		if p.cur().Type != token.RBRACKET {
			dim, err = p.parseAssignExpr()
			if err != nil {
				return nil, err
			}
		}
		if _, err := p.expect(token.RBRACKET); err != nil {
			return nil, err
		}
		base.ArrayDims = append(base.ArrayDims, dim)
	}
	return base, nil
}

func (p *Parser) parseUnaryExpr() (ast.Expr, error) {
	tok := p.cur()
	switch tok.Type {
	case token.PLUS, token.MINUS, token.BANG, token.TILDE, token.STAR, token.AMP, token.INC, token.DEC:
		p.advance()
		operand, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{Pos: tok.Pos, Op: tok.Type, Operand: operand}, nil
	case token.SIZEOF:
		p.advance()
		if p.cur().Type == token.LPAREN {
			saved := p.pos
			p.advance() // (
			if p.looksLikeTypeName() {
				typ, err := p.parseTypeName()
				if err == nil && p.cur().Type == token.RPAREN {
					p.advance() // )
					return &ast.SizeofExpr{Pos: tok.Pos, Type: typ}, nil
				}
			}
			// Not a type name, backtrack and parse as expression
			p.pos = saved
		}
		expr, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}
		return &ast.SizeofExpr{Pos: tok.Pos, Expr: expr}, nil
	case token.LPAREN:
		// Check for cast `(Type)expr` or compound literal `(Type){...}`
		saved := p.pos
		p.advance() // (
		if p.looksLikeTypeName() {
			typ, err := p.parseTypeName()
			if err == nil && p.cur().Type == token.RPAREN {
				p.advance() // )
				if p.cur().Type == token.LBRACE {
					initList, err := p.parseInitList()
					if err != nil {
						return nil, err
					}
					return &ast.CompoundLitExpr{Pos: tok.Pos, Type: typ, Init: initList}, nil
				}
				operand, err := p.parseUnaryExpr()
				if err != nil {
					return nil, err
				}
				return &ast.CastExpr{Pos: tok.Pos, Type: typ, Expr: operand}, nil
			}
		}
		p.pos = saved
	}
	return p.parsePostfixExpr()
}

func (p *Parser) parsePostfixExpr() (ast.Expr, error) {
	expr, err := p.parsePrimaryExpr()
	if err != nil {
		return nil, err
	}
	for {
		tok := p.cur()
		switch tok.Type {
		case token.LPAREN:
			p.advance()
			var args []ast.Expr
			if p.cur().Type != token.RPAREN {
				for {
					a, err := p.parseAssignExpr()
					if err != nil {
						return nil, err
					}
					args = append(args, a)
					if !p.match(token.COMMA) {
						break
					}
				}
			}
			if _, err := p.expect(token.RPAREN); err != nil {
				return nil, err
			}
			expr = &ast.CallExpr{Pos: tok.Pos, Callee: expr, Args: args}
		case token.LBRACKET:
			p.advance()
			idx, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(token.RBRACKET); err != nil {
				return nil, err
			}
			expr = &ast.IndexExpr{Pos: tok.Pos, Base: expr, Index: idx}
		case token.DOT, token.ARROW:
			p.advance()
			fld, err := p.expect(token.IDENT)
			if err != nil {
				return nil, err
			}
			expr = &ast.MemberExpr{Pos: tok.Pos, Base: expr, Field: fld.Lit, Arrow: tok.Type == token.ARROW}
		case token.INC, token.DEC:
			p.advance()
			expr = &ast.UnaryExpr{Pos: tok.Pos, Op: tok.Type, Operand: expr, Postfix: true}
		default:
			return expr, nil
		}
	}
}

func (p *Parser) parsePrimaryExpr() (ast.Expr, error) {
	tok := p.cur()
	switch tok.Type {
	case token.IDENT:
		p.advance()
		return &ast.IdentExpr{Pos: tok.Pos, Name: tok.Lit}, nil
	case token.INT, token.FLOAT, token.CHAR:
		p.advance()
		return &ast.LiteralExpr{Pos: tok.Pos, Kind: tok.Type, Lit: tok.Lit}, nil
	case token.STRING:
		p.advance()
		lit := tok.Lit
		// C adjacent string literal concatenation: "hello " "world"
		for p.cur().Type == token.STRING {
			next := p.advance().Lit
			if len(lit) >= 2 && len(next) >= 2 {
				lit = lit[:len(lit)-1] + next[1:]
			} else {
				lit += next
			}
		}
		return &ast.LiteralExpr{Pos: tok.Pos, Kind: token.STRING, Lit: lit}, nil
	case token.LPAREN:
		p.advance()
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(token.RPAREN); err != nil {
			return nil, err
		}
		return e, nil
	default:
		return nil, fmt.Errorf("%s: unexpected token %s (%q) in expression", tok.Pos, tok.Type, tok.Lit)
	}
}
