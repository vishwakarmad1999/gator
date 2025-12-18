package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	config "github.com/vishwakarmad1999/gator/internal/config"
	"github.com/vishwakarmad1999/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUserByName(context.Background(), s.config.CurrentUsername)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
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
		cmds: map[string]func(*state, command) error{},
	}

	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("reset", handlerDelete)
	c.register("users", handlerUsers)
	c.register("agg", handlerAgg)
	c.register("addfeed", middlewareLoggedIn(handlerAddfeed))
	c.register("feeds", handlerFeeds)
	c.register("follow", middlewareLoggedIn(handlerFollow))
	c.register("following", middlewareLoggedIn(handlerFollowing))
	c.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	args := os.Args
	if len(args) < 2 {
		log.Fatal("please provide an argument with the command")
	}

	cmd := command{
		name: args[1],
		args: args[2:],
	}

	if _, ok := c.cmds[cmd.name]; !ok {
		log.Fatalf("%v command not found in the list", cmd.name)
	}

	db, err := sql.Open("postgres", config.DBUrl)
	if err != nil {
		log.Fatal(err)
	}

	dbQueries := database.New(db)
	s.db = dbQueries

	err = c.run(&s, cmd)
	if err != nil {
		log.Fatal(err)
	}
}
