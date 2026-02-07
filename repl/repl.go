package repl

import (
	"io"

	"github.com/chzyer/readline"
	"github.com/qninhdt/bard-lang/evaluator"
	"github.com/qninhdt/bard-lang/lexer"
	"github.com/qninhdt/bard-lang/object"
	"github.com/qninhdt/bard-lang/parser"
)

const PROMPT = ">> "

type readCloser struct {
	io.Reader
}

func (r *readCloser) Close() error {
	return nil
}

func Start(in io.Reader, out io.Writer) {
	rl, err := readline.NewEx(&readline.Config{
		Prompt:      PROMPT,
		HistoryFile: "/tmp/bard-lang-history.txt",
		Stdin:       &readCloser{in},
		Stdout:      out,
	})
	if err != nil {
		panic(err)
	}
	defer rl.Close()

	env := object.NewEnvironment()

	for {
		line, err := rl.Readline()
		if err != nil {
			return
		}

		p := parser.New(lexer.New(line))
		program := p.ParseProgram()

		if len(p.Errors()) != 0 {
			printParserErrors(out, p.Errors())
			continue
		}
		evaluated := evaluator.Eval(program, env)
		if evaluated != nil {
			io.WriteString(out, evaluated.Inspect())
			io.WriteString(out, "\n")
		}
	}
}

func printParserErrors(out io.Writer, errors []string) {
	for _, msg := range errors {
		io.WriteString(out, "\t"+msg+"\n")
	}
}
