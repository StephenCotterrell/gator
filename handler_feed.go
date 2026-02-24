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

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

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

	printFeedFollow(feedFollow, feed, user)
	return nil
}

func printFeed(feed database.Feed, user database.User) {
	fmt.Printf("* ID:				%s\n", feed.ID)
	fmt.Printf("* CreatedAt:			%s\n", feed.CreatedAt)
	fmt.Printf("* UpdatedAt:			%s\n", feed.UpdatedAt)
	fmt.Printf("* Name: 			%s\n", feed.Name)
	fmt.Printf("* URL:				%s\n", feed.Url)
	fmt.Printf("* User Name:			%s\n", user.Name)
}

func printFeedFollow(feedFollow database.CreateFeedFollowRow, feed database.Feed, user database.User) {
	fmt.Printf("* ID:				%s\n", feedFollow.ID)
	fmt.Printf("* CreatedAt:			%s\n", feedFollow.CreatedAt)
	fmt.Printf("* UpdatedAt:			%s\n", feedFollow.UpdatedAt)
	fmt.Printf("* UserID:			%s\n", feedFollow.UserID)
	fmt.Printf("* FeedID: 			%s\n", feedFollow.FeedID)
	fmt.Printf("* Feed Name:			%s\n", feedFollow.FeedName)
	fmt.Printf("* User Name:			%s\n", feedFollow.UserName)
}

func handlerListFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	if len(cmd.arguments) != 0 {
		return fmt.Errorf("handler get feeds takes no arguments")
	}

	fmt.Printf("Found %d feeds:\n", len(feeds))

	for _, feed := range feeds {
		user, err := s.db.GetUserByUserID(context.Background(), feed.UserID)
		if err != nil {
			return fmt.Errorf("couldn't get user: %w", err)
		}
		printFeed(feed, user)
		fmt.Println("==============================================================================")
	}

	return nil
}
