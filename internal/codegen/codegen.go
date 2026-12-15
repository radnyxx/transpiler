package codegen

import (
	"fmt"
	"go/format"
	"sort"
	"strings"

	"github.com/radnyx/c2go/internal/ast"
	"github.com/radnyx/c2go/internal/token"
)

// Options configures Go code generation.
type Options struct {
	Package string
	NoFmt   bool
}

// Generator emits idiomatic Go source code from a C AST.
type Generator struct {
	opts         Options
	imports      map[string]bool
	buf          strings.Builder
	indent       int
	inMain       bool
	curRetType   *ast.Type
	localTypes   map[string]*ast.Type
	globalTypes  map[string]*ast.Type
	structFields map[string][]ast.Field
	funcRetTypes map[string]*ast.Type
}

// New creates a new Go code generator.
func New(opts Options) *Generator {
	if opts.Package == "" {
		opts.Package = "main"
	}
	return &Generator{
		opts:         opts,
		imports:      make(map[string]bool),
		localTypes:   make(map[string]*ast.Type),
		globalTypes:  make(map[string]*ast.Type),
		structFields: make(map[string][]ast.Field),
		funcRetTypes: make(map[string]*ast.Type),
	}
}

// Generate converts an AST File to formatted Go source code.
func (g *Generator) Generate(file *ast.File) (string, error) {
	// Pre-pass: collect struct fields, global variable types, and function return types
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.StructDecl:
			if d.Name != "" {
				g.structFields[d.Name] = d.Fields
			}
		case *ast.TypedefDecl:
			if d.Type != nil && (d.Type.IsStruct || d.Type.IsUnion) && len(d.Type.Fields) > 0 {
				g.structFields[d.Name] = d.Type.Fields
				if d.Type.Name != "" {
					g.structFields[d.Type.Name] = d.Type.Fields
				}
			}
		case *ast.VarDecl:
			for _, item := range d.Items {
				g.globalTypes[item.Name] = item.Type
			}
		case *ast.FuncDecl:
			g.funcRetTypes[d.Name] = d.RetType
		}
	}

	// Emit declarations into a body buffer first so imports can be collected
	var bodyBuf strings.Builder
	saved := g.buf
	g.buf = bodyBuf
	for _, decl := range file.Decls {
		g.emitDecl(decl)
	}
	body := g.buf.String()
	g.buf = saved

	// Assemble final Go source with package and imports
	var out strings.Builder
	out.WriteString("package ")
	out.WriteString(g.opts.Package)
	out.WriteString("\n\n")

	if len(g.imports) > 0 {
		pkgs := make([]string, 0, len(g.imports))
		for p := range g.imports {
			pkgs = append(pkgs, p)
		}
		sort.Strings(pkgs)
		if len(pkgs) == 1 {
			fmt.Fprintf(&out, "import %q\n\n", pkgs[0])
		} else {
			out.WriteString("import (\n")
			for _, p := range pkgs {
				fmt.Fprintf(&out, "\t%q\n", p)
			}
			out.WriteString(")\n\n")
		}
	}

	out.WriteString(body)
	raw := out.String()

	if g.opts.NoFmt {
		return raw, nil
	}
	formatted, err := format.Source([]byte(raw))
	if err != nil {
		// Return raw source along with a comment if go/format fails on edge cases
		return raw, nil
	}
	return string(formatted), nil
}

func (g *Generator) addImport(pkg string) {
	g.imports[pkg] = true
}

func (g *Generator) writeIndent() {
	for i := 0; i < g.indent; i++ {
		g.buf.WriteByte('\t')
	}
}

func (g *Generator) writeln(s string) {
	g.writeIndent()
	g.buf.WriteString(s)
	g.buf.WriteByte('\n')
}

