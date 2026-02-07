# Bard Lang

An interpreted programming language with Bard-themed syntax written in Go.

## Features

- Lexer, parser, and tree-walking evaluator
- Interactive REPL with command history (up/down arrows)
- Unique keywords inspired by theatrical terminology
- Expression and statement evaluation
- Environment and variable binding

## Installation

```bash
go get github.com/qninhdt/bard-lang
```

## Usage

Run the REPL:

```bash
go run main.go
```

## Example

```
>> motif x = 5;
>> motif y = 10;
>> x + y
15

>> motif add = tale(a, b) { a + b; };
>> add(3, 7)
10

>> motif factorial = tale(n) {
     if (n < 2) {
       return 1;
     } else {
       return n * factorial(n - 1);
     }
   };
>> factorial(5)
120

>> motif isEven = tale(n) { if (n == 0) { true } else { !isEven(n - 1) } };
>> isEven(4)
true
```

## Building

```bash
go build
```

## Testing

```bash
go test ./...
```

## Project Structure

- `lexer/` - Tokenization
- `parser/` - Syntax analysis and AST construction
- `ast/` - Abstract syntax tree definitions
- `evaluator/` - Expression and statement evaluation
- `object/` - Runtime object system and environment
- `repl/` - Read-eval-print loop
- `token/` - Token types and definitions

## License

MIT
