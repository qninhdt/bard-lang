package lexer

import (
	"testing"

	"github.com/qninhdt/bard-lang/token"
)

func TestNextToken(t *testing.T) {
	input := `meep six = 6;
meep seven = 7;

meep add = tale(x, y) {
	portal x + y;
};

meep result = add(six, seven);
+-*/<>

fated (5 < 10) {
	portal true;
} twisted {
	portal false;
}

10 == 10;
10 != 9;
"foobar"
"foo bar"
[1, "two", 3];
{"foo": "bar"}
nil;
`

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.MEEP, "meep"},
		{token.IDENT, "six"},
		{token.ASSIGN, "="},
		{token.INT, "6"},
		{token.SEMICOLON, ";"},

		{token.MEEP, "meep"},
		{token.IDENT, "seven"},
		{token.ASSIGN, "="},
		{token.INT, "7"},
		{token.SEMICOLON, ";"},

		{token.MEEP, "meep"},
		{token.IDENT, "add"},
		{token.ASSIGN, "="},
		{token.TALE, "tale"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.COMMA, ","},
		{token.IDENT, "y"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},

		{token.PORTAL, "portal"},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.IDENT, "y"},
		{token.SEMICOLON, ";"},

		{token.RBRACE, "}"},
		{token.SEMICOLON, ";"},

		{token.MEEP, "meep"},
		{token.IDENT, "result"},
		{token.ASSIGN, "="},
		{token.IDENT, "add"},
		{token.LPAREN, "("},
		{token.IDENT, "six"},
		{token.COMMA, ","},
		{token.IDENT, "seven"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},

		{token.PLUS, "+"},
		{token.MINUS, "-"},
		{token.ASTERISK, "*"},
		{token.SLASH, "/"},
		{token.LT, "<"},
		{token.GT, ">"},

		{token.FATED, "fated"},
		{token.LPAREN, "("},
		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},

		{token.PORTAL, "portal"},
		{token.TRUE, "true"},
		{token.SEMICOLON, ";"},

		{token.RBRACE, "}"},
		{token.TWISTED, "twisted"},
		{token.LBRACE, "{"},

		{token.PORTAL, "portal"},
		{token.FALSE, "false"},
		{token.SEMICOLON, ";"},

		{token.RBRACE, "}"},

		{token.INT, "10"},
		{token.EQ, "=="},
		{token.INT, "10"},
		{token.SEMICOLON, ";"},

		{token.INT, "10"},
		{token.NOT_EQ, "!="},
		{token.INT, "9"},
		{token.SEMICOLON, ";"},

		{token.VERSE, "foobar"},
		{token.VERSE, "foo bar"},

		{token.LBRACKET, "["},
		{token.INT, "1"},
		{token.COMMA, ","},
		{token.VERSE, "two"},
		{token.COMMA, ","},
		{token.INT, "3"},
		{token.RBRACKET, "]"},
		{token.SEMICOLON, ";"},

		{token.LBRACE, "{"},
		{token.VERSE, "foo"},
		{token.COLON, ":"},
		{token.VERSE, "bar"},
		{token.RBRACE, "}"},

		{token.NIL, "nil"},
		{token.SEMICOLON, ";"},

		{token.EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestComparisonOperators(t *testing.T) {
	input := `5 <= 10;
10 >= 5;
3 < 4;
4 > 3;
`
	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.INT, "5"},
		{token.LT_EQ, "<="},
		{token.INT, "10"},
		{token.SEMICOLON, ";"},

		{token.INT, "10"},
		{token.GT_EQ, ">="},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},

		{token.INT, "3"},
		{token.LT, "<"},
		{token.INT, "4"},
		{token.SEMICOLON, ";"},

		{token.INT, "4"},
		{token.GT, ">"},
		{token.INT, "3"},
		{token.SEMICOLON, ";"},

		{token.EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestComments(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []struct {
			expectedType    token.TokenType
			expectedLiteral string
		}
	}{
		{
			name:  "full line comment is skipped",
			input: "~~ this is a comment\n5;",
			expected: []struct {
				expectedType    token.TokenType
				expectedLiteral string
			}{
				{token.INT, "5"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "inline comment after code",
			input: "meep x = 5; ~~ declare x\n10;",
			expected: []struct {
				expectedType    token.TokenType
				expectedLiteral string
			}{
				{token.MEEP, "meep"},
				{token.IDENT, "x"},
				{token.ASSIGN, "="},
				{token.INT, "5"},
				{token.SEMICOLON, ";"},
				{token.INT, "10"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "multiple comments",
			input: "~~ first comment\nmeep a = 1;\n~~ second comment\nmeep b = 2;",
			expected: []struct {
				expectedType    token.TokenType
				expectedLiteral string
			}{
				{token.MEEP, "meep"},
				{token.IDENT, "a"},
				{token.ASSIGN, "="},
				{token.INT, "1"},
				{token.SEMICOLON, ";"},
				{token.MEEP, "meep"},
				{token.IDENT, "b"},
				{token.ASSIGN, "="},
				{token.INT, "2"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "comment at end of file without newline",
			input: "5; ~~ end",
			expected: []struct {
				expectedType    token.TokenType
				expectedLiteral string
			}{
				{token.INT, "5"},
				{token.SEMICOLON, ";"},
				{token.EOF, ""},
			},
		},
		{
			name:  "single tilde is bitwise NOT",
			input: "~",
			expected: []struct {
				expectedType    token.TokenType
				expectedLiteral string
			}{
				{token.BIT_NOT, "~"},
				{token.EOF, ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			for i, exp := range tt.expected {
				tok := l.NextToken()
				if tok.Type != exp.expectedType {
					t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
						i, exp.expectedType, tok.Type)
				}
				if tok.Literal != exp.expectedLiteral {
					t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
						i, exp.expectedLiteral, tok.Literal)
				}
			}
		})
	}
}

func TestNewOperatorTokens(t *testing.T) {
	input := `5 % 3;
true and false;
true or false;
not true;
5 & 3;
5 | 3;
5 ^ 3;
~5;
1 << 3;
16 >> 2;
x += 1;
x -= 1;
3.14;
`
	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.INT, "5"},
		{token.PERCENT, "%"},
		{token.INT, "3"},
		{token.SEMICOLON, ";"},

		{token.TRUE, "true"},
		{token.AND, "and"},
		{token.FALSE, "false"},
		{token.SEMICOLON, ";"},

		{token.TRUE, "true"},
		{token.OR, "or"},
		{token.FALSE, "false"},
		{token.SEMICOLON, ";"},

		{token.NOT, "not"},
		{token.TRUE, "true"},
		{token.SEMICOLON, ";"},

		{token.INT, "5"},
		{token.BIT_AND, "&"},
		{token.INT, "3"},
		{token.SEMICOLON, ";"},

		{token.INT, "5"},
		{token.BIT_OR, "|"},
		{token.INT, "3"},
		{token.SEMICOLON, ";"},

		{token.INT, "5"},
		{token.BIT_XOR, "^"},
		{token.INT, "3"},
		{token.SEMICOLON, ";"},

		{token.BIT_NOT, "~"},
		{token.INT, "5"},
		{token.SEMICOLON, ";"},

		{token.INT, "1"},
		{token.LSHIFT, "<<"},
		{token.INT, "3"},
		{token.SEMICOLON, ";"},

		{token.INT, "16"},
		{token.RSHIFT, ">>"},
		{token.INT, "2"},
		{token.SEMICOLON, ";"},

		{token.IDENT, "x"},
		{token.PLUS_EQ, "+="},
		{token.INT, "1"},
		{token.SEMICOLON, ";"},

		{token.IDENT, "x"},
		{token.MINUS_EQ, "-="},
		{token.INT, "1"},
		{token.SEMICOLON, ";"},

		{token.FLOAT, "3.14"},
		{token.SEMICOLON, ";"},

		{token.EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}
