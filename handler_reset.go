package main

import (
	"context"
	"fmt"
)

func handlerDeleteUsers(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("delete handler does not take any arguments")
	}

	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("delete handler unsuccessful")
	}

	return nil
}
