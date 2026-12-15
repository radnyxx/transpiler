package ast

import "github.com/radnyx/c2go/internal/token"

// File represents a parsed C translation unit.
type File struct {
	Decls []Decl
}

// Type represents a C type specifier/declarator.
type Type struct {
	Name      string       // base type name (e.g., "int", "unsigned long", "MyStruct")
	Pointer   int          // pointer indirection level (0, 1, 2, ...)
	ArrayDims []Expr       // array dimensions; nil element means unsized []
	IsConst   bool
	IsStatic  bool
	IsExtern  bool
	IsInline  bool
	IsStruct  bool
	IsUnion   bool
	IsEnum    bool
	Fields    []Field      // inline struct/union definition
	EnumVals  []EnumValue  // inline enum definition
	FuncRet   *Type        // non-nil for function pointer types
	FuncArgs  []Param      // parameters for function pointer types
	Variadic  bool
}

// Field represents a struct or union field.
type Field struct {
	Name string
	Type *Type
}

// EnumValue represents an enumerator constant.
type EnumValue struct {
	Name  string
	Value Expr // may be nil
}

// Param represents a function parameter.
type Param struct {
	Name string
	Type *Type
}

// Decl is a top-level C declaration.
type Decl interface {
	declNode()
}

// FuncDecl represents a function declaration or definition.
type FuncDecl struct {
	Pos      token.Pos
	Name     string
	RetType  *Type
	Params   []Param
	Variadic bool
	Body     *BlockStmt // nil for forward declaration / prototype
	IsStatic bool
	IsExtern bool
}

func (*FuncDecl) declNode() {}

// VarDecl represents a global or local variable declaration (possibly multi-declarator).
type VarDecl struct {
	Pos      token.Pos
	Items    []VarItem
	IsStatic bool
	IsExtern bool
	IsConst  bool
}

// VarItem is a single variable name, type, and optional initializer.
type VarItem struct {
	Name string
	Type *Type
	Init Expr // may be nil
}

func (*VarDecl) declNode() {}
func (*VarDecl) stmtNode() {}

// TypedefDecl represents a typedef declaration.
type TypedefDecl struct {
	Pos  token.Pos
	Name string
	Type *Type
}

func (*TypedefDecl) declNode() {}

// StructDecl represents a standalone struct/union definition.
type StructDecl struct {
	Pos     token.Pos
	Name    string
	IsUnion bool
	Fields  []Field
}

func (*StructDecl) declNode() {}

// EnumDecl represents a standalone enum definition.
type EnumDecl struct {
	Pos    token.Pos
	Name   string
	Values []EnumValue
}

func (*EnumDecl) declNode() {}

// Stmt is a C statement.
type Stmt interface {
	stmtNode()
}

// BlockStmt represents { stmt... }.
type BlockStmt struct {
	Pos   token.Pos
	Stmts []Stmt
}

func (*BlockStmt) stmtNode() {}

// EmptyStmt represents a standalone semicolon `;`.
type EmptyStmt struct {
	Pos token.Pos
}

func (*EmptyStmt) stmtNode() {}

// ExprStmt wraps an expression statement.
type ExprStmt struct {
	Expr Expr
}

func (*ExprStmt) stmtNode() {}

// ReturnStmt represents `return [expr];`.
type ReturnStmt struct {
	Pos  token.Pos
	Expr Expr // may be nil
}

func (*ReturnStmt) stmtNode() {}

// IfStmt represents `if (cond) then [else elseStmt]`.
type IfStmt struct {
	Pos  token.Pos
	Cond Expr
	Then Stmt
	Else Stmt // may be nil
}

func (*IfStmt) stmtNode() {}

// WhileStmt represents `while (cond) body`.
type WhileStmt struct {
	Pos  token.Pos
	Cond Expr
	Body Stmt
}

func (*WhileStmt) stmtNode() {}

// DoWhileStmt represents `do body while (cond);`.
type DoWhileStmt struct {
	Pos  token.Pos
	Body Stmt
	Cond Expr
}

func (*DoWhileStmt) stmtNode() {}

// ForStmt represents `for (init; cond; post) body`.
type ForStmt struct {
	Pos  token.Pos
	Init Stmt // may be *VarDecl, *ExprStmt, or nil
	Cond Expr // may be nil
	Post Expr // may be nil
	Body Stmt
}

