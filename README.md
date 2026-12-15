# c2go

zero dependency C to Go transpiler written in pure Go... converts C source files into clean `gofmt` formatted Go code.

## stuff it does

- builds in milliseconds into a single static binary.
- `#define` (object- and function like macros), `#undef`, `#ifdef`/`#ifndef`/`#if`/`#elif`/`#else`/`#endif`, `#pragma once`, local `#include "..."` expansion, and backslash line continuations.
- recursive descent + precedence climbing parser supporting structs, unions, enums, typedefs, pointers, arrays, function pointers, designated initializers, casts, ternary expressions, sizeof, compound literals, and all standard control flow (`if`/`else`, `for`, `while`, `do-while`, `switch` with C fallthrough semantics, `goto`/labels).
- Go codegen —
  - maps C primitive and `<stdint.h>` types (`int32_t`, `uint64_t`, `size_t`, `char*`, `void*`, etc.) to Go types.
  - translates common C standard library calls (`printf`, `fprintf`, `sprintf`, `puts`, `strlen`, `strcmp`, `strcpy`, `strcat`, `memcpy`, `memset`, `atoi`, `atof`, `exit`, `math.h` functions, `ctype.h` functions) to Go stdlib calls.
  - automatically injects only the Go imports actually used.
  - escapes identifiers that collide with Go keywords (`type`, `range`, `map`, `func`, etc.).
  - formats output with `go/format` (`gofmt`).
- transpile single files, entire directories, or read directly from `stdin`.

## installation

```bash
go build -o c2go ./cmd/c2go
```

Or using `make`:

```bash
make build
```

## usage

```bash
# transpile a single file to stdout
./c2go examples/hello.c

# transpile to a specific output file
./c2go -o hello.go examples/hello.c

# specify a custom Go package name
./c2go -p mypkg -o mypkg.go input.c

# define preprocessor macros and include paths
./c2go -DDEBUG=1 -I./include -o out.go main.c

# batch transpile a directory of .c files
./c2go -o ./go_out ./c_src

# read from stdin
cat examples/fibonacci.c | ./c2go -
```

### flags

| flag | default | description |
| --- | --- | --- |
| `-o` | stdout | output file or directory |
| `-p` | `main` | target Go package name |
| `-D` | — | define preprocessor macro `NAME` or `NAME=VALUE` (repeatable) |
| `-I` | — | add include search directory (repeatable) |
| `-no-fmt` | `false` | skip `gofmt` formatting |
| `-version` | `false` | print version and exit |

## :/

```text
C Source ─► Preprocessor ─► Lexer ─► Parser (AST) ─► Go Codegen ─► go/format ─► Go Source
```

## example

Input (`examples/fibonacci.c`):

```c
#include <stdio.h>

int fib(int n) {
    if (n <= 1) {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}

int main(void) {
    for (int i = 0; i < 10; i++) {
        printf("fib(%d) = %d\n", i, fib(i));
    }
    return 0;
}
```

Output:

```go
package main

import "fmt"

func fib(n int) int {
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func main() {
	for i := 0; i < 10; i++ {
		fmt.Printf("fib(%d) = %d\n", i, fib(i))
	}
	return
}
```

## testing

```bash
go test -v ./...
```

the test suite runs unit tests for the preprocessor, lexer, parser, and codegen, plus end to end tests that compile and execute the transpiled Go code for all example programs (and compares output directly against `gcc` when available).

## notes

rn it targets clean, portable C99/C11 subsets and prioritizes readable Go output:
- pointer arithmetic and C `union` memory aliasing are not emulated with `unsafe`.
- complex macro tricks not yet expanded.
- multi file link time symbol resolution and full system header parsing are out of scope.

## License

MIT License — see [LICENSE](LICENSE).
