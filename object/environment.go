package object

func NewEnclosedEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	return env
}

func NewEnvironment() *Environment {
	s := make(map[string]Object)
	return &Environment{store: s, outer: nil}
}

type Environment struct {
	store map[string]Object
	outer *Environment
}

func (e *Environment) Get(name string) (Object, bool) {
	obj, ok := e.store[name]
	if !ok && e.outer != nil {
		obj, ok = e.outer.Get(name)
	}
	return obj, ok
}

func (e *Environment) Set(name string, val Object) Object {
	e.store[name] = val
	return val
}

// UpdateExisting updates an existing variable in the scope where it was defined
// Returns true if the variable was found and updated, false otherwise
func (e *Environment) UpdateExisting(name string, val Object) bool {
	_, ok := e.store[name]
	if ok {
		e.store[name] = val
		return true
	}
	if e.outer != nil {
		return e.outer.UpdateExisting(name, val)
	}
	return false
}

// ExistsInCurrentScope checks if a variable exists in the current scope (not in outer scopes)
func (e *Environment) ExistsInCurrentScope(name string) bool {
	_, ok := e.store[name]
	return ok
}
