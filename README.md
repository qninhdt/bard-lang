# Bard Lang

An interpreted programming language with Bard-themed syntax written in Go.

## Features

- Lexer, parser, and tree-walking evaluator
- Interactive REPL with command history (up/down arrows)
- Unique keywords inspired by theatrical terminology
- Expression and statement evaluation
- Environment and variable binding

## Keywords

| Standard | Bard Lang | Meaning |
|----------|-----------|---------|
| `let`/`var` | `meep` | Variable declaration - A quirky sound to introduce new characters (variables) |
| `function` | `tale` | Function definition - Every function tells a tale |
| `if` | `fated` | Conditional statement - Destiny determines which path to take |
| `else` | `twisted` | Alternative branch - A twist in the plot |
| `return` | `portal` | Return statement - A portal that transports values back |
| `string` | `verse` | String type - Text as poetic verses |
| `array` | `chimes` | Array type - A harmony of elements ringing together |
| `null` | `nil` | Nil value - The absence of value |
| `print` | `sing` | Output function - Sing your output to the world |
| `input` | `listen` | Input function - Listen to the user's voice |
| `for-each` | `journey` | For-each loop - A journey through each element |
| `while` | `chant` | While loop - Chant until the condition fades |
| `break` | `vanish` | Break statement - Vanish from the loop |
| `continue` | `flash` | Continue statement - Flash forward to the next iteration |
| `in` | `in` | Membership operator / iterator keyword |
| `&&` | `and` | Logical AND operator |
| `\|\|` | `or` | Logical OR operator |
| `!` | `not` | Logical NOT operator |

## Syntax

### Comments

Use `~~` for single-line comments:

```bard
~~ This is a comment
meep x = 5;  ~~ This is also a comment

~~ Comments are ignored by the interpreter
sing("Hello!");  ~~ Output text
```

## Installation

```bash
go get github.com/qninhdt/bard-lang
```

## Usage

### Interactive REPL

Run the REPL (Read-Eval-Print Loop) for interactive programming:

```bash
go run main.go
```

Or build and run:

```bash
go build
./bard-lang
```

### Running Bard Files

Execute a `.bard` file directly:

```bash
go run main.go examples/hello_world.bard
```

Or with the compiled binary:

```bash
./bard-lang examples/fibonacci.bard
```

### Examples

See the `examples/` directory for sample programs:

| Example | Description |
|---------|-------------|
| `hello_world.bard` | Basic output |
| `factorial.bard` | Recursive factorial |
| `fibonacci.bard` | Fibonacci sequence |
| `arrays.bard` | Chimes (arrays) operations |
| `hash_maps.bard` | Atlas (hash maps) |
| `closures.bard` | Closures and state |
| `higher_order.bard` | Higher-order functions |
| `calculator.bard` | Calculator with functions |
| `recursive_algorithms.bard` | Recursive algorithms |
| `string_operations.bard` | Verse (string) operations |
| `type_conversion.bard` | Type conversion builtins |
| `loops.bard` | Loops, break, continue |
| `floats.bard` | Float type and arithmetic |
| `operators.bard` | Modulo, logical, bitwise, compound assignment |
| `in_operator.bard` | `in` membership operator |
| `parse_json.bard` | JSON parsing with `parse()` |

## Variables

### Declaration

Use `meep` to declare new variables:

```
>> meep x = 5;
>> meep name = "Bard";
>> meep isActive = true;
>> meep pi = 3.14;
```

**Note:** You cannot declare a variable with the same name twice in the same scope:

```
>> meep x = 5;
>> meep x = 10;  // Error: identifier 'x' already declared
```

### Reassignment

After declaring a variable, you can reassign it without using `meep`:

```
>> meep counter = 0;
>> counter = counter + 1;
>> counter
1

>> meep x = 5;
>> x = x * 2;
>> x = x + 3;
>> x
13
```

You can also change the type of a variable:

```
>> meep x = 5;
>> x = "now a verse";
>> x = true;
```

**Note:** You can only reassign variables that have been declared:

