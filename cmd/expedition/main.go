package main

import (
	"github.com/example/field-expedition-coordinator/internal/app"
	"github.com/example/field-expedition-coordinator/internal/httpapi"
	"log"
	"net/http"
	"os"
)

func main() {
	address := os.Getenv("EXPEDITION_ADDR")
	if address == "" {
		address = ":8080"
	}
	server := httpapi.New(app.New())
	log.Printf("field expedition coordinator listening on %s", address)
	log.Fatal(http.ListenAndServe(address, server.Routes()))
}
