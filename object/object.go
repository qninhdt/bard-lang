package object

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/qninhdt/bard-lang/ast"
)

type ObjectType string

type Object interface {
	Type() ObjectType
	Inspect() string
}

const (
	INTEGER_OBJ      = "INTEGER"
	BOOLEAN_OBJ      = "BOOLEAN"
	NULL_OBJ         = "NULL"
	PORTAL_VALUE_OBJ = "RETURN_VALUE"
	ERROR_OBJ        = "ERROR"
	TALE_OBJ         = "TALE"         // function
	BUILTIN_TALE_OBJ = "BUILTIN_TALE" // builtin function
	VERSE_OBJ        = "VERSE"        // string
	CHIMES_OBJ       = "CHIMES"       // array
	ATLAS_OBJ        = "ATLAS"        // map
)

type Integer struct {
	Value int64
}

func (i *Integer) Type() ObjectType { return INTEGER_OBJ }
func (i *Integer) Inspect() string  { return fmt.Sprintf("%d", i.Value) }

type Boolean struct {
	Value bool
}

func (b *Boolean) Type() ObjectType { return BOOLEAN_OBJ }
func (b *Boolean) Inspect() string  { return fmt.Sprintf("%t", b.Value) }

type Null struct{}

func (n *Null) Type() ObjectType { return NULL_OBJ }
func (n *Null) Inspect() string  { return "nil" }

type PortalValue struct {
	Value Object
}

func (rv *PortalValue) Type() ObjectType { return PORTAL_VALUE_OBJ }
func (rv *PortalValue) Inspect() string  { return rv.Value.Inspect() }

type Error struct {
	Message string
}

func (e *Error) Type() ObjectType { return ERROR_OBJ }
func (e *Error) Inspect() string  { return "ERROR: " + e.Message }

type Tale struct {
	Parameters []*ast.Identifier
	Body       *ast.BlockStatement
	Env        *Environment
}

func (f *Tale) Type() ObjectType { return TALE_OBJ }
func (f *Tale) Inspect() string {
	var out bytes.Buffer
	params := []string{}
	for _, p := range f.Parameters {
		params = append(params, p.String())
	}
	out.WriteString("tale")
	out.WriteString("(")
	out.WriteString(strings.Join(params, ", "))
	out.WriteString(") {\n")
	out.WriteString(f.Body.String())
	out.WriteString("\n}")
	return out.String()
}

type BuiltinTaleFunction func(args ...Object) Object

type BuiltinTale struct {
	Fn BuiltinTaleFunction
}

func (bt *BuiltinTale) Type() ObjectType { return BUILTIN_TALE_OBJ }
func (bt *BuiltinTale) Inspect() string  { return "builtin tale function" }

type String struct {
	Value string
}

func (s *String) Type() ObjectType { return VERSE_OBJ }
func (s *String) Inspect() string  { return "\"" + s.Value + "\"" }

type Chimes struct {
	Elements []Object
}

func (a *Chimes) Type() ObjectType { return CHIMES_OBJ }
func (a *Chimes) Inspect() string {
	var out bytes.Buffer

	elements := []string{}
	for _, e := range a.Elements {
		elements = append(elements, e.Inspect())
	}

	out.WriteString("[")
	out.WriteString(strings.Join(elements, ", "))
	out.WriteString("]")
	return out.String()
}