```
>> y = 10;  // Error: identifier not found: y
```

### Scoping

Variables can be reassigned from within nested scopes (like functions):

```
>> meep count = 0;
>> meep increment = tale() { count = count + 1; };
>> increment();
>> increment();
>> count
2
```

You can declare a new variable with the same name in a nested scope (shadowing):

```
>> meep x = 5;
>> meep f = tale() { meep x = 10; sing(x); };
>> f()
10
>> x
5
```

## Built-in Functions

Bard Lang provides several built-in functions for common operations:

### I/O Functions

#### `sing(args...)`
Outputs values to stdout, each on a new line.
- **Parameters**: Any number of arguments of any type
- **Returns**: `nil`
- **Example**:
  ```
  >> sing("Hello", "World", 123)
  "Hello"
  "World"
  123
  ```

#### `listen()`
Reads a line of input from stdin and returns it as a verse (string).
- **Parameters**: None
- **Returns**: Verse (string) containing the user input
- **Example**:
  ```
  >> meep name = listen();
  >> sing("Hello,", name)
  ```

### Type Conversion Functions

#### `int(value)`
Converts a value to an integer.
- **Parameters**: A value of type Integer, Float, Boolean, or Verse
- **Returns**: Integer or `nil` if conversion fails
- **Conversions**:
  - Integer → returns as-is
  - Float → truncates to integer (e.g., 3.7 → 3)
  - Boolean → `true` = 1, `false` = 0
  - Verse → parses string to integer (e.g., "42" → 42)
  - Other types → `nil`
- **Example**:
  ```
  >> int("42")
  42
  >> int(3.7)
  3
  >> int(true)
  1
  >> int("abc")
  nil
  ```

#### `float(value)`
Converts a value to a float (decimal number).
- **Parameters**: A value of type Integer, Float, Boolean, or Verse
- **Returns**: Float or `nil` if conversion fails
- **Conversions**:
  - Float → returns as-is
  - Integer → converts to float (e.g., 42 → 42.0)
  - Boolean → `true` = 1.0, `false` = 0.0
  - Verse → parses string to float (e.g., "3.14" → 3.14)
  - Other types → `nil`
- **Example**:
  ```
  >> float(42)
  42
  >> float("3.14")
  3.14
  >> float(true)
  1
  ```

#### `verse(value)`
Converts a value to a verse (string).
- **Parameters**: A value of type Verse, Integer, Float, or Boolean
- **Returns**: Verse or `nil` for unsupported types
- **Conversions**:
  - Verse → returns as-is
  - Integer → string representation (e.g., 123 → "123")
  - Float → string representation (e.g., 3.14 → "3.14")
  - Boolean → "true" or "false"
  - Other types → `nil`
- **Example**:
  ```
  >> verse(123)
  "123"
  >> verse(3.14)
  "3.14"
  >> verse(true)
  "true"
  ```

#### `bool(value)`
Converts a value to a boolean.
- **Parameters**: A value of type Boolean, Integer, Float, or Verse
- **Returns**: Boolean or `nil` for unsupported types
- **Conversions**:
  - Boolean → returns as-is
  - Integer → 0 = `false`, non-zero = `true`
  - Float → 0.0 = `false`, non-zero = `true`
  - Verse → empty string = `false`, non-empty = `true`
  - Other types → `nil`
- **Example**:
  ```
  >> bool(0)
  false
  >> bool(3.14)
  true
  >> bool("hello")
  true
  >> bool("")
  false
  ```

### Collection Functions

#### `len(collection)`
Returns the length of a verse (string) or chimes (array).
- **Parameters**: A Verse or Chimes
- **Returns**: Integer representing the length
- **Example**:
  ```
  >> len("hello")
  5
  >> len([1, 2, 3])
  3
  ```

#### `collect(chimes, elements...)`
Appends elements to a chimes and returns a new chimes.
- **Parameters**: A Chimes followed by one or more elements
- **Returns**: New Chimes with appended elements
- **Note**: Does not modify the original chimes
- **Example**:
  ```
  >> meep arr = [1, 2];
  >> collect(arr, 3, 4)
  [1, 2, 3, 4]
  >> arr
  [1, 2]
  ```

