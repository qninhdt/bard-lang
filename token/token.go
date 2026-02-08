package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	// Special Tokens
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// Identifiers + literals
	IDENT = "IDENT" // add, foobar, x, y, ...
	INT   = "INT"   // 1343456
	VERSE = "VERSE"

	// Determiners
	LPAREN    = "("
	RPAREN    = ")"
	LBRACE    = "{"
	RBRACE    = "}"
	COMMA     = ","
	SEMICOLON = ";"
	LBRACKET  = "["
	RBRACKET  = "]"

	// Operators
	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	ASTERISK = "*"
	SLASH    = "/"
	LT       = "<"
	GT       = ">"
	EQ       = "=="
	NOT_EQ   = "!="
	BANG     = "!"

	// Keywords
	TALE   = "TALE"
	MEEP   = "MEEP"
	PORTAL = "PORTAL"
	FATED  = "FATED"
	TWISTED = "TWISTED"
	TRUE   = "TRUE"
	FALSE  = "FALSE"
)

var keywords = map[string]TokenType{
	"tale":    TALE,
	"meep":    MEEP,
	"portal":  PORTAL,
	"fated":   FATED,
	"twisted": TWISTED,
	"true":    TRUE,
	"false":   FALSE,
	"eq":      EQ,
	"not_eq":  NOT_EQ,
}

func New(tokenType TokenType, ch byte) Token {
	return Token{Type: tokenType, Literal: string(ch)}
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}
