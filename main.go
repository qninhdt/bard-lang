package main

import (
	"fmt"
	"os"
	"os/user"

	"github.com/qninhdt/bard-lang/repl"
)

func main() {
	user, err := user.Current()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Welcome to the Stage, %s!\n", user.Username)
	fmt.Printf("The Bard environment is ready. Compose your masterpiece:\n")

	repl.Start(os.Stdin, os.Stdout)
}
