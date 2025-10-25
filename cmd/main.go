package main

import (
	"log"
	"net/http"

	"Morse-Conventer/internal/server"
)

func main() {
	logger := log.Logger{}

	srv := server.NewServer(&logger)

	err := http.ListenAndServe(srv.HTTPServer.Addr, srv.HTTPServer.Handler)
	if err != nil {
		srv.Logger.Fatal(err)
	}
}
