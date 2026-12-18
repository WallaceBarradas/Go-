package main

import (
	"log"
	"net"

	"github.com/quii/go-specs-greet/adapters/grpcserver"
	"google.golang.org/grpc"
)

func main() {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	grpcserver.RegisterGreeterServer(server, &grpcserver.GreetServer{})
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
