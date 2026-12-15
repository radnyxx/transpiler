package preproc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

type macro struct {
	name   string
	params []string // nil for object-like macro
	body   string
}

type condFrame struct {
	parentActive bool
	active       bool
	seenTrue     bool
}

// Result holds the preprocessed C source and metadata collected during preprocessing.
type Result struct {
	Source   string
	Includes []string
	Defines  map[string]string
}

// Preprocessor performs lightweight C preprocessing suitable for transpilation.
type Preprocessor struct {
	defines      map[string]macro
	includes     []string
	includePaths []string
	includedOnce map[string]bool
	condStack    []condFrame
	depth        int
}

// New creates a new Preprocessor with optional initial -D defines and include paths.
func New(initialDefines map[string]string, includePaths []string) *Preprocessor {
	p := &Preprocessor{
		defines:      make(map[string]macro),
		includePaths: includePaths,
		includedOnce: make(map[string]bool),
	}
	// Built-in standard aliases that are convenient in C99/C11
	p.defines["__STDC__"] = macro{name: "__STDC__", body: "1"}
	p.defines["__STDC_VERSION__"] = macro{name: "__STDC_VERSION__", body: "201112L"}
	for k, v := range initialDefines {
		p.defines[k] = macro{name: k, body: v}
	}
	return p
}

// Process preprocesses C source from file.
func (p *Preprocessor) Process(file, src string) (*Result, error) {
	out, err := p.processFile(file, src)
	if err != nil {
		return nil, err
	}
	flatDefines := make(map[string]string, len(p.defines))
	for k, m := range p.defines {
		if m.params == nil {
			flatDefines[k] = m.body
		}
	}
	return &Result{
		Source:   out,
		Includes: p.includes,
		Defines:  flatDefines,
	}, nil
}

func (p *Preprocessor) isActive() bool {
	if len(p.condStack) == 0 {
		return true
	}
	return p.condStack[len(p.condStack)-1].active
}

func (p *Preprocessor) processFile(file, src string) (string, error) {
	if p.depth > 32 {
		return "", fmt.Errorf("include recursion depth exceeded at %s", file)
	}
	p.depth++
	defer func() { p.depth-- }()

	// Normalize line endings and join backslash continuations
	src = strings.ReplaceAll(src, "\r\n", "\n")
	lines := joinContinuations(src)

	var out strings.Builder
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "#") {
			directive := strings.TrimSpace(trimmed[1:])
			expanded, err := p.handleDirective(file, directive)
			if err != nil {
				return "", err
			}
			if expanded != "" {
				out.WriteString(expanded)
			}
			out.WriteByte('\n')
			continue
		}

		if !p.isActive() {
			out.WriteByte('\n')
			continue
		}

		out.WriteString(p.expandMacros(line, 0))
		out.WriteByte('\n')
	}

	return out.String(), nil
}

func joinContinuations(src string) []string {
	raw := strings.Split(src, "\n")
	var out []string
	var buf strings.Builder
	inCont := false
	for _, l := range raw {
		if strings.HasSuffix(l, "\\") {
			buf.WriteString(strings.TrimSuffix(l, "\\"))
			inCont = true
		} else {
			if inCont {
				buf.WriteString(l)
				out = append(out, buf.String())
				buf.Reset()
				inCont = false
			} else {
				out = append(out, l)
			}
		}
	}
	if inCont {
		out = append(out, buf.String())
	}
	return out
}

