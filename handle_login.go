package main

import "fmt"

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
