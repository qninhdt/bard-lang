package object

import (
	"bytes"
	"fmt"
	"hash/fnv"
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
	FLOAT_OBJ        = "FLOAT"
	BOOLEAN_OBJ      = "BOOLEAN"
	NIL_OBJ          = "NIL"
	PORTAL_VALUE_OBJ = "RETURN_VALUE"
	ERROR_OBJ        = "ERROR"
	TALE_OBJ         = "TALE"         // function
	BUILTIN_TALE_OBJ = "BUILTIN_TALE" // builtin function
	VERSE_OBJ        = "VERSE"        // string
	CHIMES_OBJ       = "CHIMES"       // array
	ATLAS_OBJ        = "ATLAS"        // map
	BREAK_OBJ        = "BREAK"        // vanish signal
	CONTINUE_OBJ     = "CONTINUE"     // flash signal
)

type Integer struct {
	Value int64
}

func (i *Integer) Type() ObjectType { return INTEGER_OBJ }
func (i *Integer) Inspect() string  { return fmt.Sprintf("%d", i.Value) }

type Float struct {
	Value float64
}

func (f *Float) Type() ObjectType { return FLOAT_OBJ }
func (f *Float) Inspect() string {
	s := fmt.Sprintf("%g", f.Value)
	return s
}

type Boolean struct {
	Value bool
}

func (b *Boolean) Type() ObjectType { return BOOLEAN_OBJ }
func (b *Boolean) Inspect() string  { return fmt.Sprintf("%t", b.Value) }

type Nil struct{}

func (n *Nil) Type() ObjectType { return NIL_OBJ }
func (n *Nil) Inspect() string  { return "nil" }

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

type Break struct{}

func (b *Break) Type() ObjectType { return BREAK_OBJ }
func (b *Break) Inspect() string  { return "vanish" }

type Continue struct{}

func (c *Continue) Type() ObjectType { return CONTINUE_OBJ }
func (c *Continue) Inspect() string  { return "flash" }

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
	out.WriteString(") { ")
	out.WriteString(f.Body.String())
	out.WriteString(" }")
	return out.String()
}

type BuiltinTaleFunction func(args ...Object) Object

type BuiltinTale struct {
	Fn BuiltinTaleFunction
}

func (bt *BuiltinTale) Type() ObjectType { return BUILTIN_TALE_OBJ }
func (bt *BuiltinTale) Inspect() string  { return "builtin tale function" }

type Verse struct {
	Value string
}

func (s *Verse) Type() ObjectType { return VERSE_OBJ }
func (s *Verse) Inspect() string  { return "\"" + s.Value + "\"" }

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

type Hashable interface {
	HashKey() HashKey
}

type HashKey struct {
	Type  ObjectType
	Value uint64
}

func (b *Boolean) HashKey() HashKey {
	var value uint64
	if b.Value {
		value = 1
	} else {
		value = 0
	}
	return HashKey{Type: b.Type(), Value: value}
}

func (i *Integer) HashKey() HashKey {
	return HashKey{Type: i.Type(), Value: uint64(i.Value)}
}

func (f *Float) HashKey() HashKey {
	h := fnv.New64a()
	h.Write([]byte(fmt.Sprintf("%g", f.Value)))
	return HashKey{Type: f.Type(), Value: h.Sum64()}
}

func (s *Verse) HashKey() HashKey {
	h := fnv.New64a()
	h.Write([]byte(s.Value))
	return HashKey{Type: s.Type(), Value: h.Sum64()}
}

type HashPair struct {
	Key   Object
	Value Object
}

type Atlas struct {
	Pairs map[HashKey]HashPair
}

func (h *Atlas) Type() ObjectType { return ATLAS_OBJ }
func (h *Atlas) Inspect() string {
	var out bytes.Buffer

	pairs := []string{}
	for _, pair := range h.Pairs {
		pairs = append(pairs, fmt.Sprintf("%s: %s",
			pair.Key.Inspect(), pair.Value.Inspect()))
	}

	out.WriteString("{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")

	return out.String()
}
