package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vishwakarmad1999/gator/internal/database"
)

func handlerAddfeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("addfeed expects 2 arguments")
	}

	currentUser, err := s.db.GetUserByName(context.Background(), s.config.CurrentUsername)
	if err != nil {
		return fmt.Errorf("error fetching user %w", err)
	}

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       sql.NullString{String: cmd.args[1], Valid: true},
		UserID:    uuid.NullUUID{UUID: currentUser.ID, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("error creating feed %w", err)
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedID:    uuid.NullUUID{UUID: feed.ID, Valid: true},
		UserID:    uuid.NullUUID{UUID: currentUser.ID, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow record for current user %w", err)
	}

	fmt.Println(feed)

	return nil
}
