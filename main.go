package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/StephenCotterrell/blogaggregator/internal/config"
	"github.com/StephenCotterrell/blogaggregator/internal/database"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("error reading file: %s", err)
		return
	}

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		fmt.Printf("error connecting to the database: %s", err)
	}
	dbQueries := database.New(db)

	s := state{cfg: &cfg, db: dbQueries, client: &http.Client{Timeout: 10 * time.Second}}
	cmds := commands{
		commands: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerDeleteUsers)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAggregate)

	arguments := os.Args

	if len(arguments) < 2 {
		fmt.Printf("at least two arguments are required\n")
		os.Exit(1)
	}

	command := command{
		name:      arguments[1],
		arguments: arguments[2:],
	}

	err = cmds.run(&s, command)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to run command: %v\n", err)
		os.Exit(1)
	}
}

type state struct {
	db     *database.Queries
	cfg    *config.Config
	client *http.Client
}

type command struct {
	name      string
	arguments []string
}

type commands struct {
	commands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	handler, exists := c.commands[cmd.name]
	if !exists {
		return fmt.Errorf("the command does not exist")
	}
	return handler(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	if c.commands == nil {
		c.commands = make(map[string]func(*state, command) error)
	}

	if name == "" || f == nil {
		fmt.Printf("invalid command registration")
	}

	if _, exists := c.commands[name]; exists {
		fmt.Printf("command already registered: %s", name)
	}
	c.commands[name] = f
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
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	})
	if err != nil {
		return fmt.Errorf("error user already exists: %w", err)
	}

	fmt.Printf("user was registered:\n ID: %v\nCreatedAt: %v\nUpdatedAt: %v\nName: %s\n", newUser.ID, newUser.CreatedAt, newUser.UpdatedAt, newUser.Name)

	if err := s.cfg.SetUser(name); err != nil {
		return fmt.Errorf("there was an error setting the user: %w", err)
	}

	fmt.Printf("user has been set to %s", cmd.arguments[0])
	return nil
}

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

func fetchFeed(s *state, ctx context.Context, feedURL string) (feed *RSSFeed, err error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "gator")

	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := res.Body.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s: %s", res.Status, string(body))
	}

	var parsedFeed RSSFeed

	if err := xml.Unmarshal(body, &parsedFeed); err != nil {
		return nil, err
	}

	parsedFeed.Channel.Title = html.UnescapeString(parsedFeed.Channel.Title)
	parsedFeed.Channel.Description = html.UnescapeString(parsedFeed.Channel.Description)
	for i := range parsedFeed.Channel.Item {
		parsedFeed.Channel.Item[i].Title = html.UnescapeString(parsedFeed.Channel.Item[i].Title)
		parsedFeed.Channel.Item[i].Description = html.UnescapeString(parsedFeed.Channel.Item[i].Description)
	}
	return &parsedFeed, nil
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}
