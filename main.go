package main

import (
	"fmt"
	"log"
	"os"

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

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("not enough arguments to the login command")
	}

	username := cmd.args[0]
	err := s.config.SetUser(username)
	if err != nil {
		return fmt.Errorf("error setting username %w", err)
	}

	fmt.Printf("username has been set to \"%v\"\n", username)

	return nil
}

func main() {
	s := state{
		config: &config.Config{},
	}

	config, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	s.config = &config

	c := commands{
		cmds: map[string](func(*state, command) error){
			"login": handlerLogin,
		},
	}

	args := os.Args
	if len(args) < 2 {
		log.Fatal("please provide an argument with the command")
	}

	cmd := command{
		name: args[1],
		args: args[2:],
	}

	err = c.run(&s, cmd)
	if err != nil {
		log.Fatal(err)
	}
}
