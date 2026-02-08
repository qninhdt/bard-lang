package evaluator

import (
	"testing"

	"github.com/qninhdt/bard-lang/lexer"
	"github.com/qninhdt/bard-lang/object"
	"github.com/qninhdt/bard-lang/parser"
)

func TestEvalIntegerExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"5", 5},
		{"10", 10},
		{"-5", -5},
		{"-10", -10},
		{"5 + 5 + 5 + 5 - 10", 10},
		{"2 * 2 * 2 * 2 * 2", 32},
		{"-50 + 100 + -50", 0},
		{"5 * 2 + 10", 20},
		{"5 + 2 * 10", 25},
		{"20 + 2 * -10", 0},
		{"50 / 2 * 2 + 10", 60},
		{"2 * (5 + 10)", 30},
		{"3 * 3 * 3 + 10", 37},
		{"3 * (3 * 3) + 10", 37},
		{"(5 + 10 * 2 + 15 / 3) * 2 + -10", 50},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func testEval(input string) object.Object {
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	env := object.NewEnvironment()
	return Eval(program, env)
}

func testIntegerObject(t *testing.T, obj object.Object, expected int64) bool {
	result, ok := obj.(*object.Integer)
	if !ok {
		t.Errorf("object is not Integer. got=%T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. got=%d, want=%d",
			result.Value, expected)
		return false
	}
	return true
}

func TestEvalBooleanExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"true", true},
		{"false", false},
		{"true == true", true},
		{"false == false", true},
		{"true == false", false},
		{"true != false", true},
		{"false != true", true},
		{"(1 < 2) == true", true},
		{"(1 < 2) == false", false},
		{"(1 > 2) == true", false},
		{"(1 > 2) == false", true},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestNilExpression(t *testing.T) {
	input := "nil"
	evaluated := testEval(input)
	if evaluated != NIL {
		t.Errorf("object is not NIL. got=%T (%+v)", evaluated, evaluated)
	}
}

func testBooleanObject(t *testing.T, obj object.Object, expected bool) bool {
	result, ok := obj.(*object.Boolean)
	if !ok {
		t.Errorf("object is not Boolean. got=%T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. got=%t, want=%t",
			result.Value, expected)
		return false
	}
	return true
}

func TestBangOperator(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"not true", false},
		{"not false", true},
		{"not 5", false},
		{"not not true", true},
		{"not not false", false},
		{"not not 5", true},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestIfElseExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{"fated (true) { 10 }", 10},
		{"fated (false) { 10 }", nil},
		{"fated (1) { 10 }", 10},
		{"fated (1 < 2) { 10 }", 10},
		{"fated (1 > 2) { 10 }", nil},
		{"fated (1 > 2) { 10 } twisted { 20 }", 20},
		{"fated (1 < 2) { 10 } twisted { 20 }", 10},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		integer, ok := tt.expected.(int)
		if ok {
			testIntegerObject(t, evaluated, int64(integer))
		} else {
			testNullObject(t, evaluated)
		}
	}
}
func testNullObject(t *testing.T, obj object.Object) bool {
	if obj != NIL {
		t.Errorf("object is not NIL. got=%T (%+v)", obj, obj)
		return false
	}
	return true
}

func TestPortalStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"portal 10;", 10},
		{"portal 10; 9;", 10},
		{"portal 2 * 5; 9;", 10},
		{"9; portal 2 * 5; 9;", 10},
		{
			`
fated (10 > 1) {
	fated (10 > 1) {
	portal 10;
	}
	portal 1;
}
`,
			10,
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestErrorHandling(t *testing.T) {
	tests := []struct {
		input           string
		expectedMessage string
	}{
		{
			"5 + true;",
			"line 1: type mismatch: INTEGER + BOOLEAN",
		},
		{
			"5 + true; 5;",
			"line 1: type mismatch: INTEGER + BOOLEAN",
		},
		{
			"-true",
			"line 1: unknown operator: -BOOLEAN",
		},
		{
			"true + false;",
			"line 1: unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"5; true + false; 5",
			"line 1: unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"fated (10 > 1) { true + false; }",
			"line 1: unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			`
fated (10 > 1) {
fated (10 > 1) {
portal true + false;
}
portal 1;
}
`,
			"line 5: unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"foobar",
			"line 1: identifier not found: foobar",
		},
		{
			`"Hello" - "World"`,
			"line 1: unknown operator: VERSE - VERSE",
		},
		{
			`{"name": "Monkey"}[tale(x) { x }];`,
			"line 1: unusable as hash key: TALE",
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		errObj, ok := evaluated.(*object.Error)
		if !ok {
			t.Errorf("no error object returned. got=%T(%+v)",
				evaluated, evaluated)
			continue
		}
		if errObj.Message != tt.expectedMessage {
			t.Errorf("wrong error message. expected=%q, got=%q",
				tt.expectedMessage, errObj.Message)
		}
	}
}

func TestLetStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"meep a = 5; a;", 5},
		{"meep a = 5 * 5; a;", 25},
		{"meep a = 5; meep b = a; b;", 5},
		{"meep a = 5; meep b = a; meep c = a + b + 5; c;", 15},
	}
	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

func TestReassignment(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"meep x = 5; x = 10; x;", 10},
		{"meep x = 5; x = x + 1; x;", 6},
		{"meep x = 5; meep y = 10; x = y; x;", 10},
		{"meep x = 5; x = x * 2; x = x + 3; x;", 13},
		{"meep a = 1; meep b = 2; a = b; b = 3; a;", 2},
		{"meep counter = 0; counter = counter + 1; counter = counter + 1; counter;", 2},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestReassignmentWithDifferentTypes(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{"meep x = 5; x = true; x;", true},
		{"meep x = 5; x = \"hello\"; x;", "hello"},
		{"meep x = true; x = 42; x;", int64(42)},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		switch expected := tt.expected.(type) {
		case int64:
			testIntegerObject(t, evaluated, expected)
		case bool:
			testBooleanObject(t, evaluated, expected)
		case string:
			str, ok := evaluated.(*object.Verse)
			if !ok {
				t.Errorf("object is not Verse. got=%T (%+v)", evaluated, evaluated)
				continue
			}
			if str.Value != expected {
				t.Errorf("Verse has wrong value. got=%q, want=%q", str.Value, expected)
			}
		}
	}
}

func TestReassignmentErrors(t *testing.T) {
	tests := []struct {
		input           string
		expectedMessage string
	}{
		{
			"x = 5;",
			"line 1: identifier not found: x",
		},
		{
			"y = 10; meep y = 5;",
			"line 1: identifier not found: y",
		},
		{
			"meep a = 1; b = a + 1;",
			"line 1: identifier not found: b",
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		errObj, ok := evaluated.(*object.Error)
		if !ok {
			t.Errorf("no error object returned. got=%T(%+v)",
				evaluated, evaluated)
			continue
		}
		if errObj.Message != tt.expectedMessage {
			t.Errorf("wrong error message. expected=%q, got=%q",
				tt.expectedMessage, errObj.Message)
		}
	}
}

func TestDuplicateDeclaration(t *testing.T) {
	tests := []struct {
		input           string
		expectedMessage string
	}{
		{
			"meep x = 5; meep x = 10;",
			"line 1: identifier 'x' already declared",
		},
		{
			"meep a = 1; meep b = 2; meep a = 3;",
			"line 1: identifier 'a' already declared",
		},
		{
			"meep variable = true; meep variable = false;",
			"line 1: identifier 'variable' already declared",
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		errObj, ok := evaluated.(*object.Error)
		if !ok {
			t.Errorf("no error object returned. got=%T(%+v)",
				evaluated, evaluated)
			continue
		}
		if errObj.Message != tt.expectedMessage {
			t.Errorf("wrong error message. expected=%q, got=%q",
				tt.expectedMessage, errObj.Message)
		}
	}
}

func TestReassignmentInNestedScopes(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{
			`meep x = 5;
			 meep f = tale() { x = 10; };
			 f();
			 x;`,
			10,
		},
		{
			`meep x = 1;
			 meep f = tale() { 
			   meep x = 2;
			   x = 3;
			   x;
			 };
			 f();`,
			3,
		},
		{
			`meep outer = 5;
			 meep f = tale() {
			   outer = outer + 1;
			 };
			 f();
			 f();
			 outer;`,
			7,
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestDeclarationInNestedScopes(t *testing.T) {
	// Test that we can declare same variable name in nested scope
	input := `
		meep x = 5;
		meep f = tale() {
			meep x = 10;
			x;
		};
		f();
	`
	evaluated := testEval(input)
	testIntegerObject(t, evaluated, 10)

	// Outer x should remain unchanged
	input2 := `
		meep x = 5;
		meep f = tale() {
			meep x = 10;
		};
		f();
		x;
	`
	evaluated2 := testEval(input2)
	testIntegerObject(t, evaluated2, 5)
}

func TestTaleObject(t *testing.T) {
	input := "tale(x) { x + 2; };"
	evaluated := testEval(input)
	tale, ok := evaluated.(*object.Tale)
	if !ok {
		t.Fatalf("object is not Tale. got=%T (%+v)", evaluated, evaluated)
	}
	if len(tale.Parameters) != 1 {
		t.Fatalf("tale has wrong parameters. Parameters=%+v",
			tale.Parameters)
	}
	if tale.Parameters[0].String() != "x" {
		t.Fatalf("parameter is not 'x'. got=%q", tale.Parameters[0])
	}
	expectedBody := "(x + 2)"
	if tale.Body.String() != expectedBody {
		t.Fatalf("body is not %q. got=%q", expectedBody, tale.Body.String())
	}
}

func TestFunctionApplication(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"meep identity = tale(x) { x; }; identity(5);", 5},
		{"meep identity = tale(x) { portal x; }; identity(5);", 5},
		{"meep double = tale(x) { x * 2; }; double(5);", 10},
		{"meep add = tale(x, y) { x + y; }; add(5, 5);", 10},
		{"meep add = tale(x, y) { x + y; }; add(5 + 5, add(5, 5));", 20},
		{"tale(x) { x; }(5)", 5},
	}
	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

func TestVerseLiteral(t *testing.T) {
	input := `"Hello World!"`
	evaluated := testEval(input)
	str, ok := evaluated.(*object.Verse)
	if !ok {
		t.Fatalf("object is not String. got=%T (%+v)", evaluated, evaluated)
	}
	if str.Value != "Hello World!" {
		t.Errorf("String has wrong value. got=%q", str.Value)
	}
}

func TestVerseConcatenation(t *testing.T) {
	input := `"Hello" + " " + "World!"`
	evaluated := testEval(input)
	str, ok := evaluated.(*object.Verse)
	if !ok {
		t.Fatalf("object is not String. got=%T (%+v)", evaluated, evaluated)
	}
	if str.Value != "Hello World!" {
		t.Errorf("String has wrong value. got=%q", str.Value)
	}
}

func TestBuiltinFunctions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{`len("")`, 0},
		{`len("four")`, 4},
		{`len("hello world")`, 11},
		{`len(1)`, "argument to `len` not supported, got INTEGER"},
		{`len("one", "two")`, "wrong number of arguments. got=2, want=1"},
		{`len([1, 2, 3])`, 3},
		{`len([])`, 0},
		{`collect([1, 2], 3, 4)`, []int{1, 2, 3, 4}},
		{`collect([])`, "wrong number of arguments. got=0, want>1"},
		{`collect(1, 2)`, "first argument to `collect` must be Chimes, got INTEGER"},
		{`throw([1, 2, 3])`, []int{1, 2}},
		{`throw([1])`, []int{}},
		{`throw([])`, "cannot throw from empty Chimes"},
		{`throw(1)`, "argument to `throw` must be Chimes, got INTEGER"},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		case string:
			errObj, ok := evaluated.(*object.Error)
			if !ok {
				println(tt.input)
				t.Errorf("object is not Error. got=%T (%+v)",
					evaluated, evaluated)
				continue
			}
			if errObj.Message != expected {
				t.Errorf("wrong error message. expected=%q, got=%q",
					expected, errObj.Message)
			}
		case []int:
			chimes, ok := evaluated.(*object.Chimes)
			if !ok {
				t.Errorf("object is not Chimes. got=%T (%+v)",
					evaluated, evaluated)
				continue
			}
			if len(chimes.Elements) != len(expected) {
				t.Errorf("wrong number of elements. expected=%d, got=%d",
					len(expected), len(chimes.Elements))
				continue
			}
			for i, v := range expected {
				testIntegerObject(t, chimes.Elements[i], int64(v))
			}
		}
	}
}

func TestChimesLiterals(t *testing.T) {
	input := "[1, 2 * 2, 3 + 3]"
	evaluated := testEval(input)
	result, ok := evaluated.(*object.Chimes)
	if !ok {
		t.Fatalf("object is not Chimes. got=%T (%+v)", evaluated, evaluated)
	}
	if len(result.Elements) != 3 {
		t.Fatalf("chimes has wrong num of elements. got=%d",
			len(result.Elements))
	}
	testIntegerObject(t, result.Elements[0], 1)
	testIntegerObject(t, result.Elements[1], 4)
	testIntegerObject(t, result.Elements[2], 6)
}

func TestIndexExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{
			"[1, 2, 3][0]",
			1,
		},
		{
			"[1, 2, 3][1]",
			2,
		},
		{
			"[1, 2, 3][2]",
			3,
		},
		{
			"meep i = 0; [1][i];",
			1,
		},
		{
			"[1, 2, 3][1 + 1];",
			3,
		},
		{
			"meep myChimes = [1, 2, 3]; myChimes[2];",
			3,
		},
		{
			"meep myChimes = [1, 2, 3]; myChimes[0] + myChimes[1] + myChimes[2];",
			6,
		},
		{
			"meep myChimes = [1, 2, 3]; meep i = myChimes[0]; myChimes[i]",
			2,
		},
		{
			"[1, 2, 3][3]",
			nil,
		},
		{
			"[1, 2, 3][-1]",
			nil,
		},
		{
			`"hello"[0]`,
			`"h"`,
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		case nil:
			testNullObject(t, evaluated)
		case string:
			strObj, ok := evaluated.(*object.Verse)
			if !ok {
				t.Errorf("object is not String. got=%T (%+v)",
					evaluated, evaluated)
				continue
			}
			if strObj.Inspect() != expected {
				t.Errorf("string has wrong value. got=%q, want=%q",
					strObj.Inspect(), expected)
			}
		}
	}
}

func TestHashLiterals(t *testing.T) {
	input := `meep two = "two";
{
"one": 10 - 9,
two: 1 + 1,
"thr" + "ee": 6 / 2,
4: 4,
true: 5,
false: 6
}`
	evaluated := testEval(input)
	result, ok := evaluated.(*object.Atlas)
	if !ok {
		t.Fatalf("Eval didn't return atlas. got=%T (%+v)", evaluated, evaluated)
	}
	expected := map[object.HashKey]int64{
		(&object.Verse{Value: "one"}).HashKey():   1,
		(&object.Verse{Value: "two"}).HashKey():   2,
		(&object.Verse{Value: "three"}).HashKey(): 3,
		(&object.Integer{Value: 4}).HashKey():     4,
		TRUE.HashKey():                            5,
		FALSE.HashKey():                           6,
	}
	if len(result.Pairs) != len(expected) {
		t.Fatalf("Hash has wrong num of pairs. got=%d", len(result.Pairs))
	}
	for expectedKey, expectedValue := range expected {
		pair, ok := result.Pairs[expectedKey]
		if !ok {
			t.Errorf("no pair for given key in Pairs")
		}
		testIntegerObject(t, pair.Value, expectedValue)
	}
}

func TestHashIndexExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{
			`{"foo": 5}["foo"]`,
			5,
		},
		{
			`{"foo": 5}["bar"]`,
			nil,
		},
		{
			`meep key = "foo"; {"foo": 5}[key]`,
			5,
		},
		{
			`{}["foo"]`,
			nil,
		},
		{
			`{5: 5}[5]`,
			5,
		},
		{
			`{true: 5}[true]`,
			5,
		},
		{
			`{false: 5}[false]`,
			5,
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		integer, ok := tt.expected.(int)
		if ok {
			testIntegerObject(t, evaluated, int64(integer))
		} else {
			testNullObject(t, evaluated)
		}
	}
}

func TestJourneyExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		// Sum elements of an array
		{
			`meep sum = 0;
			meep arr = [1, 2, 3, 4, 5];
			journey (x in arr) { sum = sum + x; };
			sum;`,
			15,
		},
		// Journey with path(end)
		{
			`meep sum = 0;
			journey (i in path(5)) { sum = sum + i; };
			sum;`,
			10,
		},
		// Journey with path(start, end)
		{
			`meep sum = 0;
			journey (i in path(3, 6)) { sum = sum + i; };
			sum;`,
			12,
		},
		// Vanish (break)
		{
			`meep sum = 0;
			journey (i in path(10)) {
				fated (i == 3) { vanish; };
				sum = sum + i;
			};
			sum;`,
			3,
		},
		// Flash (continue)
		{
			`meep sum = 0;
			journey (i in path(5)) {
				fated (i == 2) { flash; };
				sum = sum + i;
			};
			sum;`,
			8,
		},
		// Portal inside journey
		{
			`meep f = tale() {
				journey (i in path(1, 100)) {
					fated (i == 5) { portal i; };
				};
				portal 0;
			};
			f();`,
			5,
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, int64(tt.expected))
	}
}

func TestChantExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		// Basic while loop
		{
			`meep i = 0;
			chant (i < 5) { i = i + 1; };
			i;`,
			5,
		},
		// Vanish in chant
		{
			`meep i = 0;
			chant (true) {
				fated (i == 3) { vanish; };
				i = i + 1;
			};
			i;`,
			3,
		},
		// Flash in chant
		{
			`meep sum = 0;
			meep i = 0;
			chant (i < 10) {
				i = i + 1;
				fated (i == 5) { flash; };
				sum = sum + i;
			};
			sum;`,
			50,
		},
		// Portal inside chant
		{
			`meep f = tale() {
				meep i = 0;
				chant (true) {
					i = i + 1;
					fated (i == 7) { portal i; };
				};
			};
			f();`,
			7,
		},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestPathBuiltin(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`path(5)`, "[0, 1, 2, 3, 4]"},
		{`path(0)`, "[]"},
		{`path(1, 4)`, "[1, 2, 3]"},
		{`path(3, 3)`, "[]"},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		arr, ok := evaluated.(*object.Chimes)
		if !ok {
			t.Errorf("object is not Chimes. got=%T (%+v)", evaluated, evaluated)
			continue
		}
		if arr.Inspect() != tt.expected {
			t.Errorf("wrong result. got=%q, want=%q", arr.Inspect(), tt.expected)
		}
	}
}

func TestInOperator(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		// substring in verse
		{`"foo" in "foobar"`, true},
		{`"baz" in "foobar"`, false},
		{`"" in "hello"`, true},
		{`"hello" in "hello"`, true},

		// item in chimes
		{`1 in [1, 2, 3]`, true},
		{`4 in [1, 2, 3]`, false},
		{`"a" in ["a", "b", "c"]`, true},
		{`"d" in ["a", "b", "c"]`, false},
		{`true in [true, false]`, true},

		// key in atlas
		{`"name" in {"name": "Alice", "age": 30}`, true},
		{`"email" in {"name": "Alice", "age": 30}`, false},
		{`1 in {1: "one", 2: "two"}`, true},
		{`3 in {1: "one", 2: "two"}`, false},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestInOperatorErrors(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`1 in "hello"`, "line 1: right operand of 'in' is VERSE, but left operand is INTEGER (expected VERSE)"},
		{`1 in 2`, "line 1: unsupported right operand for 'in': INTEGER. Expected VERSE, CHIMES, or ATLAS"},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		errObj, ok := evaluated.(*object.Error)
		if !ok {
			t.Errorf("expected Error, got %T (%+v)", evaluated, evaluated)
			continue
		}
		if errObj.Message != tt.expected {
			t.Errorf("wrong error message.\nexpected=%q\ngot=%q", tt.expected, errObj.Message)
		}
	}
}

func TestParseBuiltin(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		// Parse JSON array
		{`parse("[1, 2, 3]")`, "[1, 2, 3]"},
		// Parse nested
		{`parse("[1, [2, 3]]")`, "[1, [2, 3]]"},
		// Parse simple values
		{`parse("42")`, "42"},
		{`parse("true")`, "true"},
		{`parse("false")`, "false"},
		{`parse("null")`, "nil"},
		{`parse("\"hello\"")`, `"hello"`},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		if evaluated == nil {
			t.Fatalf("input %q: got nil", tt.input)
		}
		if evaluated.Type() == object.ERROR_OBJ {
			t.Fatalf("input %q: got error: %s", tt.input, evaluated.Inspect())
		}
		if evaluated.Inspect() != tt.expected {
			t.Errorf("input %q: expected=%q, got=%q", tt.input, tt.expected, evaluated.Inspect())
		}
	}
}

func TestParseBuiltinAtlas(t *testing.T) {
	// Test parsed atlas by accessing keys (avoids map ordering issues)
	tests := []struct {
		input    string
		expected interface{}
	}{
		{`meep obj = parse("{\"name\": \"Alice\", \"age\": 30}"); obj["name"]`, "Alice"},
		{`meep obj = parse("{\"name\": \"Alice\", \"age\": 30}"); obj["age"]`, 30},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		switch expected := tt.expected.(type) {
		case string:
			verseObj, ok := evaluated.(*object.Verse)
			if !ok {
				t.Errorf("input %q: expected Verse, got %T (%+v)", tt.input, evaluated, evaluated)
				continue
			}
			if verseObj.Value != expected {
				t.Errorf("input %q: expected=%q, got=%q", tt.input, expected, verseObj.Value)
			}
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		}
	}
}

func TestParseBuiltinErrors(t *testing.T) {
	tests := []struct {
		input    string
		contains string
	}{
		{`parse(123)`, "argument to `parse` must be VERSE"},
		{`parse("{invalid}")`, "failed to parse"},
		{`parse()`, "wrong number of arguments"},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		errObj, ok := evaluated.(*object.Error)
		if !ok {
			t.Errorf("input %q: expected Error, got %T (%+v)", tt.input, evaluated, evaluated)
			continue
		}
		if !containsString(errObj.Message, tt.contains) {
			t.Errorf("input %q: error should contain %q, got %q", tt.input, tt.contains, errObj.Message)
		}
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && stringContains(s, substr)))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func testEvalWithParserErrors(input string) (object.Object, []string) {
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		return nil, p.Errors()
	}
	env := object.NewEnvironment()
	return Eval(program, env), nil
}

func TestImprovedErrorMessages(t *testing.T) {
	tests := []struct {
		input    string
		contains string
	}{
		// Parser errors should include line numbers
		{`meep x = 1;
meep y = ;`, "line 2"},
		// Evaluator errors should be descriptive
		{`meep x = 1; meep x = 2;`, "already declared"},
		{`y = 5;`, "identifier not found"},
		{`1 + "hello";`, "type mismatch"},
		{`true + false;`, "unknown operator"},
	}
	for _, tt := range tests {
		result, parserErrors := testEvalWithParserErrors(tt.input)
		var errMsg string
		if len(parserErrors) > 0 {
			errMsg = parserErrors[0]
		} else if result == nil {
			t.Fatalf("input %q: got nil with no parser errors", tt.input)
			continue
		} else {
			errObj, ok := result.(*object.Error)
			if !ok {
				t.Fatalf("input %q: expected Error, got %T (%+v)", tt.input, result, result)
				continue
			}
			errMsg = errObj.Message
		}
		if !stringContains(errMsg, tt.contains) {
			t.Errorf("input %q: error should contain %q, got %q",
				tt.input, tt.contains, errMsg)
		}
	}
}

func testFloatObject(t *testing.T, obj object.Object, expected float64) bool {
	t.Helper()
	result, ok := obj.(*object.Float)
	if !ok {
		t.Errorf("object is not Float. got=%T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. got=%f, want=%f",
			result.Value, expected)
		return false
	}
	return true
}

func TestEvalFloatExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"3.14", 3.14},
		{"0.5", 0.5},
		{"-3.14", -3.14},
		{"1.5 + 2.5", 4.0},
		{"10.0 - 3.5", 6.5},
		{"2.0 * 3.0", 6.0},
		{"10.0 / 4.0", 2.5},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testFloatObject(t, evaluated, tt.expected)
	}
}

func TestIntFloatMixedArithmetic(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"1 + 2.5", 3.5},
		{"2.5 + 1", 3.5},
		{"10 - 3.5", 6.5},
		{"3.5 * 2", 7.0},
		{"7 / 2.0", 3.5},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testFloatObject(t, evaluated, tt.expected)
	}
}

func TestFloatComparisons(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"1.5 < 2.5", true},
		{"2.5 > 1.5", true},
		{"1.5 == 1.5", true},
		{"1.5 != 2.5", true},
		{"1.5 <= 1.5", true},
		{"1.5 >= 2.5", false},
		// mixed int/float
		{"1 < 1.5", true},
		{"2.5 > 2", true},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestFloatBuiltins(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{`float(42)`, 42.0},
		{`float("3.14")`, 3.14},
		{`float(true)`, 1.0},
		{`float(false)`, 0.0},
		{`int(3.7)`, int64(3)},
		{`verse(3.14)`, "3.14"},
		{`bool(0.0)`, false},
		{`bool(1.5)`, true},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		switch expected := tt.expected.(type) {
		case float64:
			testFloatObject(t, evaluated, expected)
		case int64:
			testIntegerObject(t, evaluated, expected)
		case string:
			verseObj, ok := evaluated.(*object.Verse)
			if !ok {
				t.Errorf("input %q: not a Verse, got=%T", tt.input, evaluated)
			} else if verseObj.Value != expected {
				t.Errorf("input %q: wrong value. got=%q, want=%q", tt.input, verseObj.Value, expected)
			}
		case bool:
			testBooleanObject(t, evaluated, expected)
		}
	}
}

func TestModuloOperator(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"10 % 3", 1},
		{"15 % 5", 0},
		{"7 % 2", 1},
		{"100 % 7", 2},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestLogicalOperators(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"true and true", true},
		{"true and false", false},
		{"false and true", false},
		{"false and false", false},
		{"true or true", true},
		{"true or false", true},
		{"false or true", true},
		{"false or false", false},
		// with expressions
		{"(5 > 3) and (2 < 4)", true},
		{"(5 > 3) and (2 > 4)", false},
		{"(5 < 3) or (2 < 4)", true},
		{"(5 < 3) or (2 > 4)", false},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestBitwiseOperators(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"5 & 3", 1},      // 0101 & 0011 = 0001
		{"5 | 3", 7},      // 0101 | 0011 = 0111
		{"5 ^ 3", 6},      // 0101 ^ 0011 = 0110
		{"1 << 3", 8},     // 1 << 3 = 8
		{"16 >> 2", 4},    // 16 >> 2 = 4
		{"255 & 15", 15},  // 11111111 & 00001111 = 00001111
		{"170 | 85", 255}, // 10101010 | 01010101 = 11111111
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestCompoundAssignment(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"meep x = 5; x += 3; x;", 8},
		{"meep x = 10; x -= 4; x;", 6},
		{"meep x = 1; x += 1; x += 1; x += 1; x;", 4},
		{"meep x = 100; x -= 50; x -= 25; x;", 25},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestCompoundAssignmentFloat(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"meep x = 1.5; x += 2.5; x;", 4.0},
		{"meep x = 10.0; x -= 3.5; x;", 6.5},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testFloatObject(t, evaluated, tt.expected)
	}
}

func TestCompoundAssignmentVerse(t *testing.T) {
	input := `meep s = "hello"; s += " world"; s;`
	evaluated := testEval(input)
	verseObj, ok := evaluated.(*object.Verse)
	if !ok {
		t.Fatalf("not a Verse, got=%T", evaluated)
	}
	if verseObj.Value != "hello world" {
		t.Errorf("wrong value. got=%q, want=%q", verseObj.Value, "hello world")
	}
}

func TestArrayConcatenation(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"[1, 2] + [3, 4]", "[1, 2, 3, 4]"},
		{"[] + [1]", "[1]"},
		{"[1] + []", "[1]"},
		{`["a"] + ["b", "c"]`, `["a", "b", "c"]`},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		chimesObj, ok := evaluated.(*object.Chimes)
		if !ok {
			t.Errorf("input %q: not a Chimes, got=%T (%+v)", tt.input, evaluated, evaluated)
			continue
		}
		if chimesObj.Inspect() != tt.expected {
			t.Errorf("input %q: wrong value. got=%q, want=%q",
				tt.input, chimesObj.Inspect(), tt.expected)
		}
	}
}

func TestArrayConcatenationCompoundAssign(t *testing.T) {
	input := `meep arr = [1, 2]; arr += [3, 4]; arr;`
	evaluated := testEval(input)
	chimesObj, ok := evaluated.(*object.Chimes)
	if !ok {
		t.Fatalf("not a Chimes, got=%T", evaluated)
	}
	if chimesObj.Inspect() != "[1, 2, 3, 4]" {
		t.Errorf("wrong value. got=%q, want=%q", chimesObj.Inspect(), "[1, 2, 3, 4]")
	}
}

func TestBitwiseNotOperator(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"~0", -1},
		{"~1", -2},
		{"~255", -256},
		{"~(-1)", 0},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestTypeBuiltin(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`type(42)`, "int"},
		{`type(3.14)`, "float"},
		{`type("hello")`, "verse"},
		{`type(true)`, "bool"},
		{`type(false)`, "bool"},
		{`type(nil)`, "nil"},
		{`type([1, 2])`, "chimes"},
		{`type({"a": 1})`, "atlas"},
		{`type(tale(x) { x })`, "tale"},
		{`type(len)`, "tale"},
	}
	for _, tt := range tests {
		evaluated := testEval(tt.input)
		verseObj, ok := evaluated.(*object.Verse)
		if !ok {
			t.Errorf("input %q: not a Verse, got=%T (%+v)", tt.input, evaluated, evaluated)
			continue
		}
		if verseObj.Value != tt.expected {
			t.Errorf("input %q: wrong value. got=%q, want=%q",
				tt.input, verseObj.Value, tt.expected)
		}
	}
}
