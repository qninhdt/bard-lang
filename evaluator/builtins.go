package evaluator

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/qninhdt/bard-lang/object"
)

var builtins = map[string]*object.BuiltinTale{
	"len":     {Fn: lenBuiltin},
	"collect": {Fn: collectBuiltin},
	"throw":   {Fn: throwBuiltin},
	"sing":    {Fn: singBuiltin},
	"listen":  {Fn: listenBuiltin},
	"int":     {Fn: intBuiltin},
	"float":   {Fn: floatBuiltin},
	"verse":   {Fn: verseBuiltin},
	"bool":    {Fn: boolBuiltin},
	"path":    {Fn: pathBuiltin},
	"parse":   {Fn: parseBuiltin},
	"type":    {Fn: typeBuiltin},
}

func lenBuiltin(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1",
			len(args))
	}
	switch arg := args[0].(type) {
	case *object.Verse:
		return &object.Integer{Value: int64(len(arg.Value))}
	case *object.Chimes:
		return &object.Integer{Value: int64(len(arg.Elements))}
	default:
		return newError("argument to `len` not supported, got %s",
			args[0].Type())
	}
}

func collectBuiltin(args ...object.Object) object.Object {
	if len(args) <= 1 {
		return newError("wrong number of arguments. got=0, want>1")
	}

	chimes, ok := args[0].(*object.Chimes)
	if !ok {
		return newError("first argument to `collect` must be Chimes, got %s",
			args[0].Type())
	}

	newElements := append(chimes.Elements, args[1:]...)

	return &object.Chimes{Elements: newElements}
}

func throwBuiltin(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1",
			len(args))
	}

	chimes, ok := args[0].(*object.Chimes)
	if !ok {
		return newError("argument to `throw` must be Chimes, got %s",
			args[0].Type())
	}

	if len(chimes.Elements) == 0 {
		return newError("cannot throw from empty Chimes")
	}

	newElements := chimes.Elements[0 : len(chimes.Elements)-1]

	return &object.Chimes{Elements: newElements}
}

func singBuiltin(args ...object.Object) object.Object {
	for i, arg := range args {
		if i > 0 {
			fmt.Print(" ")
		}
		// check if arg is string
		switch arg := arg.(type) {
		case *object.Verse:
			fmt.Print(arg.Value)
		default:
			fmt.Print(arg.Inspect())
		}
	}
	fmt.Println()
	return NIL
}

func listenBuiltin(args ...object.Object) object.Object {
	if len(args) != 0 {
		return newError("wrong number of arguments. got=%d, want=0", len(args))
	}

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return newError("failed to read input: %s", err.Error())
	}

	// Remove newline character
	if len(input) > 0 && input[len(input)-1] == '\n' {
		input = input[:len(input)-1]
	}
	// Remove carriage return on Windows
	if len(input) > 0 && input[len(input)-1] == '\r' {
		input = input[:len(input)-1]
	}

	return &object.Verse{Value: input}
}

func intBuiltin(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}

	switch arg := args[0].(type) {
	case *object.Integer:
		return arg
	case *object.Float:
		return &object.Integer{Value: int64(arg.Value)}
	case *object.Boolean:
		if arg.Value {
			return &object.Integer{Value: 1}
		}
		return &object.Integer{Value: 0}
	case *object.Verse:
		val, err := strconv.ParseInt(arg.Value, 10, 64)
		if err != nil {
			return NIL
		}
		return &object.Integer{Value: val}
	default:
		return NIL
	}
}

func floatBuiltin(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}

	switch arg := args[0].(type) {
	case *object.Float:
		return arg
	case *object.Integer:
		return &object.Float{Value: float64(arg.Value)}
	case *object.Boolean:
		if arg.Value {
			return &object.Float{Value: 1.0}
		}
		return &object.Float{Value: 0.0}
	case *object.Verse:
		val, err := strconv.ParseFloat(arg.Value, 64)
		if err != nil {
			return NIL
		}
		return &object.Float{Value: val}
	default:
		return NIL
	}
}

