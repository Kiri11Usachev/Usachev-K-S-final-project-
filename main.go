package main

import (
	"log"
	"os"

	"go_final_project/pkg/api"
	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
)

const defaultDBFile = "scheduler.db"

func main() {
	dbfile := os.Getenv("TODO_DBFILE")
	if dbfile == "" {
		dbfile = defaultDBFile
	}

	if err := db.Init(dbfile); err != nil {
		log.Printf("database init error: %v", err)
		return
	}

	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("database close error: %v", err)
		}
	}()

	api.SetPassword(os.Getenv("TODO_PASSWORD"))

	if err := server.Run(); err != nil {
		log.Printf("server error: %v", err)
		return
	}
}