func (g *Generator) emitDecl(decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.StructDecl:
		g.emitStructDef(d.Name, d.Fields, d.IsUnion)
	case *ast.EnumDecl:
		g.emitEnumDef(d.Name, d.Values)
	case *ast.TypedefDecl:
		g.emitTypedef(d)
	case *ast.VarDecl:
		g.emitVarDecl(d, true)
		g.buf.WriteByte('\n')
	case *ast.FuncDecl:
		if d.Body == nil {
			// Skip forward declarations; Go allows calling functions declared later
			return
		}
		g.emitFuncDecl(d)
	}
}

func (g *Generator) emitStructDef(name string, fields []ast.Field, isUnion bool) {
	if name == "" {
		return
	}
	if isUnion {
		g.writeln(fmt.Sprintf("// Note: C union %s converted to struct", name))
	}
	g.writeln(fmt.Sprintf("type %s struct {", sanitizeIdent(name)))
	g.indent++
	for _, f := range fields {
		g.writeln(fmt.Sprintf("%s %s", sanitizeIdent(f.Name), g.goType(f.Type)))
	}
	g.indent--
	g.writeln("}\n")
}

func (g *Generator) emitEnumDef(name string, vals []ast.EnumValue) {
	if len(vals) == 0 {
		return
	}
	typeName := ""
	if name != "" {
		typeName = sanitizeIdent(name)
		g.writeln(fmt.Sprintf("type %s int", typeName))
	}
	g.writeln("const (")
	g.indent++
	for i, v := range vals {
		vn := sanitizeIdent(v.Name)
		if v.Value != nil {
			if typeName != "" {
				g.writeln(fmt.Sprintf("%s %s = %s", vn, typeName, g.emitExpr(v.Value)))
			} else {
				g.writeln(fmt.Sprintf("%s = %s", vn, g.emitExpr(v.Value)))
			}
		} else if i == 0 {
			if typeName != "" {
				g.writeln(fmt.Sprintf("%s %s = iota", vn, typeName))
			} else {
				g.writeln(fmt.Sprintf("%s = iota", vn))
			}
		} else {
			g.writeln(vn)
		}
	}
	g.indent--
	g.writeln(")\n")
}

func (g *Generator) emitTypedef(d *ast.TypedefDecl) {
	if d.Name == "" || d.Type == nil {
		return
	}
	if (d.Type.IsStruct || d.Type.IsUnion) && len(d.Type.Fields) > 0 {
		g.emitStructDef(d.Name, d.Type.Fields, d.Type.IsUnion)
		return
	}
	if d.Type.IsEnum && len(d.Type.EnumVals) > 0 {
		g.emitEnumDef(d.Name, d.Type.EnumVals)
		return
	}
	g.writeln(fmt.Sprintf("type %s = %s\n", sanitizeIdent(d.Name), g.goType(d.Type)))
}

func (g *Generator) emitFuncDecl(d *ast.FuncDecl) {
	g.localTypes = make(map[string]*ast.Type)
	g.inMain = d.Name == "main"
	g.curRetType = d.RetType

	var sig strings.Builder
	sig.WriteString("func ")
	sig.WriteString(sanitizeIdent(d.Name))
	sig.WriteByte('(')

	if !g.inMain {
		for i, p := range d.Params {
			if i > 0 {
				sig.WriteString(", ")
			}
			pName := sanitizeIdent(p.Name)
			if pName == "" {
				pName = fmt.Sprintf("_p%d", i)
			}
			sig.WriteString(pName)
			sig.WriteByte(' ')
			sig.WriteString(g.goParamType(p.Type))
			g.localTypes[p.Name] = p.Type
		}
		if d.Variadic {
			if len(d.Params) > 0 {
				sig.WriteString(", ")
			}
			sig.WriteString("_args ...any")
		}
	}

	sig.WriteByte(')')
	if !g.inMain && !isZeroSizedType(d.RetType) {
		sig.WriteByte(' ')
		sig.WriteString(g.goType(d.RetType))
	}
	sig.WriteString(" {")

	g.writeln(sig.String())
	g.indent++
	for _, st := range d.Body.Stmts {
		g.emitStmt(st)
	}
	g.indent--
	g.writeln("}\n")

	g.inMain = false
	g.curRetType = nil
}

