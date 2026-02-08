package evaluator

import (
	"fmt"
	"math"
	"strings"

	"github.com/qninhdt/bard-lang/ast"
	"github.com/qninhdt/bard-lang/object"
)

var (
	TRUE  = &object.Boolean{Value: true}
	FALSE = &object.Boolean{Value: false}
	NIL   = &object.Nil{}
)

func Eval(node ast.Node, env *object.Environment) object.Object {

	switch node := node.(type) {
	case *ast.Program:
		return evalProgram(node, env)
	case *ast.ExpressionStatement:
		return Eval(node.Expression, env)
	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}
	case *ast.FloatLiteral:
		return &object.Float{Value: node.Value}
	case *ast.BooleanLiteral:
		return nativeBoolToBooleanObject(node.Value)
	case *ast.NilLiteral:
		return NIL
	case *ast.FatedExpression:
		return evalFatedExpression(node, env)
	case *ast.BlockStatement:
		return evalBlockStatement(node, env)
	case *ast.PortalStatement:
		val := Eval(node.PortalValue, env)
		if isError(val) {
			return val
		}
		return &object.PortalValue{Value: val}
	case *ast.PrefixExpression:
		return evalPrefixExpression(node, env)
	case *ast.InfixExpression:
		return evalInfixExpression(node, env)
	case *ast.Identifier:
		return evalIdentifier(node, env)
	case *ast.MeepStatement:
		// Check if variable already exists in current scope
		if env.ExistsInCurrentScope(node.Name.Value) {
			return newError("line %d: identifier '%s' already declared",
				node.Token.Line, node.Name.Value)
		}
		val := Eval(node.Value, env)
		if isError(val) {
			return val
		}
		env.Set(node.Name.Value, val)
	case *ast.AssignmentExpression:
		val := Eval(node.Value, env)
		if isError(val) {
			return val
		}
		// Update existing variable in the scope where it was defined
		if !env.UpdateExisting(node.Name.Value, val) {
			return newError("line %d: identifier not found: %s",
				node.Token.Line, node.Name.Value)
		}
		return val
	case *ast.CompoundAssignmentExpression:
		return evalCompoundAssignment(node, env)
	case *ast.TaleExpression:
		params := node.Parameters
		body := node.Body
		return &object.Tale{Parameters: params, Env: env, Body: body}
	case *ast.TaleCallExpression:
		tale := Eval(node.Tale, env)
		if isError(tale) {
			return tale
		}

		// Check for argument count mismatch only for user-defined tales
		if tale.Type() == object.TALE_OBJ {
			if len(node.Arguments) != len(tale.(*object.Tale).Parameters) {
				return newError("line %d: wrong number of arguments: want=%d, got=%d",
					node.Token.Line, len(tale.(*object.Tale).Parameters), len(node.Arguments))
			}
		}

		args := evalExpressions(node.Arguments, env)
		if len(args) == 1 && isError(args[0]) {
			return args[0]
		}
		return applyTale(node.Token.Line, tale, args)
	case *ast.VerseLiteral:
		return &object.Verse{Value: node.Value}
	case *ast.ChimesLiteral:
		elements := evalExpressions(node.Elements, env)
		if len(elements) == 1 && isError(elements[0]) {
			return elements[0]
		}
		return &object.Chimes{Elements: elements}
	case *ast.IndexExpression:
		left := Eval(node.Left, env)
		if isError(left) {
			return left
		}
		index := Eval(node.Index, env)
		if isError(index) {
			return index
		}
		return evalIndexExpression(node.Token.Line, left, index)
	case *ast.AtlasLiteral:
		return evalAtlasLiteral(node, env)
	case *ast.JourneyExpression:
		return evalJourneyExpression(node, env)
	case *ast.ChantExpression:
		return evalChantExpression(node, env)
	case *ast.VanishStatement:
		return &object.Break{}
	case *ast.FlashStatement:
		return &object.Continue{}
	}

	return nil
}

func evalProgram(program *ast.Program, env *object.Environment) object.Object {
	var result object.Object
	for _, statement := range program.Statements {
		result = Eval(statement, env)
		switch result := result.(type) {
		case *object.PortalValue:
			return result.Value
		case *object.Error:
			return result
		}
	}
	return result
}

func evalBlockStatement(block *ast.BlockStatement, env *object.Environment) object.Object {
	var result object.Object
	for _, statement := range block.Statements {
		result = Eval(statement, env)
		if result != nil {
			rt := result.Type()
			if rt == object.PORTAL_VALUE_OBJ || rt == object.ERROR_OBJ ||
				rt == object.BREAK_OBJ || rt == object.CONTINUE_OBJ {
				return result
			}
		}
	}
	return result
}

