package evaluator

import "github.com/qninhdt/bard-lang/object"

var builtins = map[string]*object.BuiltinTale{
	"len":     {Fn: lenBuiltin},
	"collect": {Fn: collectBuiltin},
	"throw":   {Fn: throwBuiltin},
}

func lenBuiltin(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1",
			len(args))
	}
	switch arg := args[0].(type) {
	case *object.String:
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