func (g *Generator) emitVarDecl(d *ast.VarDecl, isGlobal bool) {
	for _, item := range d.Items {
		if !isGlobal {
			g.localTypes[item.Name] = item.Type
		}
		name := sanitizeIdent(item.Name)
		if name == "" {
			continue
		}
		// Unsized array literal: `int a[] = {1, 2, 3}` -> `a := []int{1, 2, 3}`
		if item.Init != nil {
			if initList, ok := item.Init.(*ast.InitListExpr); ok {
				typStr := g.goType(item.Type)
				if isGlobal {
					g.writeln(fmt.Sprintf("var %s = %s", name, g.emitTypedInitList(item.Type, initList)))
				} else {
					g.writeln(fmt.Sprintf("%s := %s", name, g.emitTypedInitList(item.Type, initList)))
				}
				_ = typStr
				continue
			}
			// Handle `const int X = 5;` at global scope
			if isGlobal && d.IsConst && item.Type != nil && item.Type.Pointer == 0 && len(item.Type.ArrayDims) == 0 {
				g.writeln(fmt.Sprintf("const %s %s = %s", name, g.goType(item.Type), g.emitExpr(item.Init)))
				continue
			}
			typStr := g.goType(item.Type)
			initStr := g.emitExpr(item.Init)
			// Cast numeric literal/expr if needed for explicit non-default types
			if item.Type != nil && (item.Type.Name == "float" || item.Type.Name == "double") && !strings.Contains(initStr, ".") {
				initStr = fmt.Sprintf("%s(%s)", typStr, initStr)
			}
			if isGlobal {
				g.writeln(fmt.Sprintf("var %s %s = %s", name, typStr, initStr))
			} else {
				g.writeln(fmt.Sprintf("var %s %s = %s", name, typStr, initStr))
			}
		} else {
			g.writeln(fmt.Sprintf("var %s %s", name, g.goType(item.Type)))
		}
	}
}

func (g *Generator) emitTypedInitList(t *ast.Type, list *ast.InitListExpr) string {
	typStr := g.goType(t)
	if t != nil && len(t.ArrayDims) > 0 && t.ArrayDims[0] != nil {
		// Fixed-size array with fewer initializers is valid in Go
	}
	var items []string
	for _, it := range list.Items {
		valStr := g.emitExpr(it.Value)
		if subList, ok := it.Value.(*ast.InitListExpr); ok {
			valStr = g.emitInitListBare(subList)
		}
		if it.Field != "" {
			items = append(items, fmt.Sprintf("%s: %s", sanitizeIdent(it.Field), valStr))
		} else if it.Index != nil {
			items = append(items, fmt.Sprintf("%s: %s", g.emitExpr(it.Index), valStr))
		} else {
			items = append(items, valStr)
		}
	}
	return fmt.Sprintf("%s{%s}", typStr, strings.Join(items, ", "))
}

func (g *Generator) emitInitListBare(list *ast.InitListExpr) string {
	var items []string
	for _, it := range list.Items {
		valStr := g.emitExpr(it.Value)
		if subList, ok := it.Value.(*ast.InitListExpr); ok {
			valStr = g.emitInitListBare(subList)
		}
		if it.Field != "" {
			items = append(items, fmt.Sprintf("%s: %s", sanitizeIdent(it.Field), valStr))
		} else if it.Index != nil {
			items = append(items, fmt.Sprintf("%s: %s", g.emitExpr(it.Index), valStr))
		} else {
			items = append(items, valStr)
		}
	}
	return fmt.Sprintf("{%s}", strings.Join(items, ", "))
}