func evalAtlasLiteral(node *ast.AtlasLiteral, env *object.Environment) object.Object {
	pairs := make(map[object.HashKey]object.HashPair)

	for keyNode, valueNode := range node.Pairs {
		key := Eval(keyNode, env)
		if isError(key) {
			return key
		}

		hashKey, ok := key.(object.Hashable)
		if !ok {
			return newError("line %d: unusable as atlas key: %s", node.Token.Line, key.Type())
		}

		value := Eval(valueNode, env)
		if isError(value) {
			return value
		}

		hashed := hashKey.HashKey()
		pairs[hashed] = object.HashPair{Key: key, Value: value}
	}

	return &object.Atlas{Pairs: pairs}
}

func evalExpressions(exps []ast.Expression, env *object.Environment) []object.Object {
	var result []object.Object

	for _, e := range exps {
		evaluated := Eval(e, env)
		if isError(evaluated) {
			return []object.Object{evaluated}
		}
		result = append(result, evaluated)
	}

	return result
}

func evalIdentifier(node *ast.Identifier, env *object.Environment) object.Object {
	if val, ok := env.Get(node.Value); ok {
		return val
	}

	if builtin, ok := builtins[node.Value]; ok {
		return builtin
	}

	return newError("line %d: identifier not found: %s", node.Token.Line, node.Value)
}

func evalPrefixExpression(node *ast.PrefixExpression, env *object.Environment) object.Object {
	right := Eval(node.Right, env)

	if isError(right) {
		return right
	}

	switch node.Operator {
	case "not":
		return evalBangOperatorExpression(right)
	case "-":
		return evalMinusPrefixOperatorExpression(node.Token.Line, right)
	case "~":
		return evalBitNotOperatorExpression(node.Token.Line, right)
	default:
		return newError("line %d: unknown operator: %s%s", node.Token.Line, node.Operator, right.Type())
	}
}

func evalBangOperatorExpression(right object.Object) object.Object {
	switch right {
	case TRUE:
		return FALSE
	case FALSE:
		return TRUE
	case NIL:
		return TRUE
	default:
		return FALSE
	}
}

func evalMinusPrefixOperatorExpression(line int, right object.Object) object.Object {
	switch r := right.(type) {
	case *object.Integer:
		return &object.Integer{Value: -r.Value}
	case *object.Float:
		return &object.Float{Value: -r.Value}
	default:
		return newError("line %d: unknown operator: -%s", line, right.Type())
	}
}

func evalBitNotOperatorExpression(line int, right object.Object) object.Object {
	switch r := right.(type) {
	case *object.Integer:
		return &object.Integer{Value: ^r.Value}
	default:
		return newError("line %d: unknown operator: ~%s", line, right.Type())
	}
}

func evalInfixExpression(node *ast.InfixExpression, env *object.Environment) object.Object {
	left := Eval(node.Left, env)

	if isError(left) {
		return left
	}

	right := Eval(node.Right, env)

	if isError(right) {
		return right
	}

	line := node.Token.Line

	// Handle 'in' operator separately
	if node.Operator == "in" {
		return evalInOperator(line, left, right)
	}

	// Handle logical operators with short-circuit possible extension
	if node.Operator == "and" {
		return nativeBoolToBooleanObject(isTruthy(left) && isTruthy(right))
	}
	if node.Operator == "or" {
		return nativeBoolToBooleanObject(isTruthy(left) || isTruthy(right))
	}

	switch {
	case left.Type() == object.INTEGER_OBJ && right.Type() == object.INTEGER_OBJ:
		return evalIntegerInfixExpression(line, node.Operator, left, right)
	case left.Type() == object.FLOAT_OBJ && right.Type() == object.FLOAT_OBJ:
		return evalFloatInfixExpression(line, node.Operator, left, right)
	case left.Type() == object.INTEGER_OBJ && right.Type() == object.FLOAT_OBJ:
		promoted := &object.Float{Value: float64(left.(*object.Integer).Value)}
		return evalFloatInfixExpression(line, node.Operator, promoted, right)
	case left.Type() == object.FLOAT_OBJ && right.Type() == object.INTEGER_OBJ:
		promoted := &object.Float{Value: float64(right.(*object.Integer).Value)}
		return evalFloatInfixExpression(line, node.Operator, left, promoted)
	case left.Type() == object.VERSE_OBJ && right.Type() == object.VERSE_OBJ:
		return evalVerseInfixExpression(line, node.Operator, left, right)
	case left.Type() == object.CHIMES_OBJ && right.Type() == object.CHIMES_OBJ:
		return evalChimesInfixExpression(line, node.Operator, left, right)
	case node.Operator == "==":
		return nativeBoolToBooleanObject(left == right)
	case node.Operator == "!=":
		return nativeBoolToBooleanObject(left != right)
	case left.Type() != right.Type():
		return newError("line %d: type mismatch: %s %s %s",
			line, left.Type(), node.Operator, right.Type())
	default:
		return newError("line %d: unknown operator: %s %s %s",
			line, left.Type(), node.Operator, right.Type())
	}
}