#### `throw(chimes)`
Removes and returns the last element from a chimes.
- **Parameters**: A Chimes
- **Returns**: New Chimes without the last element
- **Error**: Returns error if chimes is empty
- **Example**:
  ```
  >> throw([1, 2, 3])
  [1, 2]
  >> throw([])
  ERROR: cannot throw from empty Chimes
  ```

#### `path(end)` / `path(start, end)`
Generates a chimes of integers for use with `journey`.
- **Parameters**: 1 arg → `[0, end)`, 2 args → `[start, end)`
- **Returns**: Chimes of integers
- **Example**:
  ```
  >> path(5)
  [0, 1, 2, 3, 4]
  >> path(2, 5)
  [2, 3, 4]
  ```

### JSON Parsing

#### `parse(jsonString)`
Parses a JSON string into Bard Lang objects.
- **Parameters**: A Verse containing valid JSON
- **Returns**: Corresponding Bard Lang object (Integer, Verse, Boolean, nil, Chimes, or Atlas)
- **Example**:
  ```
  >> parse("[1, 2, 3]")
  [1, 2, 3]
  >> parse("{\"name\": \"Alice\", \"age\": 30}")
  {"name": "Alice", "age": 30}
  >> parse("42")
  42
  >> parse("true")
  true
  ```

### Type Introspection

#### `type(value)`
Returns the type name of a value as a verse (string).
- **Parameters**: Any value
- **Returns**: Verse with the type name
- **Type names**: `"int"`, `"float"`, `"bool"`, `"verse"`, `"chimes"`, `"atlas"`, `"tale"`, `"nil"`
- **Example**:
  ```
  >> type(42)
  "int"
  >> type(3.14)
  "float"
  >> type("hello")
  "verse"
  >> type(true)
  "bool"
  >> type([1, 2])
  "chimes"
  >> type(nil)
  "nil"
  ```

## Loops

### Journey (for-each)

Iterate over elements of a chimes:

```bard
journey (fruit in ["apple", "banana", "cherry"]) {
  sing(fruit);
}

~~ With path() for numeric ranges
journey (i in path(5)) {
  sing(i);  ~~ 0, 1, 2, 3, 4
}

journey (i in path(3, 7)) {
  sing(i);  ~~ 3, 4, 5, 6
}
```

### Chant (while)

Repeat while a condition is true:

```bard
meep count = 5;
chant (count > 0) {
  sing(count);
  count = count - 1;
}
```

### Vanish (break) & Flash (continue)

Control loop flow:

```bard
~~ Vanish: exit the loop early
journey (i in path(10)) {
  fated (i == 3) { vanish; }
  sing(i);  ~~ 0, 1, 2
}

~~ Flash: skip to next iteration
journey (i in path(8)) {
  fated (i % 2 == 0) { flash; }
  sing(i);  ~~ 1, 3, 5, 7
}
```

## The `in` Operator

The `in` keyword works as a membership/containment operator:

### Substring in Verse
```bard
>> "foo" in "foobar"
true
>> "xyz" in "hello"
false
```

### Item in Chimes
```bard
>> 3 in [1, 2, 3, 4, 5]
true
>> "hello" in ["hello", "world"]
true
>> 99 in [1, 2, 3]
false
```

### Key in Atlas
```bard
>> "name" in {"name": "Alice", "age": 30}
true
>> "email" in {"name": "Alice"}
false
```

## Data Types

Bard Lang supports the following data types:

| Type | Bard Name | Examples |
|------|-----------|----------|
| Integer | Integer | `42`, `-7`, `0` |
| Float | Float | `3.14`, `-0.5`, `1.0` |
| String | Verse | `"hello"`, `"Bard Lang"` |
| Boolean | Boolean | `true`, `false` |
| Array | Chimes | `[1, 2, 3]`, `["a", "b"]` |
| Hash Map | Atlas | `{"key": "value"}` |
| Null | nil | `nil` |
| Function | Tale | `tale(x) { x + 1 }` |