func (g *Generator) emitStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.EmptyStmt:
		return
	case *ast.BlockStmt:
		g.writeln("{")
		g.indent++
		for _, st := range s.Stmts {
			g.emitStmt(st)
		}
		g.indent--
		g.writeln("}")
	case *ast.VarDecl:
		g.emitVarDecl(s, false)
	case *ast.ExprStmt:
		// Convert comma expression in statement position into separate statements
		if ce, ok := s.Expr.(*ast.CommaExpr); ok {
			for _, e := range ce.Exprs {
				g.writeln(g.emitExpr(e))
			}
			return
		}
		g.writeln(g.emitExpr(s.Expr))
	case *ast.ReturnStmt:
		if g.inMain {
			if s.Expr != nil {
				val := g.emitExpr(s.Expr)
				if val == "0" {
					g.writeln("return")
					return
				}
				g.addImport("os")
				g.writeln(fmt.Sprintf("os.Exit(%s)", val))
				return
			}
			g.writeln("return")
			return
		}
		if s.Expr == nil {
			g.writeln("return")
		} else {
			g.writeln("return " + g.emitExpr(s.Expr))
		}
	case *ast.IfStmt:
		g.emitIfStmt(s, false)
	case *ast.WhileStmt:
		g.writeln(fmt.Sprintf("for %s {", g.emitCond(s.Cond)))
		g.indent++
		g.emitStmtBody(s.Body)
		g.indent--
		g.writeln("}")
	case *ast.DoWhileStmt:
		g.writeln("for {")
		g.indent++
		g.emitStmtBody(s.Body)
		g.writeln(fmt.Sprintf("if !(%s) {", g.emitCond(s.Cond)))
		g.indent++
		g.writeln("break")
		g.indent--
		g.writeln("}")
		g.indent--
		g.writeln("}")
	case *ast.ForStmt:
		initStr := g.emitForInit(s.Init)
		condStr := ""
		if s.Cond != nil {
			condStr = g.emitCond(s.Cond)
		}
		postStr := ""
		if s.Post != nil {
			postStr = g.emitForPost(s.Post)
		}
		if initStr == "" && condStr == "" && postStr == "" {
			g.writeln("for {")
		} else if initStr == "" && postStr == "" {
			g.writeln(fmt.Sprintf("for %s {", condStr))
		} else {
			g.writeln(fmt.Sprintf("for %s; %s; %s {", initStr, condStr, postStr))
		}
		g.indent++
		g.emitStmtBody(s.Body)
		g.indent--
		g.writeln("}")
	case *ast.SwitchStmt:
		g.emitSwitchStmt(s)
	case *ast.BreakStmt:
		g.writeln("break")
	case *ast.ContinueStmt:
		g.writeln("continue")
	case *ast.GotoStmt:
		g.writeln("goto " + sanitizeIdent(s.Label))
	case *ast.LabelStmt:
		saved := g.indent
		if g.indent > 0 {
			g.indent--
		}
		g.writeln(sanitizeIdent(s.Label) + ":")
		g.indent = saved
		g.emitStmt(s.Stmt)
	}
}

func (g *Generator) emitIfStmt(s *ast.IfStmt, isElseIf bool) {
	head := "if "
	if isElseIf {
		head = "} else if "
	}
	cond := g.emitCond(s.Cond)
	if isElseIf {
		// Replace previous closing brace
		g.writeln(head + cond + " {")
	} else {
		g.writeln(head + cond + " {")
	}
	g.indent++
	g.emitStmtBody(s.Then)
	g.indent--
	if s.Else != nil {
		if elseIf, ok := s.Else.(*ast.IfStmt); ok {
			g.writeln("} else {")
			g.indent++
			g.emitIfStmt(elseIf, false)
			g.indent--
			g.writeln("}")
		} else {
			g.writeln("} else {")
			g.indent++
			g.emitStmtBody(s.Else)
			g.indent--
			g.writeln("}")
		}
	} else {
		g.writeln("}")
	}
}

