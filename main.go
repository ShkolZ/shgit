package main

import (
	"os"

	"github.com/shkolz/shgit/internal/commands"
)

func main() {
	eng := commands.InitEngine()
	err := eng.Exec(os.Args[1])
	if err != nil {
		os.Stderr.WriteString("erorr: " + err.Error() + "\n")
	}
}
