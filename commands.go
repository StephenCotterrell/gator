package main

import "fmt"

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
