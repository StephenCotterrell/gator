package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/StephenCotterrell/blogaggregator/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func handlerAggregate(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("handler agg takes a single argument")
	}

	timeBetweenReqs, err := time.ParseDuration(cmd.arguments[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %s", cmd.arguments[0])

	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		fmt.Println("error getting the next feed", err)
		return
	}
	log.Println("Found a feed to fetch!")
	scrapeFeed(s, feed)
}

func scrapeFeed(s *state, feed database.Feed) {
	_, err := s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		log.Printf("Couldn't mark feed %s as fetched: %v", feed.Name, err)
	}

	feedData, err := fetchFeed(s, context.Background(), feed.Url)
	if err != nil {
		log.Printf("Couldn't collect feed %s: %v", feed.Name, err)
		return
	}

	for _, item := range feedData.Channel.Item {
		fmt.Printf("Found post: %s\n", item.Title)
		_, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: parseTimeHelper(item.PubDate),
			FeedID:      feed.ID,
		})
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			break
		}
		if err != nil {
			log.Printf("error creating post: %v", err)
		}
	}
	log.Printf("Feed %s collected, %v posts found", feed.Name, len(feedData.Channel.Item))
}

func parseTimeHelper(dateStr string) time.Time {
	layouts := []string{time.RFC822, time.RFC822Z, time.RFC1123, time.RFC1123Z}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return t.UTC()
		}
	}
	return time.Now().UTC()
}