func (g *Generator) emitStmtBody(s ast.Stmt) {
	if block, ok := s.(*ast.BlockStmt); ok {
		for _, inner := range block.Stmts {
			g.emitStmt(inner)
		}
		return
	}
	g.emitStmt(s)
}

func (g *Generator) emitForInit(s ast.Stmt) string {
	if s == nil {
		return ""
	}
	switch st := s.(type) {
	case *ast.VarDecl:
		if len(st.Items) == 1 {
			it := st.Items[0]
			g.localTypes[it.Name] = it.Type
			if it.Init != nil {
				return fmt.Sprintf("%s := %s", sanitizeIdent(it.Name), g.emitExpr(it.Init))
			}
			return fmt.Sprintf("%s := 0", sanitizeIdent(it.Name))
		}
		var names, vals []string
		for _, it := range st.Items {
			g.localTypes[it.Name] = it.Type
			names = append(names, sanitizeIdent(it.Name))
			if it.Init != nil {
				vals = append(vals, g.emitExpr(it.Init))
			} else {
				vals = append(vals, "0")
			}
		}
		return strings.Join(names, ", ") + " := " + strings.Join(vals, ", ")
	case *ast.ExprStmt:
		return g.emitForPost(st.Expr)
	}
	return ""
}

func (g *Generator) emitForPost(e ast.Expr) string {
	if ce, ok := e.(*ast.CommaExpr); ok {
		// Combine parallel assignments if possible: `i++, j--` -> handled via func or simple rewrite
		var lhs, rhs []string
		allSimple := true
		for _, sub := range ce.Exprs {
			if u, ok := sub.(*ast.UnaryExpr); ok && (u.Op == token.INC || u.Op == token.DEC) {
				op := "+ 1"
				if u.Op == token.DEC {
					op = "- 1"
				}
				name := g.emitExpr(u.Operand)
				lhs = append(lhs, name)
				rhs = append(rhs, fmt.Sprintf("%s %s", name, op))
			} else if b, ok := sub.(*ast.BinaryExpr); ok && b.Op == token.ASSIGN {
				lhs = append(lhs, g.emitExpr(b.LHS))
				rhs = append(rhs, g.emitExpr(b.RHS))
			} else {
				allSimple = false
				break
			}
		}
		if allSimple && len(lhs) > 0 {
			return strings.Join(lhs, ", ") + " = " + strings.Join(rhs, ", ")
		}
		// Fallback: emit first expression
		if len(ce.Exprs) > 0 {
			return g.emitExpr(ce.Exprs[0])
		}
	}
	return g.emitExpr(e)
}

func (g *Generator) emitSwitchStmt(s *ast.SwitchStmt) {
	g.writeln(fmt.Sprintf("switch %s {", g.emitExpr(s.Expr)))
	for i, c := range s.Cases {
		if c.Expr == nil {
			g.writeln("default:")
		} else {
			g.writeln(fmt.Sprintf("case %s:", g.emitExpr(c.Expr)))
		}
		g.indent++
		if len(c.Stmts) == 0 && i < len(s.Cases)-1 {
			// C empty fallthrough case
			g.writeln("fallthrough")
		} else {
			endsWithJump := false
			for idx, st := range c.Stmts {
				// Strip trailing `break;` inside Go switch cases (Go breaks automatically)
				if _, isBreak := st.(*ast.BreakStmt); isBreak && idx == len(c.Stmts)-1 {
					endsWithJump = true
					continue
				}
				if _, isRet := st.(*ast.ReturnStmt); isRet {
					endsWithJump = true
				}
				if _, isCont := st.(*ast.ContinueStmt); isCont {
					endsWithJump = true
				}
				if _, isGoto := st.(*ast.GotoStmt); isGoto {
					endsWithJump = true
				}
				g.emitStmt(st)
			}
			if !endsWithJump && i < len(s.Cases)-1 && c.Expr != nil {
				g.writeln("fallthrough")
			}
		}
		g.indent--
	}
	g.writeln("}")
}

