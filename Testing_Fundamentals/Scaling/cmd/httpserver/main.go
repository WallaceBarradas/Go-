package main

import (
	"log"
	"net/http"

	"github.com/quii/go-specs-greet/adapters/httpserver"
)

func main() {
	handler := http.HandlerFunc(httpserver.Handler)
	log.Fatal(http.ListenAndServe(":8080", handler))
}
