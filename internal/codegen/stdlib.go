package codegen

import (
	"fmt"
	"strings"

	"github.com/radnyx/c2go/internal/ast"
)

// tryEmitStdlibCall translates common C standard library function calls
// into idiomatic Go equivalents. Returns ("", false) if not a known stdlib call.
func (g *Generator) tryEmitStdlibCall(name string, args []ast.Expr) (string, bool) {
	switch name {
	case "printf":
		g.addImport("fmt")
		return fmt.Sprintf("fmt.Printf(%s)", g.emitArgs(args)), true

	case "sprintf":
		if len(args) >= 2 {
			g.addImport("fmt")
			dst := g.emitExpr(args[0])
			return fmt.Sprintf("%s = fmt.Sprintf(%s)", dst, g.emitArgs(args[1:])), true
		}

	case "snprintf":
		if len(args) >= 3 {
			g.addImport("fmt")
			dst := g.emitExpr(args[0])
			return fmt.Sprintf("%s = fmt.Sprintf(%s)", dst, g.emitArgs(args[2:])), true
		}

	case "fprintf":
		if len(args) >= 2 {
			g.addImport("fmt")
			stream := g.emitExpr(args[0])
			if stream == "stderr" {
				g.addImport("os")
				stream = "os.Stderr"
			} else if stream == "stdout" {
				g.addImport("os")
				stream = "os.Stdout"
			}
			return fmt.Sprintf("fmt.Fprintf(%s, %s)", stream, g.emitArgs(args[1:])), true
		}

	case "puts":
		g.addImport("fmt")
		return fmt.Sprintf("fmt.Println(%s)", g.emitArgs(args)), true

	case "putchar":
		if len(args) == 1 {
			g.addImport("fmt")
			return fmt.Sprintf("fmt.Printf(\"%%c\", %s)", g.emitExpr(args[0])), true
		}

	case "strlen":
		if len(args) == 1 {
			return fmt.Sprintf("len(%s)", g.emitExpr(args[0])), true
		}

	case "strcmp":
		if len(args) == 2 {
			g.addImport("strings")
			return fmt.Sprintf("strings.Compare(%s, %s)", g.emitExpr(args[0]), g.emitExpr(args[1])), true
		}

	case "strcpy":
		if len(args) == 2 {
			return fmt.Sprintf("%s = %s", g.emitExpr(args[0]), g.emitExpr(args[1])), true
		}

	case "strcat":
		if len(args) == 2 {
			return fmt.Sprintf("%s += %s", g.emitExpr(args[0]), g.emitExpr(args[1])), true
		}

	case "memcpy":
		if len(args) == 3 {
			return fmt.Sprintf("copy(%s, %s)", g.emitExpr(args[0]), g.emitExpr(args[1])), true
		}

	case "memset":
		if len(args) == 3 {
			dst := g.emitExpr(args[0])
			val := g.emitExpr(args[1])
			return fmt.Sprintf("for i := range %s { %s[i] = %s }", dst, dst, val), true
		}

	case "exit":
		g.addImport("os")
		return fmt.Sprintf("os.Exit(%s)", g.emitArgs(args)), true

	case "atoi":
		if len(args) == 1 {
			g.addImport("strconv")
			return fmt.Sprintf("func() int { v, _ := strconv.Atoi(%s); return v }()", g.emitExpr(args[0])), true
		}

	case "atof":
		if len(args) == 1 {
			g.addImport("strconv")
			return fmt.Sprintf("func() float64 { v, _ := strconv.ParseFloat(%s, 64); return v }()", g.emitExpr(args[0])), true
		}

	case "free":
		// Go is garbage collected; free is a no-op.
		return "_ = " + g.emitArgs(args), true

	case "abs":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("int(math.Abs(float64(%s)))", g.emitExpr(args[0])), true
		}

	case "fabs", "fabsf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Abs(float64(%s))", g.emitExpr(args[0])), true
		}

	case "sqrt", "sqrtf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Sqrt(float64(%s))", g.emitExpr(args[0])), true
		}

	case "pow", "powf":
		if len(args) == 2 {
			g.addImport("math")
			return fmt.Sprintf("math.Pow(float64(%s), float64(%s))", g.emitExpr(args[0]), g.emitExpr(args[1])), true
		}

	case "sin", "sinf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Sin(float64(%s))", g.emitExpr(args[0])), true
		}

	case "cos", "cosf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Cos(float64(%s))", g.emitExpr(args[0])), true
		}

	case "tan", "tanf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Tan(float64(%s))", g.emitExpr(args[0])), true
		}

	case "floor", "floorf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Floor(float64(%s))", g.emitExpr(args[0])), true
		}

	case "ceil", "ceilf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Ceil(float64(%s))", g.emitExpr(args[0])), true
		}

	case "round", "roundf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Round(float64(%s))", g.emitExpr(args[0])), true
		}

	case "log", "logf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Log(float64(%s))", g.emitExpr(args[0])), true
		}

	case "log10":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Log10(float64(%s))", g.emitExpr(args[0])), true
		}

	case "log2":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Log2(float64(%s))", g.emitExpr(args[0])), true
		}

	case "exp", "expf":
		if len(args) == 1 {
			g.addImport("math")
			return fmt.Sprintf("math.Exp(float64(%s))", g.emitExpr(args[0])), true
		}

	case "fmin":
		if len(args) == 2 {
			g.addImport("math")
			return fmt.Sprintf("math.Min(float64(%s), float64(%s))", g.emitExpr(args[0]), g.emitExpr(args[1])), true
		}

	case "fmax":
		if len(args) == 2 {
			g.addImport("math")
			return fmt.Sprintf("math.Max(float64(%s), float64(%s))", g.emitExpr(args[0]), g.emitExpr(args[1])), true
		}

	case "isalpha":
		if len(args) == 1 {
			g.addImport("unicode")
			return fmt.Sprintf("unicode.IsLetter(rune(%s))", g.emitExpr(args[0])), true
		}

	case "isdigit":
		if len(args) == 1 {
			g.addImport("unicode")
			return fmt.Sprintf("unicode.IsDigit(rune(%s))", g.emitExpr(args[0])), true
		}

	case "isspace":
		if len(args) == 1 {
			g.addImport("unicode")
			return fmt.Sprintf("unicode.IsSpace(rune(%s))", g.emitExpr(args[0])), true
		}

	case "toupper":
		if len(args) == 1 {
			g.addImport("unicode")
			return fmt.Sprintf("unicode.ToUpper(rune(%s))", g.emitExpr(args[0])), true
		}

	case "tolower":
		if len(args) == 1 {
			g.addImport("unicode")
			return fmt.Sprintf("unicode.ToLower(rune(%s))", g.emitExpr(args[0])), true
		}
	}
	return "", false
}

func (g *Generator) emitArgs(args []ast.Expr) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = g.emitExpr(a)
	}
	return strings.Join(parts, ", ")
}
