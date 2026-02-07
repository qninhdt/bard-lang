package ast

import (
	"testing"

	"github.com/qninhdt/bard-lang/token"
)

func TestString(t *testing.T) {
	program := &Program{
		Statements: []Statement{
			&MotifStatement{
				Token: token.Token{Type: token.MOTIF, Literal: "motif"},
				Name:  &Identifier{Token: token.Token{Type: token.IDENT, Literal: "bardabez"}, Value: "bardabez"},
				Value: &Identifier{Token: token.Token{Type: token.INT, Literal: "123"}, Value: "123"},
			},
		},
	}

	if program.String() != "motif bardabez = 123;" {
		t.Errorf("program.String() wrong. got=%q", program.String())
	}
}
