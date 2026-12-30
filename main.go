package main

import (
	"github.com/mjpick86/gator/internal/config"
	"log"
	"fmt"
	"os"
	"database/sql"
	"github.com/mjpick86/gator/internal/database"
)

import _ "github.com/lib/pq"

type state struct {
	config *config.Config
	db *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	s := state {
		config: &cfg,
	}

	db, err := sql.Open("postgres",cfg.DBURL)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	s.db = database.New(db)


	cmds := commands {
		commandMap: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", handlerAddFeed)
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", handlerFollow)
	cmds.register("following", handlerFollowing)

	args := os.Args
	if len(args) < 2 {
		fmt.Printf("at least 2 arguments expected, got %d\n", len(args))
		os.Exit(1)
		return
	}
	cmd := command {
		name: args[1],
		args: args[2:],
	}
	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}