func (g *Generator) emitCond(e ast.Expr) string {
	if isBoolExpr(e) {
		return g.emitExpr(e)
	}
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.BANG {
		if !isBoolExpr(u.Operand) {
			return fmt.Sprintf("(%s) == 0", g.emitExpr(u.Operand))
		}
	}
	if b, ok := e.(*ast.BinaryExpr); ok && (b.Op == token.AND || b.Op == token.OR) {
		return fmt.Sprintf("%s %s %s", g.emitCond(b.LHS), b.Op.String(), g.emitCond(b.RHS))
	}
	return fmt.Sprintf("%s != 0", g.emitExpr(e))
}

func isBoolExpr(e ast.Expr) bool {
	switch ex := e.(type) {
	case *ast.BinaryExpr:
		switch ex.Op {
		case token.EQ, token.NE, token.LT, token.LE, token.GT, token.GE, token.AND, token.OR:
			return true
		}
	case *ast.UnaryExpr:
		if ex.Op == token.BANG {
			return true
		}
	case *ast.IdentExpr:
		if ex.Name == "true" || ex.Name == "false" {
			return true
		}
	case *ast.CallExpr:
		if id, ok := ex.Callee.(*ast.IdentExpr); ok {
			switch id.Name {
			case "isalpha", "isdigit", "isspace":
				return true
			}
		}
	}
	return false
}

func (g *Generator) emitExpr(expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	switch e := expr.(type) {
	case *ast.IdentExpr:
		switch e.Name {
		case "NULL":
			return "nil"
		case "true", "false":
			return e.Name
		case "stdout":
			g.addImport("os")
			return "os.Stdout"
		case "stderr":
			g.addImport("os")
			return "os.Stderr"
		case "stdin":
			g.addImport("os")
			return "os.Stdin"
		}
		return sanitizeIdent(e.Name)

	case *ast.LiteralExpr:
		return formatLiteral(e.Kind, e.Lit)

	case *ast.BinaryExpr:
		op := e.Op.String()
		return fmt.Sprintf("%s %s %s", g.emitExprWithParens(e.LHS, e.Op, false), op, g.emitExprWithParens(e.RHS, e.Op, true))

	case *ast.UnaryExpr:
		operand := g.emitExpr(e.Operand)
		if e.Postfix {
			return operand + e.Op.String()
		}
		switch e.Op {
		case token.TILDE:
			// C bitwise NOT `~x` is Go `^x`
			return "^" + operand
		default:
			return e.Op.String() + operand
		}

	case *ast.TernaryExpr:
		retType := g.inferType(e.Then)
		if retType == "" {
			retType = "any"
		}
		return fmt.Sprintf("func() %s { if %s { return %s }; return %s }()",
			retType, g.emitCond(e.Cond), g.emitExpr(e.Then), g.emitExpr(e.Else))

	case *ast.CallExpr:
		if id, ok := e.Callee.(*ast.IdentExpr); ok {
			if mapped, ok := g.tryEmitStdlibCall(id.Name, e.Args); ok {
				return mapped
			}
		}
		return fmt.Sprintf("%s(%s)", g.emitExpr(e.Callee), g.emitArgs(e.Args))

	case *ast.IndexExpr:
		return fmt.Sprintf("%s[%s]", g.emitExpr(e.Base), g.emitExpr(e.Index))

	case *ast.MemberExpr:
		// In Go, both `.` and `->` use `.`
		return fmt.Sprintf("%s.%s", g.emitExpr(e.Base), sanitizeIdent(e.Field))

	case *ast.CastExpr:
		typ := g.goType(e.Type)
		if typ == "" {
			return g.emitExpr(e.Expr)
		}
		if e.Type != nil && e.Type.Pointer > 0 && typ != "string" {
			return fmt.Sprintf("(%s)(%s)", typ, g.emitExpr(e.Expr))
		}
		return fmt.Sprintf("%s(%s)", typ, g.emitExpr(e.Expr))

	case *ast.SizeofExpr:
		g.addImport("unsafe")
		if e.Type != nil {
			typ := g.goType(e.Type)
			var zero string
			if typ == "string" {
				zero = `""`
			} else if strings.HasPrefix(typ, "*") || typ == "any" || strings.HasPrefix(typ, "[]") {
				zero = fmt.Sprintf("(%s)(nil)", typ)
			} else {
				zero = fmt.Sprintf("%s(0)", typ)
			}
			return fmt.Sprintf("unsafe.Sizeof(%s)", zero)
		}
		return fmt.Sprintf("unsafe.Sizeof(%s)", g.emitExpr(e.Expr))

	case *ast.InitListExpr:
		return g.emitInitListBare(e)

	case *ast.CompoundLitExpr:
		return g.emitTypedInitList(e.Type, e.Init)

	case *ast.CommaExpr:
		if len(e.Exprs) == 0 {
			return ""
		}
		return g.emitExpr(e.Exprs[len(e.Exprs)-1])
	}
	return ""
}

