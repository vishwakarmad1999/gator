package main

import (
	"context"
	"fmt"
)

func handlerDelete(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error deleting users %w", err)
	}

	fmt.Println("users deleted successfully")

	return nil
}
