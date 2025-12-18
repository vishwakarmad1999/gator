package main

import (
	"context"
	"fmt"
)

func handlerFollowing(s *state, cmd command) error {
	currentUser, err := s.db.GetUserByName(context.Background(), s.config.CurrentUsername)
	if err != nil {
		return fmt.Errorf("error fetching current user %w", err)
	}

	records, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	if err != nil {
		return fmt.Errorf("error fetching current user's feed follows %w", err)
	}

	for _, record := range records {
		fmt.Println(record.FeedName)
	}

	return nil
}