func (g *Generator) emitExprWithParens(child ast.Expr, parentOp token.Type, isRight bool) string {
	s := g.emitExpr(child)
	if cb, ok := child.(*ast.BinaryExpr); ok {
		cp := opPrec(cb.Op)
		pp := opPrec(parentOp)
		if cp > 0 && pp > 0 && (cp < pp || (isRight && cp == pp && !isAssociative(parentOp))) {
			return "(" + s + ")"
		}
	}
	return s
}

func isAssociative(op token.Type) bool {
	return op == token.PLUS || op == token.STAR || op == token.AND || op == token.OR || op == token.AMP || op == token.PIPE || op == token.CARET
}

func opPrec(t token.Type) int {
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

func (g *Generator) inferType(e ast.Expr) string {
	switch ex := e.(type) {
	case *ast.LiteralExpr:
		switch ex.Kind {
		case token.INT:
			return "int"
		case token.FLOAT:
			return "float64"
		case token.CHAR:
			return "byte"
		case token.STRING:
			return "string"
		}
	case *ast.IdentExpr:
		if t, ok := g.localTypes[ex.Name]; ok {
			return g.goType(t)
		}
		if t, ok := g.globalTypes[ex.Name]; ok {
			return g.goType(t)
		}
	case *ast.CastExpr:
		return g.goType(ex.Type)
	case *ast.CallExpr:
		if id, ok := ex.Callee.(*ast.IdentExpr); ok {
			if t, ok := g.funcRetTypes[id.Name]; ok {
				return g.goType(t)
			}
		}
	case *ast.BinaryExpr:
		if isBoolExpr(ex) {
			return "bool"
		}
		if lt := g.inferType(ex.LHS); lt != "" {
			return lt
		}
	}
	return "int"
}

func formatLiteral(kind token.Type, lit string) string {
	switch kind {
	case token.INT:
		// Strip C integer suffixes U, L, UL, LL, ULL
		s := strings.TrimRight(lit, "uUlL")
		s = strings.ReplaceAll(s, "'", "_")
		if s == "" {
			return "0"
		}
		return s
	case token.FLOAT:
		// Strip C float suffixes f, F, l, L
		s := strings.TrimRight(lit, "fFlL")
		return s
	case token.CHAR, token.STRING:
		return lit
	}
	return lit
}

var goKeywords = map[string]bool{
	"break": false, "case": false, "chan": true, "const": false,
	"continue": false, "default": false, "defer": true, "else": false,
	"fallthrough": true, "for": false, "func": true, "go": true,
	"goto": false, "if": false, "import": true, "interface": true,
	"map": true, "package": true, "range": true, "return": false,
	"select": true, "struct": false, "switch": false, "type": true,
	"var": true,
}

func sanitizeIdent(name string) string {
	if goKeywords[name] {
		return name + "_"
	}
	return name
}
