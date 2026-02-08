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
		{"!true", false},
		{"!false", true},
		{"!5", false},
		{"!!true", true},
		{"!!false", false},
		{"!!5", true},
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
	if obj != NULL {
		t.Errorf("object is not NULL. got=%T (%+v)", obj, obj)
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
			"type mismatch: INTEGER + BOOLEAN",
		},
		{
			"5 + true; 5;",
			"type mismatch: INTEGER + BOOLEAN",
		},
		{
			"-true",
			"unknown operator: -BOOLEAN",
		},
		{
			"true + false;",
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"5; true + false; 5",
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"fated (10 > 1) { true + false; }",
			"unknown operator: BOOLEAN + BOOLEAN",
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
			"unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"foobar",
			"identifier not found: foobar",
		},
		{
			`"Hello" - "World"`,
			"unknown operator: VERSE - VERSE",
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
	str, ok := evaluated.(*object.String)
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
	str, ok := evaluated.(*object.String)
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
			strObj, ok := evaluated.(*object.String)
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
