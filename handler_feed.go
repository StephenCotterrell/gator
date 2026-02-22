package main

import (
	"context"
	"fmt"
	"time"

	"github.com/StephenCotterrell/blogaggregator/internal/database"
	"github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.arguments) != 2 {
		return fmt.Errorf("create feed handler takes two arguments")
	}

	currentUserName := s.cfg.CurrentUserName
	user, err := s.db.GetUser(context.Background(), currentUserName)
	if err != nil {
		return err
	}

	name := cmd.arguments[0]
	url := cmd.arguments[1]

	createdFeed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

	// fmt.Printf("%+v\n", createdFeed)
	printFeed(createdFeed)
	return nil
}

func printFeed(feed database.Feed) {
	fmt.Printf("* ID:			%s\n", feed.ID)
	fmt.Printf("* CreatedAt:			%s\n", feed.CreatedAt)
	fmt.Printf("* UpdatedAt:			%s\n", feed.UpdatedAt)
	fmt.Printf("* Name: 			%s\n", feed.Name)
	fmt.Printf("* URL:			%s\n", feed.Url)
	fmt.Printf("* UserID %s\n", feed.UserID)
}