func verseBuiltin(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}

	switch arg := args[0].(type) {
	case *object.Verse:
		return arg
	case *object.Integer:
		return &object.Verse{Value: fmt.Sprintf("%d", arg.Value)}
	case *object.Float:
		return &object.Verse{Value: fmt.Sprintf("%g", arg.Value)}
	case *object.Boolean:
		return &object.Verse{Value: fmt.Sprintf("%t", arg.Value)}
	default:
		return NIL
	}
}

func boolBuiltin(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}

	switch arg := args[0].(type) {
	case *object.Boolean:
		return arg
	case *object.Integer:
		if arg.Value == 0 {
			return FALSE
		}
		return TRUE
	case *object.Float:
		if arg.Value == 0.0 {
			return FALSE
		}
		return TRUE
	case *object.Verse:
		if arg.Value == "" {
			return FALSE
		}
		return TRUE
	default:
		return NIL
	}
}

// path(end) returns [0, 1, ..., end-1]
// path(start, end) returns [start, start+1, ..., end-1]
func pathBuiltin(args ...object.Object) object.Object {
	var start, end int64

	switch len(args) {
	case 1:
		endArg, ok := args[0].(*object.Integer)
		if !ok {
			return newError("argument to `path` must be INTEGER, got %s", args[0].Type())
		}
		start = 0
		end = endArg.Value
	case 2:
		startArg, ok := args[0].(*object.Integer)
		if !ok {
			return newError("argument to `path` must be INTEGER, got %s", args[0].Type())
		}
		endArg, ok := args[1].(*object.Integer)
		if !ok {
			return newError("argument to `path` must be INTEGER, got %s", args[1].Type())
		}
		start = startArg.Value
		end = endArg.Value
	default:
		return newError("wrong number of arguments. got=%d, want=1 or 2", len(args))
	}

	elements := []object.Object{}
	for i := start; i < end; i++ {
		elements = append(elements, &object.Integer{Value: i})
	}

	return &object.Chimes{Elements: elements}
}

// parse(verse) converts a JSON string into Bard objects
func parseBuiltin(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}

	verse, ok := args[0].(*object.Verse)
	if !ok {
		return newError("argument to `parse` must be VERSE, got %s", args[0].Type())
	}

	var raw interface{}
	err := json.Unmarshal([]byte(verse.Value), &raw)
	if err != nil {
		return newError("failed to parse verse as JSON: %s", err.Error())
	}

	return jsonToObject(raw)
}

func jsonToObject(val interface{}) object.Object {
	switch v := val.(type) {
	case float64:
		// If the float is a whole number, return Integer
		if v == float64(int64(v)) {
			return &object.Integer{Value: int64(v)}
		}
		return &object.Float{Value: v}
	case string:
		return &object.Verse{Value: v}
	case bool:
		if v {
			return TRUE
		}
		return FALSE
	case nil:
		return NIL
	case []interface{}:
		elements := make([]object.Object, len(v))
		for i, elem := range v {
			elements[i] = jsonToObject(elem)
		}
		return &object.Chimes{Elements: elements}
	case map[string]interface{}:
		pairs := make(map[object.HashKey]object.HashPair)
		for key, value := range v {
			keyObj := &object.Verse{Value: key}
			valObj := jsonToObject(value)
			pairs[keyObj.HashKey()] = object.HashPair{Key: keyObj, Value: valObj}
		}
		return &object.Atlas{Pairs: pairs}
	default:
		return NIL
	}
}

func typeBuiltin(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}
	var typeName string
	switch args[0].(type) {
	case *object.Integer:
		typeName = "int"
	case *object.Float:
		typeName = "float"
	case *object.Boolean:
		typeName = "bool"
	case *object.Verse:
		typeName = "verse"
	case *object.Chimes:
		typeName = "chimes"
	case *object.Atlas:
		typeName = "atlas"
	case *object.Tale:
		typeName = "tale"
	case *object.BuiltinTale:
		typeName = "tale"
	case *object.Nil:
		typeName = "nil"
	default:
		typeName = "unknown"
	}
	return &object.Verse{Value: typeName}
}