func (p *Preprocessor) handleDirective(file, directive string) (string, error) {
	if directive == "" {
		return "", nil
	}
	// Strip trailing line comment from directive
	if idx := findLineComment(directive); idx >= 0 {
		directive = strings.TrimSpace(directive[:idx])
	}

	cmd, rest := splitFirstWord(directive)
	rest = strings.TrimSpace(rest)

	switch cmd {
	case "ifdef":
		parent := p.isActive()
		_, exists := p.defines[rest]
		cond := parent && exists
		p.condStack = append(p.condStack, condFrame{parentActive: parent, active: cond, seenTrue: cond})
		return "", nil

	case "ifndef":
		parent := p.isActive()
		_, exists := p.defines[rest]
		cond := parent && !exists
		p.condStack = append(p.condStack, condFrame{parentActive: parent, active: cond, seenTrue: cond})
		return "", nil

	case "if":
		parent := p.isActive()
		cond := parent && p.evalCond(rest)
		p.condStack = append(p.condStack, condFrame{parentActive: parent, active: cond, seenTrue: cond})
		return "", nil

	case "elif":
		if len(p.condStack) == 0 {
			return "", fmt.Errorf("unexpected #elif in %s", file)
		}
		f := &p.condStack[len(p.condStack)-1]
		if f.parentActive && !f.seenTrue && p.evalCond(rest) {
			f.active = true
			f.seenTrue = true
		} else {
			f.active = false
		}
		return "", nil

	case "else":
		if len(p.condStack) == 0 {
			return "", fmt.Errorf("unexpected #else in %s", file)
		}
		f := &p.condStack[len(p.condStack)-1]
		f.active = f.parentActive && !f.seenTrue
		f.seenTrue = true
		return "", nil

	case "endif":
		if len(p.condStack) == 0 {
			return "", fmt.Errorf("unexpected #endif in %s", file)
		}
		p.condStack = p.condStack[:len(p.condStack)-1]
		return "", nil
	}

	if !p.isActive() {
		return "", nil
	}

	switch cmd {
	case "include":
		return p.handleInclude(file, rest)
	case "define":
		p.handleDefine(rest)
	case "undef":
		name, _ := splitFirstWord(rest)
		delete(p.defines, name)
	case "pragma":
		if strings.TrimSpace(rest) == "once" && file != "" {
			abs, err := filepath.Abs(file)
			if err == nil {
				p.includedOnce[abs] = true
			}
		}
	}
	return "", nil
}

func (p *Preprocessor) handleInclude(file, rest string) (string, error) {
	if strings.HasPrefix(rest, "<") && strings.Contains(rest, ">") {
		end := strings.IndexByte(rest, '>')
		hdr := rest[1:end]
		p.includes = append(p.includes, hdr)
		return "", nil
	}
	if strings.HasPrefix(rest, "\"") {
		end := strings.IndexByte(rest[1:], '"')
		if end < 0 {
			return "", nil
		}
		hdr := rest[1 : 1+end]
		p.includes = append(p.includes, hdr)

		// Try to inline local header file if it exists
		candidates := make([]string, 0, len(p.includePaths)+1)
		if file != "" {
			candidates = append(candidates, filepath.Join(filepath.Dir(file), hdr))
		}
		for _, dir := range p.includePaths {
			candidates = append(candidates, filepath.Join(dir, hdr))
		}
		for _, path := range candidates {
			abs, err := filepath.Abs(path)
			if err != nil {
				continue
			}
			if p.includedOnce[abs] {
				return "", nil
			}
			data, err := os.ReadFile(abs)
			if err == nil {
				return p.processFile(abs, string(data))
			}
		}
	}
	return "", nil
}

func (p *Preprocessor) handleDefine(rest string) {
	if rest == "" {
		return
	}
	i := 0
	for i < len(rest) && isIdentChar(rest[i]) {
		i++
	}
	if i == 0 {
		return
	}
	name := rest[:i]
	// Function-like macro ONLY if '(' immediately follows name (no whitespace)
	if i < len(rest) && rest[i] == '(' {
		closeIdx := strings.IndexByte(rest[i:], ')')
		if closeIdx < 0 {
			return
		}
		paramStr := strings.TrimSpace(rest[i+1 : i+closeIdx])
		var params []string
		if paramStr != "" {
			for _, ps := range strings.Split(paramStr, ",") {
				params = append(params, strings.TrimSpace(ps))
			}
		}
		body := strings.TrimSpace(rest[i+closeIdx+1:])
		p.defines[name] = macro{name: name, params: params, body: body}
		return
	}

	body := strings.TrimSpace(rest[i:])
	p.defines[name] = macro{name: name, params: nil, body: body}
}

