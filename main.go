package main

import (
	"fmt"
	"os"
	"os/user"

	"github.com/qninhdt/bard-lang/evaluator"
	"github.com/qninhdt/bard-lang/lexer"
	"github.com/qninhdt/bard-lang/object"
	"github.com/qninhdt/bard-lang/parser"
	"github.com/qninhdt/bard-lang/repl"
)

func main() {
	user, err := user.Current()
	if err != nil {
		panic(err)
	}

	// Check if a filename was provided as argument
	if len(os.Args) > 1 {
		filename := os.Args[1]
		runFile(filename)
	} else {
		// No arguments, start REPL
		fmt.Printf("Welcome to the Stage, %s!\n", user.Username)
		fmt.Printf("The Bard environment is ready. Compose your masterpiece:\n")
		repl.Start(os.Stdin, os.Stdout)
	}
}

func runFile(filename string) {
	// Read the file
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file '%s': %v\n", filename, err)
		os.Exit(1)
	}

	// Parse and evaluate
	l := lexer.New(string(content))
	p := parser.New(l)
	program := p.ParseProgram()

	// Check for parser errors
	if len(p.Errors()) != 0 {
		fmt.Fprintf(os.Stderr, "Parser errors in '%s':\n", filename)
		for _, msg := range p.Errors() {
			fmt.Fprintf(os.Stderr, "\t%s\n", msg)
		}
		os.Exit(1)
	}

	// Evaluate the program
	env := object.NewEnvironment()
	result := evaluator.Eval(program, env)

	// Check for evaluation errors
	if result != nil {
		if errObj, ok := result.(*object.Error); ok {
			fmt.Fprintf(os.Stderr, "Runtime error in '%s': %s\n", filename, errObj.Message)
			os.Exit(1)
		}
	}
}
