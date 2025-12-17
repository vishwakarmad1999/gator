package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vishwakarmad1999/gator/internal/database"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("not enough arguments to the register command")
	}

	name := cmd.args[0]

	res, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("error creating user %w", err)
	}

	fmt.Println("User created successfully with id:", res.ID)
	s.config.SetUser(res.Name)

	return nil
}
