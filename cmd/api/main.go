package main

import (
	"fmt"
	"log"
	"net/http"
)

const port = 8080

type application struct {
	Domain string
}

func main() {
	var app application
	app.Domain = "example.com"

	log.Println("Starting application on Port", port)

	// Register your handler
	http.HandleFunc("/", app.Hello)

	// Start the web server
	err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
	if err != nil {
		log.Fatal(err)
	}
}
