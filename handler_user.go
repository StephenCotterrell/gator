package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/StephenCotterrell/blogaggregator/internal/database"
	"github.com/google/uuid"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("register handler requires arguments")
	}

	if len(cmd.arguments) > 1 {
		return fmt.Errorf("register handler takes only a single argument")
	}

	name := cmd.arguments[0]
	newUser, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
	})
	if err != nil {
		return fmt.Errorf("error user already exists: %w", err)
	}

	fmt.Printf("user was registered:\nID: %v\nCreatedAt: %v\nUpdatedAt: %v\nName: %s\n", newUser.ID, newUser.CreatedAt, newUser.UpdatedAt, newUser.Name)

	if err := s.cfg.SetUser(name); err != nil {
		return fmt.Errorf("there was an error setting the user: %w", err)
	}

	fmt.Printf("user has been set to %s", cmd.arguments[0])
	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("get users handler does not take any arguments")
	}

	Users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("get users unsuccessful: %w", err)
	}

	for _, user := range Users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("login handler requires arguments")
	}

	if len(cmd.arguments) > 1 {
		return fmt.Errorf("register handler takes only a single argument")
	}

	name := cmd.arguments[0]
	_, err := s.db.GetUser(context.Background(), name)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("user is not registered")
		}
		return fmt.Errorf("error checking if user is registered: %w", err)
	}

	if err := s.cfg.SetUser(cmd.arguments[0]); err != nil {
		return fmt.Errorf("there was an error setting the user: %w", err)
	}

	fmt.Printf("user has been set to %s", cmd.arguments[0])
	return nil
}
