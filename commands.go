package main

import (
	config "github.com/vishwakarmad1999/gator/internal/config"
	"github.com/vishwakarmad1999/gator/internal/database"
)

type state struct {
	db     *database.Queries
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
	return c.cmds[cmd.name](s, cmd)
}

func (c *commands) register(name string, f func(s *state, cmd command) error) {
	c.cmds[name] = f
}
