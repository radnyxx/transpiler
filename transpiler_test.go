package c2go_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/radnyx/c2go/internal/transpiler"
)

func TestTranspilePreprocessor(t *testing.T) {
	src := `
#define LIMIT 5
#define DOUBLE(x) ((x) * 2)
#define FEATURE 1

int compute(void) {
#ifdef FEATURE
    return DOUBLE(LIMIT);
#else
    return 0;
#endif
}
`
	out, err := transpiler.Transpile("macro.c", src, transpiler.Options{})
	if err != nil {
		t.Fatalf("Transpile failed: %v", err)
	}
	if !strings.Contains(out, "return 5 * 2") {
		t.Errorf("expected expanded macro in output, got:\n%s", out)
	}
}

func TestTranspileTypesAndTypedef(t *testing.T) {
	src := `
#include <stdint.h>
typedef unsigned long u64;

enum Color {
    RED = 0,
    GREEN,
    BLUE
};

struct Node {
    int32_t value;
    struct Node *next;
    u64 id;
};

void *identity(void *p) {
    return p;
}
`
	out, err := transpiler.Transpile("types.c", src, transpiler.Options{})
	if err != nil {
		t.Fatalf("Transpile failed: %v", err)
	}
	for _, want := range []string{
		"type u64 = uint64",
		"type Color int",
		"RED Color = 0",
		"value int",
		"*Node",
		"func identity(p any) any",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output:\n%s", want, out)
		}
	}
}

func TestTranspileControlFlowAndKeywordEscape(t *testing.T) {
	src := `
int classify(int type) {
    int result = 0;
    do {
        result += 1;
    } while (result < type);

    switch (result) {
    case 1:
    case 2:
        result = 10;
        break;
    default:
        result = 20;
        break;
    }
    return result > 5 ? result : 0;
}
`
	out, err := transpiler.Transpile("cf.c", src, transpiler.Options{})
	if err != nil {
		t.Fatalf("Transpile failed: %v", err)
	}
	for _, want := range []string{
		"func classify(type_ int) int",
		"fallthrough",
		"if !(result < type_)",
		"switch result",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output:\n%s", want, out)
		}
	}
}

func TestTranspileExamplesEndToEnd(t *testing.T) {
	examples, err := filepath.Glob("examples/*.c")
	if err != nil || len(examples) == 0 {
		t.Fatalf("no example files found")
	}

	_, hasGCC := exec.LookPath("gcc")
	tmpDir := t.TempDir()

	for _, ex := range examples {
		name := filepath.Base(ex)
		t.Run(name, func(t *testing.T) {
			goSrc, err := transpiler.TranspileFile(ex, transpiler.Options{})
			if err != nil {
				t.Fatalf("TranspileFile(%s) failed: %v", ex, err)
			}

			goFile := filepath.Join(tmpDir, strings.TrimSuffix(name, ".c")+".go")
			if err := os.WriteFile(goFile, []byte(goSrc), 0o644); err != nil {
				t.Fatalf("write go file: %v", err)
			}

			// Run transpiled Go code
			goCmd := exec.Command("go", "run", goFile)
			var goOut, goErr bytes.Buffer
			goCmd.Stdout = &goOut
			goCmd.Stderr = &goErr
			if err := goCmd.Run(); err != nil {
				t.Fatalf("go run failed: %v\nstderr:\n%s\nsource:\n%s", err, goErr.String(), goSrc)
			}

			// Compare output against gcc if available
			if hasGCC == nil {
				bin := filepath.Join(tmpDir, strings.TrimSuffix(name, ".c")+"_c")
				cc := exec.Command("gcc", ex, "-lm", "-o", bin)
				if out, err := cc.CombinedOutput(); err != nil {
					t.Fatalf("gcc failed: %v\n%s", err, out)
				}
				cOut, err := exec.Command(bin).Output()
				if err != nil {
					t.Fatalf("running C binary failed: %v", err)
				}
				if goOut.String() != string(cOut) {
					t.Errorf("output mismatch for %s:\n--- C (gcc) ---\n%q\n--- Go (transpiled) ---\n%q\n--- Go source ---\n%s",
						name, string(cOut), goOut.String(), goSrc)
				}
			}
		})
	}
}
