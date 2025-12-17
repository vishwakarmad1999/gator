package main

import (
	"fmt"

	config "github.com/vishwakarmad1999/gator/internal/config"
)

type state struct {
	config *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	cmds map[string](func(*state, command) error)
}

func (c *commands) run(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("username is required")
	}

	s.config.SetUser(cmd.args[0])

	return nil
}

func (c *commands) register(name string, f func(s *state, cmd command) error) {
	// todo
}
