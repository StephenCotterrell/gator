package main

import (
	"context"
	"fmt"
	"time"

	"github.com/StephenCotterrell/blogaggregator/internal/database"
	"github.com/google/uuid"
)

func handlerCreateFeed(s *state, cmd command) error {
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

	fmt.Printf("%+v\n", createdFeed)
	return nil
}
