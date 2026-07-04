package server

import (
	"fmt"
	"net/http"
	"os"

	"go_final_project/pkg/api"
)

const defaultPort = "7540"

func Run() error {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	api.Init()

	webDir := "./web"

	fileServer := http.FileServer(http.Dir(webDir))
	http.Handle("/", fileServer)

	addr := ":" + port

	fmt.Printf("Server started at http://localhost:%s\n", port)

	return http.ListenAndServe(addr, nil)
}
