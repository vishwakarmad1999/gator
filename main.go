package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	config "github.com/vishwakarmad1999/gator/internal/config"
	"github.com/vishwakarmad1999/gator/internal/database"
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
			"login":     handlerLogin,
			"register":  handlerRegister,
			"reset":     handlerDelete,
			"users":     handlerUsers,
			"agg":       handlerAgg,
			"addfeed":   handlerAddfeed,
			"feeds":     handlerFeeds,
			"follow":    handlerFollow,
			"following": handlerFollowing,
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
