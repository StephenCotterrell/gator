package main

import (
	"context"
	"fmt"
	"time"

	"github.com/StephenCotterrell/blogaggregator/internal/database"
	"github.com/google/uuid"
)

func handlerFeedFollow(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("feed follow handler takes a single argument")
	}
	url := cmd.arguments[0]

	feeds, err := s.db.GetFeedsByURL(context.Background(), url)
	if err != nil {
		return err
	}

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		feedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			UserID:    user.ID,
			FeedID:    feed.ID,
		})
		if err != nil {
			return err
		}
		printFeedFollow(feedFollow)
	}

	return nil
}

func handlerGetFollowing(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("get following handler takes a single argument")
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Printf("ID: 			%s\n", feed.ID)
		fmt.Printf("CreatedAt: 			%s\n", feed.CreatedAt)
		fmt.Printf("UpdatedAt: 			%s\n", feed.UpdatedAt)
		fmt.Printf("UserID: 			%s\n", feed.UserID)
		fmt.Printf("FeedID: 			%s\n", feed.FeedID)
		fmt.Printf("FeedName: 			%s\n", feed.FeedName)
		fmt.Printf("UserName: 			%s\n", feed.UserName)
	}

	return nil
}
