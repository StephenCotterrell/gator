package main

import (
	"fmt"
	"os"

	"github.com/StephenCotterrell/blogaggregator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error reading file: %s", err)
		return
	}

	s := state{cfg: &cfg}
	cmds := commands{
		commands: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)

	arguments := os.Args

	if len(arguments) < 2 {
		fmt.Printf("at least two arguments are required\n")
		os.Exit(1)
	}

	command := command{
		name:      arguments[1],
		arguments: arguments[2:],
	}

	err = cmds.run(&s, command)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to run command: %v\n", err)
		os.Exit(1)
	}
}

type state struct {
	cfg *config.Config
}

type command struct {
	name      string
	arguments []string
}

type commands struct {
	commands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	handler, exists := c.commands[cmd.name]
	if !exists {
		return fmt.Errorf("the command does not exist")
	}
	return handler(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	if c.commands == nil {
		c.commands = make(map[string]func(*state, command) error)
	}

	if name == "" || f == nil {
		fmt.Printf("invalid command registration")
	}

	if _, exists := c.commands[name]; exists {
		fmt.Printf("command already registered: %s", name)
	}
	c.commands[name] = f
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("login handler requires arguments")
	}

	if err := s.cfg.SetUser(cmd.arguments[0]); err != nil {
		return fmt.Errorf("there was an error setting the user: %w", err)
	}

	fmt.Printf("user has been set to %s", cmd.arguments[0])
	return nil
}
