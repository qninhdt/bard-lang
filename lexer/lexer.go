package lexer

import "github.com/qninhdt/bard-lang/token"

type Lexer struct {
	input        string
	position     int  // current position in input (points to current char)
	readPosition int  // current reading position in input (after current char)
	ch           byte // current char under examination
	line         int  // current line number (1-based)
	column       int  // current column number (1-based)
}

func New(input string) *Lexer {
	l := &Lexer{input: input, line: 1, column: 0}
	l.readChar()
	return l
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token

	// skip spaces, tabs, newlines, etc.
	l.skipWhitespace()

	// skip comments starting with ~~
	if l.ch == '~' && l.peekChar() == '~' {
		l.skipComment()
		return l.NextToken()
	}

	// Capture position at the start of the token
	tokLine := l.line
	tokCol := l.column

	switch l.ch {
	case '=':
		tok = l.makeTwoCharToken('=', token.EQ, token.ASSIGN)
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.NOT_EQ, Literal: string(ch) + string(l.ch)}
		} else {
			tok = token.New(token.ILLEGAL, l.ch)
		}
	case '<':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.LT_EQ, Literal: string(ch) + string(l.ch)}
		} else if l.peekChar() == '<' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.LSHIFT, Literal: string(ch) + string(l.ch)}
		} else {
			tok = token.New(token.LT, l.ch)
		}
	case '>':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.GT_EQ, Literal: string(ch) + string(l.ch)}
		} else if l.peekChar() == '>' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Type: token.RSHIFT, Literal: string(ch) + string(l.ch)}
		} else {
			tok = token.New(token.GT, l.ch)
		}
	case '+':
		tok = l.makeTwoCharToken('=', token.PLUS_EQ, token.PLUS)
	case '-':
		tok = l.makeTwoCharToken('=', token.MINUS_EQ, token.MINUS)
	case '*':
		tok = token.New(token.ASTERISK, l.ch)
	case '/':
		tok = token.New(token.SLASH, l.ch)
	case '%':
		tok = token.New(token.PERCENT, l.ch)
	case '&':
		tok = token.New(token.BIT_AND, l.ch)
	case '|':
		tok = token.New(token.BIT_OR, l.ch)
	case '^':
		tok = token.New(token.BIT_XOR, l.ch)
	case '~':
		tok = token.New(token.BIT_NOT, l.ch)
	case '(':
		tok = token.New(token.LPAREN, l.ch)
	case ')':
		tok = token.New(token.RPAREN, l.ch)
	case '{':
		tok = token.New(token.LBRACE, l.ch)
	case '}':
		tok = token.New(token.RBRACE, l.ch)
	case ',':
		tok = token.New(token.COMMA, l.ch)
	case ';':
		tok = token.New(token.SEMICOLON, l.ch)
	case '"':
		tok.Type = token.VERSE
		tok.Literal = l.readVerse()
	case '[':
		tok = token.New(token.LBRACKET, l.ch)
	case ']':
		tok = token.New(token.RBRACKET, l.ch)
	case ':':
		tok = token.New(token.COLON, l.ch)
	case 0:
		tok.Literal = ""
		tok.Type = token.EOF
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdent(tok.Literal)
			tok.Line = tokLine
			tok.Column = tokCol
			return tok
		} else if isDigit(l.ch) {
			tok.Literal = l.readNumber()
			if l.ch == '.' && isDigit(l.peekChar()) {
				l.readChar() // consume '.'
				fraction := l.readNumber()
				tok.Literal = tok.Literal + "." + fraction
				tok.Type = token.FLOAT
			} else {
				tok.Type = token.INT
			}
			tok.Line = tokLine
			tok.Column = tokCol
			return tok
		} else {
			tok = token.New(token.ILLEGAL, l.ch)
		}
	}

	tok.Line = tokLine
	tok.Column = tokCol
	l.readChar()
	return tok
}

// makeTwoCharToken checks if the next char matches nextCh.
// If so, returns a two-character token (twoCharType), otherwise a single-character token (oneCharType).
func (l *Lexer) makeTwoCharToken(nextCh byte, twoCharType, oneCharType token.TokenType) token.Token {
	if l.peekChar() == nextCh {
		ch := l.ch
		l.readChar()
		return token.Token{Type: twoCharType, Literal: string(ch) + string(l.ch)}
	}
	return token.New(oneCharType, l.ch)
}

func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	} else {
		return l.input[l.readPosition]
	}
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	if l.position < len(l.input) && l.position >= 0 && l.input[l.position] == '\n' {
		l.line++
		l.column = 0
	}
	l.position = l.readPosition
	l.readPosition += 1
	l.column++
}

func (l *Lexer) readVerse() string {
	var result []byte
	l.readChar() // skip opening quote

	for l.ch != '"' && l.ch != 0 {
		if l.ch == '\\' {
			l.readChar() // move to character after backslash
			switch l.ch {
			case 'n':
				result = append(result, '\n')
			case 't':
				result = append(result, '\t')
			case 'r':
				result = append(result, '\r')
			case '\\':
				result = append(result, '\\')
			case '"':
				result = append(result, '"')
			default:
				// Unknown escape sequence, keep both backslash and character
				result = append(result, '\\', l.ch)
			}
		} else {
			result = append(result, l.ch)
		}
		l.readChar()
	}

	return string(result)
}

func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	literal := l.input[position:l.position]
	return literal
}

func (l *Lexer) readNumber() string {
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	literal := l.input[position:l.position]
	return literal
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func (l *Lexer) skipComment() {
	// Skip the two ~ characters
	l.readChar()
	l.readChar()
	// Skip until end of line or end of file
	for l.ch != '\n' && l.ch != 0 {
		l.readChar()
	}
	// Skip the newline character if present
	if l.ch == '\n' {
		l.readChar()
	}
}

func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
