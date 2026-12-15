package codegen

import (
	"strings"

	"github.com/radnyx/c2go/internal/ast"
)

// mapBaseType converts a C base type name to its idiomatic Go equivalent.
func mapBaseType(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	switch name {
	case "void":
		return ""
	case "bool", "_Bool":
		return "bool"
	case "char":
		return "byte"
	case "signed char", "int8_t", "int_fast8_t", "int_least8_t":
		return "int8"
	case "unsigned char", "uint8_t", "uint_fast8_t", "uint_least8_t":
		return "uint8"
	case "short", "short int", "signed short", "signed short int", "int16_t", "int_fast16_t", "int_least16_t":
		return "int16"
	case "unsigned short", "unsigned short int", "uint16_t", "uint_fast16_t", "uint_least16_t":
		return "uint16"
	case "int", "signed", "signed int", "int32_t", "int_fast32_t", "int_least32_t":
		return "int"
	case "unsigned", "unsigned int", "uint32_t", "uint_fast32_t", "uint_least32_t":
		return "uint32"
	case "long", "long int", "signed long", "signed long int",
		"long long", "long long int", "signed long long", "signed long long int",
		"int64_t", "int_fast64_t", "int_least64_t", "ssize_t", "ptrdiff_t", "off_t", "time_t":
		return "int64"
	case "unsigned long", "unsigned long int",
		"unsigned long long", "unsigned long long int",
		"uint64_t", "uint_fast64_t", "uint_least64_t", "size_t":
		return "uint64"
	case "intptr_t":
		return "uintptr"
	case "uintptr_t":
		return "uintptr"
	case "float":
		return "float32"
	case "double", "long double":
		return "float64"
	case "FILE":
		return "os.File"
	default:
		return sanitizeIdent(name)
	}
}

func (g *Generator) goType(t *ast.Type) string {
	if t == nil {
		return "any"
	}

	// Function pointer type
	if t.FuncRet != nil {
		var b strings.Builder
		b.WriteString("func(")
		for i, p := range t.FuncArgs {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(g.goType(p.Type))
		}
		b.WriteByte(')')
		ret := g.goType(t.FuncRet)
		if ret != "" {
			b.WriteByte(' ')
			b.WriteString(ret)
		}
		return b.String()
	}

	// Inline anonymous struct
	if (t.IsStruct || t.IsUnion) && len(t.Fields) > 0 && t.Name == "" {
		var b strings.Builder
		b.WriteString("struct {\n")
		for _, f := range t.Fields {
			b.WriteString(sanitizeIdent(f.Name))
			b.WriteByte(' ')
			b.WriteString(g.goType(f.Type))
			b.WriteByte('\n')
		}
		b.WriteByte('}')
		return strings.Repeat("*", t.Pointer) + b.String()
	}

	// Special pointer cases
	base := mapBaseType(t.Name)
	if base == "" && t.Pointer > 0 {
		// void* -> any
		if t.Pointer == 1 {
			return "any"
		}
		return strings.Repeat("*", t.Pointer-1) + "any"
	}
	if (t.Name == "char" || t.Name == "signed char") && t.Pointer == 1 && len(t.ArrayDims) == 0 {
		// char* -> string (idiomatic Go)
		return "string"
	}
	if (t.Name == "char" || t.Name == "signed char") && t.Pointer == 2 && len(t.ArrayDims) == 0 {
		return "[]string"
	}
	if t.Name == "FILE" && t.Pointer == 1 {
		g.addImport("os")
		return "*os.File"
	}
	if t.IsEnum && t.Name == "" {
		base = "int"
	}

	// Apply array dimensions (left to right in C becomes outer to inner in Go)
	var prefix strings.Builder
	for _, dim := range t.ArrayDims {
		if dim == nil {
			prefix.WriteString("[]")
		} else {
			prefix.WriteByte('[')
			prefix.WriteString(g.emitExpr(dim))
			prefix.WriteByte(']')
		}
	}
	// If it's a pointer to a primitive/struct
	if t.Pointer > 0 && len(t.ArrayDims) == 0 {
		return strings.Repeat("*", t.Pointer) + base
	}
	if t.Pointer > 0 && len(t.ArrayDims) > 0 {
		return prefix.String() + strings.Repeat("*", t.Pointer) + base
	}
	return prefix.String() + base
}

func (g *Generator) goParamType(t *ast.Type) string {
	// In C, array parameters decay to slices in idiomatic Go
	if t != nil && len(t.ArrayDims) > 0 {
		c := *t
		dims := make([]ast.Expr, len(t.ArrayDims))
		for i := range dims {
			dims[i] = nil // []T slice parameter
		}
		c.ArrayDims = dims
		return g.goType(&c)
	}
	return g.goType(t)
}

func isZeroSizedType(t *ast.Type) bool {
	if t == nil {
		return true
	}
	return t.Name == "void" && t.Pointer == 0 && len(t.ArrayDims) == 0
}
