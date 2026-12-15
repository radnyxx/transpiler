package transpiler

import (
	"fmt"
	"os"

	"github.com/radnyx/c2go/internal/codegen"
	"github.com/radnyx/c2go/internal/lexer"
	"github.com/radnyx/c2go/internal/parser"
	"github.com/radnyx/c2go/internal/preproc"
)

// Options configures the C-to-Go transpilation pipeline.
type Options struct {
	Package      string            // Go package name (default: "main")
	Defines      map[string]string // Extra -D preprocessor macros
	IncludePaths []string          // Extra -I include directories
	NoFmt        bool              // Skip go/format pass
}

// Transpile converts C source code into idiomatic Go source code.
func Transpile(filename, src string, opts Options) (string, error) {
	if opts.Package == "" {
		opts.Package = "main"
	}

	// 1. Preprocess
	pp := preproc.New(opts.Defines, opts.IncludePaths)
	ppRes, err := pp.Process(filename, src)
	if err != nil {
		return "", fmt.Errorf("preprocess error: %w", err)
	}

	// 2. Lex
	lex := lexer.New(filename, ppRes.Source)
	tokens := lex.Tokenize()

	// 3. Parse
	p := parser.New(tokens)
	astFile, err := p.ParseFile()
	if err != nil {
		return "", fmt.Errorf("parse error: %w", err)
	}

	// 4. Generate Go code (+ go/format)
	gen := codegen.New(codegen.Options{
		Package: opts.Package,
		NoFmt:   opts.NoFmt,
	})
	goSrc, err := gen.Generate(astFile)
	if err != nil {
		return "", fmt.Errorf("codegen error: %w", err)
	}
	return goSrc, nil
}

// TranspileFile reads a C source file and returns transpiled Go source code.
func TranspileFile(path string, opts Options) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return Transpile(path, string(data), opts)
}
