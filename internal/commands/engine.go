package commands

import (
	"fmt"
	"os"
)

type command struct {
	name        string
	description string
	callback    func(...string) error
}

type Engine struct {
	commands map[string]command
}

func InitEngine() *Engine {
	return &Engine{
		commands: map[string]command{
			"init": command{
				name:        "init",
				description: "Initializes shgit repo",
				callback:    initRepo,
			},
			"hash-object": command{
				name:        "init",
				description: "Hashes the file and returns hex representation",
				callback:    hashObject,
			},
			"add": command{
				name:        "add",
				description: "Starts tracking file",
				callback:    add,
			},
		},
	}
}

func (e *Engine) Exec(name string) error {
	v, ok := e.commands[name]
	if ok {
		err := v.callback(os.Args[2:]...)
		if err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("No such command\n")
}
