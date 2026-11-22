package commands

import "fmt"

type command struct {
	name        string
	description string
	callback    func() error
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
		},
	}
}

func (e *Engine) Exec(name string) error {
	v, ok := e.commands[name]
	if ok {
		err := v.callback()
		if err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("No such command\n")
}
