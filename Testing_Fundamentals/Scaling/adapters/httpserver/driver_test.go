package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDriverGreet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(Handler))
	t.Cleanup(server.Close)

	got, err := (Driver{BaseURL: server.URL, Client: server.Client()}).Greet("Ada & Bob")
	if err != nil {
		t.Fatal(err)
	}
	if want := "Hello, Ada & Bob"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDriverGreetReportsHTTPFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	t.Cleanup(server.Close)

	_, err := (Driver{BaseURL: server.URL, Client: server.Client()}).Greet("Ada")
	if err == nil {
		t.Fatal("expected an error for an unsuccessful HTTP response")
	}
}