func evalVerseInfixExpression(line int, operator string, left, right object.Object) object.Object {
	leftVal := left.(*object.Verse).Value
	rightVal := right.(*object.Verse).Value

	switch operator {
	case "+":
		return &object.Verse{Value: leftVal + rightVal}
	default:
		return newError("line %d: unknown operator: %s %s %s",
			line, left.Type(), operator, right.Type())
	}
}

func evalIndexExpression(line int, left, index object.Object) object.Object {
	switch {
	case left.Type() == object.CHIMES_OBJ && index.Type() == object.INTEGER_OBJ:
		return evalChimesIndexExpression(left, index)
	case left.Type() == object.VERSE_OBJ && index.Type() == object.INTEGER_OBJ:
		return evalVerseIndexExpression(left, index)
	case left.Type() == object.ATLAS_OBJ:
		return evalAtlasIndexExpression(line, left, index)
	default:
		return newError("line %d: index operator not supported: %s", line, left.Type())
	}
}

func evalChimesIndexExpression(left, index object.Object) object.Object {
	chimesObject := left.(*object.Chimes)
	idx := index.(*object.Integer).Value
	max := int64(len(chimesObject.Elements) - 1)

	if idx < 0 || idx > max {
		return NIL
	}

	return chimesObject.Elements[idx]
}

func evalVerseIndexExpression(left, index object.Object) object.Object {
	verseObject := left.(*object.Verse)
	idx := index.(*object.Integer).Value
	max := int64(len(verseObject.Value) - 1)

	if idx < 0 || idx > max {
		return NIL
	}

	return &object.Verse{Value: string(verseObject.Value[idx])}
}

func evalAtlasIndexExpression(line int, left, index object.Object) object.Object {
	atlasObject := left.(*object.Atlas)

	hashKey, ok := index.(object.Hashable)
	if !ok {
		return newError("line %d: unusable as hash key: %s", line, index.Type())
	}

	pair, ok := atlasObject.Pairs[hashKey.HashKey()]
	if !ok {
		return NIL
	}

	return pair.Value
}

func evalIntegerInfixExpression(line int, operator string, left, right object.Object) object.Object {
	leftVal := left.(*object.Integer).Value
	rightVal := right.(*object.Integer).Value

	switch operator {
	case "+":
		return &object.Integer{Value: leftVal + rightVal}
	case "-":
		return &object.Integer{Value: leftVal - rightVal}
	case "*":
		return &object.Integer{Value: leftVal * rightVal}
	case "/":
		return &object.Integer{Value: leftVal / rightVal}
	case "%":
		return &object.Integer{Value: leftVal % rightVal}
	case "<":
		return nativeBoolToBooleanObject(leftVal < rightVal)
	case ">":
		return nativeBoolToBooleanObject(leftVal > rightVal)
	case "<=":
		return nativeBoolToBooleanObject(leftVal <= rightVal)
	case ">=":
		return nativeBoolToBooleanObject(leftVal >= rightVal)
	case "==":
		return nativeBoolToBooleanObject(leftVal == rightVal)
	case "!=":
		return nativeBoolToBooleanObject(leftVal != rightVal)
	case "&":
		return &object.Integer{Value: leftVal & rightVal}
	case "|":
		return &object.Integer{Value: leftVal | rightVal}
	case "^":
		return &object.Integer{Value: leftVal ^ rightVal}
	case "<<":
		return &object.Integer{Value: leftVal << uint(rightVal)}
	case ">>":
		return &object.Integer{Value: leftVal >> uint(rightVal)}
	default:
		return newError("line %d: unknown operator: %s %s %s",
			line, left.Type(), operator, right.Type())
	}
}

func applyTale(line int, fn object.Object, args []object.Object) object.Object {
	switch fn := fn.(type) {
	case *object.Tale:
		extendedEnv := extendTaleEnv(fn, args)
		evaluated := Eval(fn.Body, extendedEnv)
		return unwrapPortalValue(evaluated)
	case *object.BuiltinTale:
		return fn.Fn(args...)
	default:
		return newError("line %d: not a function: %s", line, fn.Type())
	}
}

