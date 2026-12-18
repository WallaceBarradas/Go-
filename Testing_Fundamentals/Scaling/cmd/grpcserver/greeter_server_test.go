package main

import (
	"net"
	"os"
	"testing"

	"github.com/quii/go-specs-greet/adapters"
	"github.com/quii/go-specs-greet/adapters/grpcserver"
	"github.com/quii/go-specs-greet/specifications"
	"google.golang.org/grpc"
)

func TestGreeterServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	grpcserver.RegisterGreeterServer(server, &grpcserver.GreetServer{})
	go func() {
		if err := server.Serve(listener); err != nil {
			t.Errorf("serve gRPC: %v", err)
		}
	}()
	t.Cleanup(server.Stop)

	driver := grpcserver.Driver{Addr: listener.Addr().String()}
	t.Cleanup(func() {
		if err := driver.Close(); err != nil {
			t.Errorf("close client: %v", err)
		}
	})
	specifications.GreetSpecification(t, &driver)
	specifications.CurseSpecification(t, &driver)
}

func TestGreeterServerDocker(t *testing.T) {
	if testing.Short() || os.Getenv("RUN_DOCKER_TESTS") != "1" {
		t.Skip("set RUN_DOCKER_TESTS=1 to run the Docker integration test")
	}
	adapters.StartDockerServer(t, "50051", "grpcserver")
	driver := grpcserver.Driver{Addr: "localhost:50051"}
	t.Cleanup(func() {
		if err := driver.Close(); err != nil {
			t.Errorf("close client: %v", err)
		}
	})
	specifications.GreetSpecification(t, &driver)
	specifications.CurseSpecification(t, &driver)
}
func TestShort(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
}