### Float (Decimal Numbers)

Floats are written with a decimal point:

```bard
meep pi = 3.14159;
meep temp = -0.5;
meep half = 1 / 2.0;  ~~ Int/Float mixed → Float result
```

When mixing integers and floats in arithmetic, the integer is automatically promoted to float:

```
>> 1 + 2.5
3.5
>> 10 / 3.0
3.3333333333333335
```

## Operators

### Arithmetic

| Operator | Description | Example |
|----------|-------------|---------|
| `+` | Addition / String concat / Array concat | `3 + 4` → `7` |
| `-` | Subtraction | `10 - 3` → `7` |
| `*` | Multiplication | `5 * 6` → `30` |
| `/` | Division | `10 / 3` → `3` |
| `%` | Modulo | `10 % 3` → `1` |

### Comparison

| Operator | Description | Example |
|----------|-------------|---------|
| `==` | Equal | `5 == 5` → `true` |
| `!=` | Not equal | `5 != 3` → `true` |
| `<` | Less than | `3 < 5` → `true` |
| `>` | Greater than | `5 > 3` → `true` |
| `<=` | Less or equal | `5 <= 5` → `true` |
| `>=` | Greater or equal | `5 >= 3` → `true` |

### Logical

| Operator | Description | Example |
|----------|-------------|---------|
| `and` | Logical AND | `true and false` → `false` |
| `or` | Logical OR | `true or false` → `true` |
| `not` | Logical NOT | `not true` → `false` |

Logical operators use truthiness — any non-nil, non-false value is truthy:

```bard
fated (x > 0 and x < 10) {
    sing("x is between 0 and 10");
};
```

### Bitwise

| Operator | Description | Example |
|----------|-------------|---------|
| `&` | Bitwise AND | `5 & 3` → `1` |
| `\|` | Bitwise OR | `5 \| 3` → `7` |
| `^` | Bitwise XOR | `5 ^ 3` → `6` || `~` | Bitwise NOT | `~0` → `-1` || `<<` | Left shift | `1 << 3` → `8` |
| `>>` | Right shift | `16 >> 2` → `4` |

### Compound Assignment

| Operator | Description | Example |
|----------|-------------|---------|
| `+=` | Add and assign | `x += 5` |
| `-=` | Subtract and assign | `x -= 3` |

Works with integers, floats, strings (concatenation), and arrays (concatenation):

```bard
meep score = 100;
score += 50;     ~~ 150
score -= 30;     ~~ 120

meep name = "Hello";
name += " World";  ~~ "Hello World"

meep items = [1, 2];
items += [3, 4];    ~~ [1, 2, 3, 4]
```

### Array Concatenation

Use `+` to combine two chimes into a new one:

```bard
meep a = [1, 2, 3];
meep b = [4, 5, 6];
meep c = a + b;  ~~ [1, 2, 3, 4, 5, 6]
```

### Membership (`in`)

Check if an item exists in a collection:

```bard
"foo" in "foobar"           ~~ true (substring)
3 in [1, 2, 3]              ~~ true (item in array)
"name" in {"name": "Alice"} ~~ true (key in atlas)
```

## Error Messages

Bard Lang provides helpful error messages with line numbers to help you debug:

```
line 1: identifier not found: x
line 3: type mismatch: INTEGER + BOOLEAN
line 5: unknown operator: BOOLEAN + BOOLEAN
line 2, column 10: expected next token to be ;, got = instead
```


## Example

```
>> meep x = 5;
>> meep y = 10;
>> x + y
15

>> meep add = tale(a, b) { a + b; };
>> add(3, 7)
10

>> meep factorial = tale(n) {
     fated (n < 2) {
       portal 1;
     } twisted {
       portal n * factorial(n - 1);
     }
   };
>> factorial(5)
120

>> meep isEven = tale(n) { fated (n == 0) { true } twisted { not isEven(n - 1) } };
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