func (p *Preprocessor) expandMacros(line string, depth int) string {
	if depth > 16 || len(p.defines) == 0 {
		return line
	}
	var out strings.Builder
	i := 0
	for i < len(line) {
		ch := line[i]
		// Preserve string and char literals verbatim
		if ch == '"' || ch == '\'' {
			end := skipQuoted(line, i)
			out.WriteString(line[i:end])
			i = end
			continue
		}
		// Preserve line comments
		if ch == '/' && i+1 < len(line) && line[i+1] == '/' {
			out.WriteString(line[i:])
			break
		}
		// Preserve block comments
		if ch == '/' && i+1 < len(line) && line[i+1] == '*' {
			end := strings.Index(line[i+2:], "*/")
			if end >= 0 {
				out.WriteString(line[i : i+2+end+2])
				i = i + 2 + end + 2
			} else {
				out.WriteString(line[i:])
				break
			}
			continue
		}
		if isIdentStart(ch) {
			j := i
			for j < len(line) && isIdentChar(line[j]) {
				j++
			}
			ident := line[i:j]
			if m, ok := p.defines[ident]; ok {
				if m.params == nil {
					expanded := p.expandMacros(m.body, depth+1)
					out.WriteString(expanded)
					i = j
					continue
				}
				// Function-like macro: skip optional space before '('
				k := j
				for k < len(line) && (line[k] == ' ' || line[k] == '\t') {
					k++
				}
				if k < len(line) && line[k] == '(' {
					args, nextIdx, ok := parseMacroArgs(line, k)
					if ok {
						body := substituteMacroArgs(m.params, args, m.body)
						out.WriteString(p.expandMacros(body, depth+1))
						i = nextIdx
						continue
					}
				}
			}
			out.WriteString(ident)
			i = j
			continue
		}
		out.WriteByte(ch)
		i++
	}
	return out.String()
}

