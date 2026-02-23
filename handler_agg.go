package main

import (
	"context"
	"fmt"
)

func handlerAggregate(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("agg handler does not take any arguments")
	}

	feed, err := fetchFeed(s, context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("%+v\n", feed)

	return nil
}
