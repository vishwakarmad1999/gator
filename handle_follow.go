package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vishwakarmad1999/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("follow expects a url argument")
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), sql.NullString{Valid: true, String: cmd.args[0]})
	if err != nil {
		return fmt.Errorf("error fetching feed %w", err)
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    uuid.NullUUID{UUID: feed.ID, Valid: true},
		UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("error creating a feed follow record %w", err)
	}

	fmt.Printf("%v -> %v\n", user.Name, feed.Name)

	return nil
}
