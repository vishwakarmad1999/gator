package main

import (
	"log"
	"os"

	config "github.com/vishwakarmad1999/gator/internal/config"
)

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
