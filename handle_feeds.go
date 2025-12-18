package main

import (
	"context"
	"fmt"
)

func handlerFeeds(s *state, cmd command) error {
	rows, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error fetching feeds %w", err)
	}

	for _, row := range rows {
		fmt.Println(row.Name, row.Url.String, row.Username)
	}

	return nil
}
