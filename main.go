package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/retrophozeac/gator/internal/config"
	"github.com/retrophozeac/gator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	dbURL := "postgres://gauravmasand:@localhost:5432/gator?sslmode=disable"
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("error opening db")
	}
	defer db.Close()
	dbQueries := database.New(db)
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}
	appState := state{
		cfg: &cfg,
		db:  dbQueries,
	}
	map1 := make(map[string]func(*state, command) error)
	commands := commands{
		commands: map1,
	}
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerGetUsers)
	commands.register("agg", handlerAgg)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerGetFeeds)
	commands.register("follow", middlewareLoggedIn(handlerAddFollowFeed))
	commands.register("following", middlewareLoggedIn(handlerGetFollowFeedForUser))
	commands.register("unfollow", middlewareLoggedIn(handlerDeleteFollowFeed))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))
	args := os.Args
	if len(args) < 2 {
		fmt.Printf("missing arguments")
		os.Exit(1)
	}
	command_name := args[1]
	arguments := args[2:]
	command := command{
		Name:      command_name,
		Arguments: arguments,
	}
	err1 := commands.run(&appState, command)
	if err1 != nil {
		fmt.Println(err1)
		os.Exit(1)
	}
}