func extendTaleEnv(
	fn *object.Tale,
	args []object.Object,
) *object.Environment {
	env := object.NewEnclosedEnvironment(fn.Env)
	for paramIdx, param := range fn.Parameters {
		env.Set(param.Value, args[paramIdx])
	}
	return env
}

func unwrapPortalValue(obj object.Object) object.Object {
	if returnValue, ok := obj.(*object.PortalValue); ok {
		return returnValue.Value
	}
	return obj
}

func nativeBoolToBooleanObject(input bool) *object.Boolean {
	if input {
		return TRUE
	}
	return FALSE
}

func evalFatedExpression(ie *ast.FatedExpression, env *object.Environment) object.Object {
	condition := Eval(ie.Condition, env)

	if isError(condition) {
		return condition
	}

	if isTruthy(condition) {
		return Eval(ie.Consequence, env)
	} else if ie.Alternative != nil {
		return Eval(ie.Alternative, env)
	} else {
		return NIL
	}
}

func isTruthy(obj object.Object) bool {
	switch obj {
	case NIL:
		return false
	case TRUE:
		return true
	case FALSE:
		return false
	default:
		return true
	}
}

func newError(format string, a ...interface{}) *object.Error {
	return &object.Error{Message: fmt.Sprintf(format, a...)}
}

func isError(obj object.Object) bool {
	if obj != nil {
		return obj.Type() == object.ERROR_OBJ
	}
	return false
}

func evalJourneyExpression(node *ast.JourneyExpression, env *object.Environment) object.Object {
	iterable := Eval(node.Iterable, env)
	if isError(iterable) {
		return iterable
	}

	var elements []object.Object

	switch obj := iterable.(type) {
	case *object.Chimes:
		elements = obj.Elements
	default:
		return newError("line %d: journey requires a chimes (array), got %s", node.Token.Line, iterable.Type())
	}

	var result object.Object = NIL

	for _, elem := range elements {
		loopEnv := object.NewEnclosedEnvironment(env)
		loopEnv.Set(node.Ident.Value, elem)

		result = Eval(node.Body, loopEnv)

		if result != nil {
			switch result.Type() {
			case object.BREAK_OBJ:
				return NIL
			case object.CONTINUE_OBJ:
				continue
			case object.PORTAL_VALUE_OBJ, object.ERROR_OBJ:
				return result
			}
		}
	}

	return NIL
}

func evalChantExpression(node *ast.ChantExpression, env *object.Environment) object.Object {
	for {
		condition := Eval(node.Condition, env)
		if isError(condition) {
			return condition
		}

		if !isTruthy(condition) {
			break
		}

		result := Eval(node.Body, env)

		if result != nil {
			switch result.Type() {
			case object.BREAK_OBJ:
				return NIL
			case object.CONTINUE_OBJ:
				continue
			case object.PORTAL_VALUE_OBJ, object.ERROR_OBJ:
				return result
			}
		}
	}

	return NIL
}

func evalFloatInfixExpression(line int, operator string, left, right object.Object) object.Object {
	leftVal := left.(*object.Float).Value
	rightVal := right.(*object.Float).Value

	switch operator {
	case "+":
		return &object.Float{Value: leftVal + rightVal}
	case "-":
		return &object.Float{Value: leftVal - rightVal}
	case "*":
		return &object.Float{Value: leftVal * rightVal}
	case "/":
		return &object.Float{Value: leftVal / rightVal}
	case "%":
		return &object.Float{Value: math.Mod(leftVal, rightVal)}
	case "<":
		return nativeBoolToBooleanObject(leftVal < rightVal)
	case ">":
		return nativeBoolToBooleanObject(leftVal > rightVal)
	case "<=":
		return nativeBoolToBooleanObject(leftVal <= rightVal)
	case ">=":
		return nativeBoolToBooleanObject(leftVal >= rightVal)
	case "==":
		return nativeBoolToBooleanObject(leftVal == rightVal)
	case "!=":
		return nativeBoolToBooleanObject(leftVal != rightVal)
	default:
		return newError("line %d: unknown operator: %s %s %s",
			line, left.Type(), operator, right.Type())
	}
}