func parseMacroArgs(s string, openParen int) ([]string, int, bool) {
	var args []string
	depth := 0
	start := openParen + 1
	for i := openParen; i < len(s); i++ {
		c := s[i]
		if c == '"' || c == '\'' {
			i = skipQuoted(s, i) - 1
			continue
		}
		if c == '(' {
			depth++
		} else if c == ')' {
			depth--
			if depth == 0 {
				arg := strings.TrimSpace(s[start:i])
				if len(args) > 0 || arg != "" {
					args = append(args, arg)
				}
				return args, i + 1, true
			}
		} else if c == ',' && depth == 1 {
			args = append(args, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	return nil, openParen, false
}

func substituteMacroArgs(params, args []string, body string) string {
	paramMap := make(map[string]string, len(params))
	for idx, pName := range params {
		if idx < len(args) {
			paramMap[pName] = args[idx]
		}
	}
	var out strings.Builder
	i := 0
	for i < len(body) {
		ch := body[i]
		if ch == '"' || ch == '\'' {
			end := skipQuoted(body, i)
			out.WriteString(body[i:end])
			i = end
			continue
		}
		if isIdentStart(ch) {
			j := i
			for j < len(body) && isIdentChar(body[j]) {
				j++
			}
			ident := body[i:j]
			if val, ok := paramMap[ident]; ok {
				out.WriteString(val)
			} else {
				out.WriteString(ident)
			}
			i = j
			continue
		}
		out.WriteByte(ch)
		i++
	}
	return out.String()
}

// evalCond evaluates simple #if / #elif expressions.
func (p *Preprocessor) evalCond(expr string) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return false
	}
	// Replace defined(X) and defined X
	expr = p.replaceDefined(expr)
	// Expand object macros
	expr = p.expandMacros(expr, 0)
	expr = strings.TrimSpace(expr)

	// Handle logical OR
	if idx := findTopLevelOp(expr, "||"); idx >= 0 {
		return p.evalCond(expr[:idx]) || p.evalCond(expr[idx+2:])
	}
	// Handle logical AND
	if idx := findTopLevelOp(expr, "&&"); idx >= 0 {
		return p.evalCond(expr[:idx]) && p.evalCond(expr[idx+2:])
	}
	// Handle parens
	if strings.HasPrefix(expr, "(") && strings.HasSuffix(expr, ")") && matchingParen(expr) == len(expr)-1 {
		return p.evalCond(expr[1 : len(expr)-1])
	}
	// Handle negation
	if strings.HasPrefix(expr, "!") {
		return !p.evalCond(expr[1:])
	}
	// Simple numeric comparisons
	for _, op := range []string{"==", "!=", "<=", ">=", "<", ">"} {
		if idx := findTopLevelOp(expr, op); idx >= 0 {
			lhs := parseIntLit(expr[:idx])
			rhs := parseIntLit(expr[idx+len(op):])
			switch op {
			case "==":
				return lhs == rhs
			case "!=":
				return lhs != rhs
			case "<=":
				return lhs <= rhs
			case ">=":
				return lhs >= rhs
			case "<":
				return lhs < rhs
			case ">":
				return lhs > rhs
			}
		}
	}
	return parseIntLit(expr) != 0
}

func (p *Preprocessor) replaceDefined(expr string) string {
	var out strings.Builder
	i := 0
	for i < len(expr) {
		if isIdentStart(expr[i]) {
			j := i
			for j < len(expr) && isIdentChar(expr[j]) {
				j++
			}
			word := expr[i:j]
			if word == "defined" {
				k := j
				for k < len(expr) && (expr[k] == ' ' || expr[k] == '\t') {
					k++
				}
				hasParen := false
				if k < len(expr) && expr[k] == '(' {
					hasParen = true
					k++
					for k < len(expr) && (expr[k] == ' ' || expr[k] == '\t') {
						k++
					}
				}
				start := k
				for k < len(expr) && isIdentChar(expr[k]) {
					k++
				}
				name := expr[start:k]
				if hasParen {
					for k < len(expr) && (expr[k] == ' ' || expr[k] == '\t') {
						k++
					}
					if k < len(expr) && expr[k] == ')' {
						k++
					}
				}
				if _, ok := p.defines[name]; ok {
					out.WriteByte('1')
				} else {
					out.WriteByte('0')
				}
				i = k
				continue
			}
			out.WriteString(word)
			i = j
			continue
		}
		out.WriteByte(expr[i])
		i++
	}
	return out.String()
}

func parseIntLit(s string) int64 {
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, "uUlL")
	if s == "" {
		return 0
	}
	v, err := strconv.ParseInt(s, 0, 64)
	if err != nil {
		return 0
	}
	return v
}

func findTopLevelOp(s, op string) int {
	depth := 0
	for i := 0; i <= len(s)-len(op); i++ {
		if s[i] == '(' {
			depth++
		} else if s[i] == ')' {
			depth--
		} else if depth == 0 && s[i:i+len(op)] == op {
			return i
		}
	}
	return -1
}

func matchingParen(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '(' {
			depth++
		} else if s[i] == ')' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func skipQuoted(s string, start int) int {
	q := s[start]
	i := start + 1
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			i += 2
			continue
		}
		if s[i] == q {
			return i + 1
		}
		i++
	}
	return len(s)
}

func findLineComment(s string) int {
	for i := 0; i < len(s)-1; i++ {
		if s[i] == '"' || s[i] == '\'' {
			i = skipQuoted(s, i) - 1
			continue
		}
		if s[i] == '/' && s[i+1] == '/' {
			return i
		}
	}
	return -1
}

func splitFirstWord(s string) (string, string) {
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' {
			return s[:i], s[i+1:]
		}
	}
	return s, ""
}

func isIdentStart(c byte) bool {
	return c == '_' || unicode.IsLetter(rune(c))
}

func isIdentChar(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}
