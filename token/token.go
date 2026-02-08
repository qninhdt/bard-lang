package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

const (
	// Special Tokens
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// Identifiers + literals
	IDENT = "IDENT" // add, foobar, x, y, ...
	INT   = "INT"   // 1343456
	FLOAT = "FLOAT" // 3.14
	VERSE = "VERSE"
	NIL   = "NIL"

	// Determiners
	LPAREN    = "("
	RPAREN    = ")"
	LBRACE    = "{"
	RBRACE    = "}"
	COMMA     = ","
	SEMICOLON = ";"
	LBRACKET  = "["
	RBRACKET  = "]"
	COLON     = ":"

	// Operators
	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	ASTERISK = "*"
	SLASH    = "/"
	PERCENT  = "%"
	LT       = "<"
	GT       = ">"
	LT_EQ    = "<="
	GT_EQ    = ">="
	EQ       = "=="
	NOT_EQ   = "!="
	BIT_AND  = "&"
	BIT_OR   = "|"
	BIT_XOR  = "^"
	BIT_NOT  = "~"
	LSHIFT   = "<<"
	RSHIFT   = ">>"
	PLUS_EQ  = "+="
	MINUS_EQ = "-="

	// Keywords
	TALE    = "TALE"
	MEEP    = "MEEP"
	PORTAL  = "PORTAL"
	FATED   = "FATED"
	TWISTED = "TWISTED"
	TRUE    = "TRUE"
	FALSE   = "FALSE"
	JOURNEY = "JOURNEY"
	CHANT   = "CHANT"
	VANISH  = "VANISH"
	FLASH   = "FLASH"
	IN      = "IN"
	AND     = "AND"
	OR      = "OR"
	NOT     = "NOT"
)

var keywords = map[string]TokenType{
	"tale":    TALE,
	"meep":    MEEP,
	"portal":  PORTAL,
	"fated":   FATED,
	"twisted": TWISTED,
	"true":    TRUE,
	"false":   FALSE,
	"nil":     NIL,
	"journey": JOURNEY,
	"chant":   CHANT,
	"vanish":  VANISH,
	"flash":   FLASH,
	"in":      IN,
	"and":     AND,
	"or":      OR,
	"not":     NOT,
}

func New(tokenType TokenType, ch byte) Token {
	return Token{Type: tokenType, Literal: string(ch)}
}

func NewWithPos(tokenType TokenType, literal string, line, column int) Token {
	return Token{Type: tokenType, Literal: literal, Line: line, Column: column}
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}
