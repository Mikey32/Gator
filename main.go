package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"

	"github.com/Mikey32/GatorProject/internal/config"
	"github.com/Mikey32/GatorProject/internal/database"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println("Error Reading Config")
	}

	db, err := sql.Open("postgres", cfg.DbURL)

	dbQueries := database.New(db)

	programState := &state{
		db:  dbQueries,
		cfg: &cfg,
	}

	cmds := commands{
		cmds: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", register)
	cmds.register("reset", reset)
	cmds.register("users", users)
	cmds.register("agg", agg)
	cmds.register("addfeed", middlewareLoggedIn(addFeed))
	cmds.register("feeds", feeds)
	cmds.register("follow", middlewareLoggedIn(follow))
	cmds.register("following", middlewareLoggedIn(following))
	cmds.register("unfollow", middlewareLoggedIn(unFollow))
	cmds.register("browse", middlewareLoggedIn(browse))

	if len(os.Args) < 2 {
		fmt.Println("Error: Not enough arguments")
		os.Exit(1)
	}

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]

	cmd := command{
		Name: cmdName,
		Args: cmdArgs,
	}

	err = cmds.run(programState, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
