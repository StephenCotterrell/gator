package main

import (
	"context"
	"fmt"
)

func handlerAggregate(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("agg handler does not take any arguments")
	}

	// feeds, err := s.db.GetFeeds(context.Background())
	// if err != nil {
	// return err
	// }

	// for _, feeddata := range feeds {
	// fmt.Printf("%+v\n", feeddata.Url)
	// feed, err := fetchFeed(s, context.Background(), feeddata.Url)
	// if err != nil {
	// return err
	// }
	// fmt.Printf("%+v\n", feed)
	// }

	feed, err := fetchFeed(s, context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("%+v\n", feed)

	return nil
}