func evalChimesInfixExpression(line int, operator string, left, right object.Object) object.Object {
	leftArr := left.(*object.Chimes)
	rightArr := right.(*object.Chimes)

	switch operator {
	case "+":
		newElements := make([]object.Object, 0, len(leftArr.Elements)+len(rightArr.Elements))
		newElements = append(newElements, leftArr.Elements...)
		newElements = append(newElements, rightArr.Elements...)
		return &object.Chimes{Elements: newElements}
	default:
		return newError("line %d: unknown operator: %s %s %s",
			line, left.Type(), operator, right.Type())
	}
}

func evalCompoundAssignment(node *ast.CompoundAssignmentExpression, env *object.Environment) object.Object {
	current, ok := env.Get(node.Name.Value)
	if !ok {
		return newError("line %d: identifier not found: %s",
			node.Token.Line, node.Name.Value)
	}

	val := Eval(node.Value, env)
	if isError(val) {
		return val
	}

	// Determine the arithmetic operator from += or -=
	var op string
	switch node.Operator {
	case "+=":
		op = "+"
	case "-=":
		op = "-"
	default:
		return newError("line %d: unknown compound operator: %s", node.Token.Line, node.Operator)
	}

	result := evalArithmeticOp(node.Token.Line, op, current, val)
	if isError(result) {
		return result
	}

	if !env.UpdateExisting(node.Name.Value, result) {
		return newError("line %d: identifier not found: %s",
			node.Token.Line, node.Name.Value)
	}
	return result
}

func evalArithmeticOp(line int, op string, left, right object.Object) object.Object {
	switch {
	case left.Type() == object.INTEGER_OBJ && right.Type() == object.INTEGER_OBJ:
		return evalIntegerInfixExpression(line, op, left, right)
	case left.Type() == object.FLOAT_OBJ && right.Type() == object.FLOAT_OBJ:
		return evalFloatInfixExpression(line, op, left, right)
	case left.Type() == object.INTEGER_OBJ && right.Type() == object.FLOAT_OBJ:
		promoted := &object.Float{Value: float64(left.(*object.Integer).Value)}
		return evalFloatInfixExpression(line, op, promoted, right)
	case left.Type() == object.FLOAT_OBJ && right.Type() == object.INTEGER_OBJ:
		promoted := &object.Float{Value: float64(right.(*object.Integer).Value)}
		return evalFloatInfixExpression(line, op, left, promoted)
	case left.Type() == object.VERSE_OBJ && right.Type() == object.VERSE_OBJ && op == "+":
		return &object.Verse{Value: left.(*object.Verse).Value + right.(*object.Verse).Value}
	case left.Type() == object.CHIMES_OBJ && right.Type() == object.CHIMES_OBJ && op == "+":
		leftArr := left.(*object.Chimes)
		rightArr := right.(*object.Chimes)
		newElements := make([]object.Object, 0, len(leftArr.Elements)+len(rightArr.Elements))
		newElements = append(newElements, leftArr.Elements...)
		newElements = append(newElements, rightArr.Elements...)
		return &object.Chimes{Elements: newElements}
	default:
		return newError("line %d: type mismatch: %s %s %s",
			line, left.Type(), op, right.Type())
	}
}

func evalInOperator(line int, left, right object.Object) object.Object {
	switch r := right.(type) {
	case *object.Verse:
		// substring in string
		l, ok := left.(*object.Verse)
		if !ok {
			return newError("line %d: right operand of 'in' is VERSE, but left operand is %s (expected VERSE)", line, left.Type())
		}
		return nativeBoolToBooleanObject(strings.Contains(r.Value, l.Value))

	case *object.Chimes:
		// item in array — compare by value
		for _, elem := range r.Elements {
			if objectsEqual(left, elem) {
				return TRUE
			}
		}
		return FALSE

	case *object.Atlas:
		// key in atlas — check if key exists
		hashable, ok := left.(object.Hashable)
		if !ok {
			return newError("line %d: unusable as atlas key: %s", line, left.Type())
		}
		_, exists := r.Pairs[hashable.HashKey()]
		return nativeBoolToBooleanObject(exists)

	default:
		return newError("line %d: unsupported right operand for 'in': %s. Expected VERSE, CHIMES, or ATLAS", line, right.Type())
	}
}

func objectsEqual(a, b object.Object) bool {
	if a.Type() != b.Type() {
		return false
	}
	switch av := a.(type) {
	case *object.Integer:
		return av.Value == b.(*object.Integer).Value
	case *object.Float:
		return av.Value == b.(*object.Float).Value
	case *object.Boolean:
		return av.Value == b.(*object.Boolean).Value
	case *object.Verse:
		return av.Value == b.(*object.Verse).Value
	default:
		return a == b
	}
}
