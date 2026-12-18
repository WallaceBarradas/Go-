package main_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quii/go-specs-greet/adapters/httpserver"
	"github.com/quii/go-specs-greet/specifications"
)

func TestGreeterServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(httpserver.Handler))
	t.Cleanup(server.Close)
	driver := httpserver.Driver{BaseURL: server.URL, Client: server.Client()}
	specifications.GreetSpecification(t, driver)
}

func TestShort(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
}
