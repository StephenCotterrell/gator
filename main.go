package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/StephenCotterrell/blogaggregator/internal/config"
	"github.com/StephenCotterrell/blogaggregator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	db     *database.Queries
	cfg    *config.Config
	client *http.Client
}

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
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerListFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFeedFollow))
	cmds.register("following", middlewareLoggedIn(handlerGetFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerFeedUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowsePosts))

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
