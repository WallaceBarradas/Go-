package specifications

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

type Greeter interface {
	Greet(name string) (string, error)
}

func GreetSpecification(t testing.TB, greeter Greeter) {
	for _, name := range []string{"world", "Ada"} {
		got, err := greeter.Greet(name)
		if err != nil {
			t.Fatalf("greet %q: %v", name, err)
		}
		want := "Hello, " + name
		if got != want {
			t.Errorf("greet %q: got %q, want %q", name, got, want)
		}
	}
}

type MeanGreeter interface {
	Curse(name string) (string, error)
}

func CurseSpecification(t *testing.T, meany MeanGreeter) {
	got, err := meany.Curse("Chris")
	assert.NoError(t, err)
	assert.Equal(t, got, "Go to hell, Chris!")
}
