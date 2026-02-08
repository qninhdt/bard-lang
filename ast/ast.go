package ast

import (
	"bytes"
	"strings"

	"github.com/qninhdt/bard-lang/token"
)

type Node interface {
	TokenLiteral() string
	String() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	}
	return ""
}

func (p *Program) String() string {
	var out bytes.Buffer
	for _, s := range p.Statements {
		out.WriteString(s.String())
	}
	return out.String()
}

type BlockStatement struct {
	Token      token.Token // the { token
	Statements []Statement
}

func (bs *BlockStatement) statementNode()       {}
func (bs *BlockStatement) TokenLiteral() string { return bs.Token.Literal }

func (bs *BlockStatement) String() string {
	var out bytes.Buffer
	for _, s := range bs.Statements {
		out.WriteString(s.String())
	}
	return out.String()
}

type MeepStatement struct {
	Token token.Token
	Name  *Identifier
	Value Expression
}

func (ms *MeepStatement) statementNode()       {}
func (ms *MeepStatement) TokenLiteral() string { return ms.Token.Literal }

func (ms *MeepStatement) String() string {
	var out bytes.Buffer

	out.WriteString(ms.TokenLiteral() + " ")
	out.WriteString(ms.Name.String())
	out.WriteString(" = ")

	if ms.Value != nil {
		out.WriteString(ms.Value.String())
	} else {
		out.WriteString("nil")
	}

	out.WriteString(";")

	return out.String()
}

type PortalStatement struct {
	Token       token.Token
	PortalValue Expression
}

func (rs *PortalStatement) statementNode()       {}
func (rs *PortalStatement) TokenLiteral() string { return rs.Token.Literal }

func (rs *PortalStatement) String() string {
	var out bytes.Buffer

	out.WriteString(rs.TokenLiteral() + " ")

	if rs.PortalValue != nil {
		out.WriteString(rs.PortalValue.String())
	}

	out.WriteString(";")

	return out.String()
}

type ExpressionStatement struct {
	Token      token.Token // the first token of the expression
	Expression Expression
}

func (es *ExpressionStatement) statementNode()       {}
func (es *ExpressionStatement) TokenLiteral() string { return es.Token.Literal }

func (es *ExpressionStatement) String() string {
	if es.Expression != nil {
		return es.Expression.String()
	}
	return ""
}

type Identifier struct {
	Token token.Token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Value }

func (i *Identifier) String() string {
	return i.Value
}

type IntegerLiteral struct {
	Token token.Token
	Value int64
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }

func (il *IntegerLiteral) String() string {
	return il.Token.Literal
}

type FloatLiteral struct {
	Token token.Token
	Value float64
}

func (fl *FloatLiteral) expressionNode()      {}
func (fl *FloatLiteral) TokenLiteral() string { return fl.Token.Literal }

func (fl *FloatLiteral) String() string {
	return fl.Token.Literal
}

type BooleanLiteral struct {
	Token token.Token
	Value bool
}

func (b *BooleanLiteral) expressionNode()      {}
func (b *BooleanLiteral) TokenLiteral() string { return b.Token.Literal }

func (b *BooleanLiteral) String() string {
	return b.Token.Literal
}

type NilLiteral struct {
	Token token.Token
}

func (nl *NilLiteral) expressionNode()      {}
func (nl *NilLiteral) TokenLiteral() string { return nl.Token.Literal }

func (nl *NilLiteral) String() string {
	return nl.Token.Literal
}

type VerseLiteral struct {
	Token token.Token
	Value string
}

func (sl *VerseLiteral) expressionNode()      {}
func (sl *VerseLiteral) TokenLiteral() string { return sl.Token.Literal }

func (sl *VerseLiteral) String() string {
	return sl.Token.Literal
}

type PrefixExpression struct {
	Token    token.Token // The prefix token, e.g. !
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) expressionNode()      {}
func (pe *PrefixExpression) TokenLiteral() string { return pe.Token.Literal }

func (pe *PrefixExpression) String() string {
	var out bytes.Buffer
	out.WriteString("(")
	out.WriteString(pe.Operator)
	out.WriteString(pe.Right.String())
	out.WriteString(")")
	return out.String()
}

type InfixExpression struct {
	Token    token.Token // The operator token, e.g. +
	Left     Expression
	Operator string
	Right    Expression
}

func (ie *InfixExpression) expressionNode()      {}
func (ie *InfixExpression) TokenLiteral() string { return ie.Token.Literal }

func (ie *InfixExpression) String() string {
	var out bytes.Buffer
	out.WriteString("(")
	out.WriteString(ie.Left.String())
	out.WriteString(" " + ie.Operator + " ")
	out.WriteString(ie.Right.String())
	out.WriteString(")")
	return out.String()
}

type FatedExpression struct {
	Token       token.Token // The 'if' token
	Condition   Expression
	Consequence *BlockStatement
	Alternative *BlockStatement
}

func (ie *FatedExpression) expressionNode()      {}
func (ie *FatedExpression) TokenLiteral() string { return ie.Token.Literal }

func (ie *FatedExpression) String() string {
	var out bytes.Buffer

	out.WriteString("if (")
	out.WriteString(ie.Condition.String())
	out.WriteString(") ")
	out.WriteString(ie.Consequence.String())

	if ie.Alternative != nil {
		out.WriteString("else ")
		out.WriteString(ie.Alternative.String())
	}

	return out.String()
}

type TaleExpression struct {
	Token      token.Token // The 'tale' token
	Parameters []*Identifier
	Body       *BlockStatement
}

func (te *TaleExpression) expressionNode()      {}
func (te *TaleExpression) TokenLiteral() string { return te.Token.Literal }

