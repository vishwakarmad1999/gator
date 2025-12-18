package main

import (
	"context"
	"fmt"

	"github.com/vishwakarmad1999/gator/internal/database"
)

func handlerFollowing(s *state, cmd command, user database.User) error {
	records, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("error fetching current user's feed follows %w", err)
	}

	for _, record := range records {
		fmt.Println(record.FeedName)
	}

	return nil
}
