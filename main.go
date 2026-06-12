package main

import (
	"Gator/internal/config"
	"Gator/internal/database"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	db, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5432/gator")
	if err != nil {
		log.Fatal("URL does not exist")
	}
	db_queries := database.New(db)

	file, err := config.Read()
	if err != nil {
		fmt.Println("config.Read error")
	}

	configfile := &state{
		cfg: &file,
		db:  db_queries,
	}

	allcommand := commands{
		cmdmap: make(map[string]func(*state, command) error),
	}
	allcommand.register("login", handlerLogin)
	allcommand.register("register", handlerRegister)
	allcommand.register("reset", handlerReset)
	allcommand.register("users", handlerUsers)
	allcommand.register("agg", handlerAgg)
	allcommand.register("addfeed", middlewareLoggedIn(handleraddfeed))
	allcommand.register("feeds", handlerfeeds)
	allcommand.register("follow", middlewareLoggedIn(handlerfollow))
	allcommand.register("unfollow", middlewareLoggedIn(handlerunfollow))
	allcommand.register("following", handlerfollows)
	allcommand.register("browse", handlerbrowse)

	loginname := os.Args
	if len(os.Args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	login := command{
		name: loginname[1],
		args: loginname[2:],
	}
	err = allcommand.run(configfile, login)
	if err != nil {
		log.Fatal(err)
	}
}