func (*ForStmt) stmtNode() {}

// SwitchStmt represents `switch (expr) { cases... }`.
type SwitchStmt struct {
	Pos   token.Pos
	Expr  Expr
	Cases []CaseClause
}

func (*SwitchStmt) stmtNode() {}

// CaseClause represents `case expr:` or `default:`.
type CaseClause struct {
	Pos   token.Pos
	Expr  Expr // nil for default
	Stmts []Stmt
}

// BreakStmt represents `break;`.
type BreakStmt struct {
	Pos token.Pos
}

func (*BreakStmt) stmtNode() {}

// ContinueStmt represents `continue;`.
type ContinueStmt struct {
	Pos token.Pos
}

func (*ContinueStmt) stmtNode() {}

// GotoStmt represents `goto label;`.
type GotoStmt struct {
	Pos   token.Pos
	Label string
}

func (*GotoStmt) stmtNode() {}

// LabelStmt represents `label: stmt`.
type LabelStmt struct {
	Pos   token.Pos
	Label string
	Stmt  Stmt
}

func (*LabelStmt) stmtNode() {}

// Expr is a C expression.
type Expr interface {
	exprNode()
}

// IdentExpr represents an identifier.
type IdentExpr struct {
	Pos  token.Pos
	Name string
}

func (*IdentExpr) exprNode() {}

// LiteralExpr represents an int, float, char, or string literal.
type LiteralExpr struct {
	Pos  token.Pos
	Kind token.Type // INT, FLOAT, CHAR, STRING
	Lit  string
}

func (*LiteralExpr) exprNode() {}

// BinaryExpr represents a binary or assignment expression.
type BinaryExpr struct {
	Pos token.Pos
	Op  token.Type
	LHS Expr
	RHS Expr
}

func (*BinaryExpr) exprNode() {}

// UnaryExpr represents a prefix or postfix unary expression.
type UnaryExpr struct {
	Pos     token.Pos
	Op      token.Type
	Operand Expr
	Postfix bool
}

func (*UnaryExpr) exprNode() {}

// TernaryExpr represents `cond ? thenExpr : elseExpr`.
type TernaryExpr struct {
	Pos  token.Pos
	Cond Expr
	Then Expr
	Else Expr
}

func (*TernaryExpr) exprNode() {}

// CallExpr represents `callee(args...)`.
type CallExpr struct {
	Pos    token.Pos
	Callee Expr
	Args   []Expr
}

func (*CallExpr) exprNode() {}

// IndexExpr represents `base[index]`.
type IndexExpr struct {
	Pos   token.Pos
	Base  Expr
	Index Expr
}

func (*IndexExpr) exprNode() {}

// MemberExpr represents `base.field` or `base->field`.
type MemberExpr struct {
	Pos   token.Pos
	Base  Expr
	Field string
	Arrow bool
}

func (*MemberExpr) exprNode() {}

// CastExpr represents `(Type)expr`.
type CastExpr struct {
	Pos  token.Pos
	Type *Type
	Expr Expr
}

func (*CastExpr) exprNode() {}

// SizeofExpr represents `sizeof(Type)` or `sizeof expr`.
type SizeofExpr struct {
	Pos  token.Pos
	Type *Type // non-nil for sizeof(Type)
	Expr Expr  // non-nil for sizeof(expr)
}

func (*SizeofExpr) exprNode() {}

// InitListExpr represents `{ a, b, .x = c }`.
type InitListExpr struct {
	Pos   token.Pos
	Items []InitItem
}

// InitItem represents an element in an initializer list.
type InitItem struct {
	Field string // non-empty for designated initializer `.field = val`
	Index Expr   // non-nil for designated initializer `[idx] = val`
	Value Expr
}

func (*InitListExpr) exprNode() {}

// CompoundLitExpr represents `(Type){ init... }`.
type CompoundLitExpr struct {
	Pos  token.Pos
	Type *Type
	Init *InitListExpr
}

func (*CompoundLitExpr) exprNode() {}

// CommaExpr represents `a, b` (sequence expression).
type CommaExpr struct {
	Pos   token.Pos
	Exprs []Expr
}

func (*CommaExpr) exprNode() {}
