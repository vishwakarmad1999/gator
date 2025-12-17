package main

import (
	"context"
	"fmt"
)

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error retrieving users %w", err)
	}

	for _, user := range users {
		curr := user.Name
		if curr == s.config.CurrentUsername {
			curr += " (current)"
		}
		fmt.Println("*", curr)
	}

	return nil
}
