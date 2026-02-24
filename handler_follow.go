package main

import (
	"context"
	"fmt"
	"time"

	"github.com/StephenCotterrell/blogaggregator/internal/database"
	"github.com/google/uuid"
)

func handlerFeedFollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("feed follow handler takes a single argument")
	}
	url := cmd.arguments[0]

	feeds, err := s.db.GetFeedsByURL(context.Background(), url)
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

func handlerGetFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("get following handler takes a single argument")
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		printGetFeedFollows(feed)
	}

	return nil
}

func handlerFeedUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("feed unfollow takes two arguments")
	}

	feedURL := cmd.arguments[0]
	feeds, err := s.db.GetFeedsByURL(context.Background(), feedURL)
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		err := s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
			UserID: user.ID,
			FeedID: feed.ID,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func printGetFeedFollows(feedFollows database.GetFeedFollowsForUserRow) {
	fmt.Printf("ID:			%s\n", feedFollows.ID)
	fmt.Printf("CreatedAt:		%s\n", feedFollows.CreatedAt)
	fmt.Printf("UpdatedAt:		%s\n", feedFollows.UpdatedAt)
	fmt.Printf("UserID:			%s\n", feedFollows.UserID)
	fmt.Printf("FeedID:			%s\n", feedFollows.FeedID)
	fmt.Printf("FeedName:		%s\n", feedFollows.FeedName)
	fmt.Printf("UserName:		%s\n", feedFollows.UserName)
}