func (te *TaleExpression) String() string {
	var out bytes.Buffer

	out.WriteString(te.TokenLiteral())
	out.WriteString("(")
	for i, p := range te.Parameters {
		out.WriteString(p.String())
		if i < len(te.Parameters)-1 {
			out.WriteString(", ")
		}
	}
	out.WriteString(") ")
	out.WriteString(te.Body.String())

	return out.String()
}

type TaleCallExpression struct {
	Token     token.Token // The '(' token
	Tale      Expression  // Identifier or TaleExpression
	Arguments []Expression
}

func (tce *TaleCallExpression) expressionNode()      {}
func (tce *TaleCallExpression) TokenLiteral() string { return tce.Token.Literal }

func (tce *TaleCallExpression) String() string {
	var out bytes.Buffer

	out.WriteString(tce.Tale.String())
	out.WriteString("(")
	for i, a := range tce.Arguments {
		out.WriteString(a.String())
		if i < len(tce.Arguments)-1 {
			out.WriteString(", ")
		}
	}
	out.WriteString(")")

	return out.String()
}

type ChimesLiteral struct {
	Token    token.Token // the '[' token
	Elements []Expression
}

func (al *ChimesLiteral) expressionNode()      {}
func (al *ChimesLiteral) TokenLiteral() string { return al.Token.Literal }

func (al *ChimesLiteral) String() string {
	var out bytes.Buffer

	out.WriteString("[")

	for i, el := range al.Elements {
		out.WriteString(el.String())
		if i < len(al.Elements)-1 {
			out.WriteString(", ")
		}
	}

	out.WriteString("]")

	return out.String()
}

type IndexExpression struct {
	Token token.Token // the [ token
	Left  Expression
	Index Expression
}

func (ie *IndexExpression) expressionNode()      {}
func (ie *IndexExpression) TokenLiteral() string { return ie.Token.Literal }

func (ie *IndexExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(ie.Left.String())
	out.WriteString("[")
	out.WriteString(ie.Index.String())
	out.WriteString("])")

	return out.String()
}

type AtlasLiteral struct {
	Token token.Token // the '{' token
	Pairs map[Expression]Expression
}

func (hl *AtlasLiteral) expressionNode()      {}
func (hl *AtlasLiteral) TokenLiteral() string { return hl.Token.Literal }

func (hl *AtlasLiteral) String() string {
	var out bytes.Buffer

	pairs := []string{}
	for key, value := range hl.Pairs {
		pairs = append(pairs, key.String()+":"+value.String())
	}

	out.WriteString("{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")

	return out.String()
}

type AssignmentExpression struct {
	Token token.Token // the '=' token
	Name  *Identifier
	Value Expression
}

func (ae *AssignmentExpression) expressionNode()      {}
func (ae *AssignmentExpression) TokenLiteral() string { return ae.Token.Literal }

func (ae *AssignmentExpression) String() string {
	var out bytes.Buffer

	out.WriteString(ae.Name.String())
	out.WriteString(" = ")
	if ae.Value != nil {
		out.WriteString(ae.Value.String())
	}

	return out.String()
}

// CompoundAssignmentExpression represents: x += expr, x -= expr
type CompoundAssignmentExpression struct {
	Token    token.Token // the '+=' or '-=' token
	Name     *Identifier
	Operator string // "+=" or "-="
	Value    Expression
}

func (ca *CompoundAssignmentExpression) expressionNode()      {}
func (ca *CompoundAssignmentExpression) TokenLiteral() string { return ca.Token.Literal }

func (ca *CompoundAssignmentExpression) String() string {
	var out bytes.Buffer
	out.WriteString(ca.Name.String())
	out.WriteString(" " + ca.Operator + " ")
	if ca.Value != nil {
		out.WriteString(ca.Value.String())
	}
	return out.String()
}

// JourneyExpression represents: journey (ident in iterable) { body }
type JourneyExpression struct {
	Token    token.Token // the 'journey' token
	Ident    *Identifier
	Iterable Expression
	Body     *BlockStatement
}

func (je *JourneyExpression) expressionNode()      {}
func (je *JourneyExpression) TokenLiteral() string { return je.Token.Literal }

func (je *JourneyExpression) String() string {
	var out bytes.Buffer
	out.WriteString("journey (")
	out.WriteString(je.Ident.String())
	out.WriteString(" in ")
	out.WriteString(je.Iterable.String())
	out.WriteString(") ")
	out.WriteString(je.Body.String())
	return out.String()
}

// ChantExpression represents: chant (condition) { body }
type ChantExpression struct {
	Token     token.Token // the 'chant' token
	Condition Expression
	Body      *BlockStatement
}

func (ce *ChantExpression) expressionNode()      {}
func (ce *ChantExpression) TokenLiteral() string { return ce.Token.Literal }

func (ce *ChantExpression) String() string {
	var out bytes.Buffer
	out.WriteString("chant (")
	out.WriteString(ce.Condition.String())
	out.WriteString(") ")
	out.WriteString(ce.Body.String())
	return out.String()
}

// VanishStatement represents: vanish (break)
type VanishStatement struct {
	Token token.Token
}

func (vs *VanishStatement) statementNode()       {}
func (vs *VanishStatement) TokenLiteral() string { return vs.Token.Literal }
func (vs *VanishStatement) String() string       { return "vanish;" }

// FlashStatement represents: flash (continue)
type FlashStatement struct {
	Token token.Token
}

func (fs *FlashStatement) statementNode()       {}
func (fs *FlashStatement) TokenLiteral() string { return fs.Token.Literal }
func (fs *FlashStatement) String() string       { return "flash;" }
