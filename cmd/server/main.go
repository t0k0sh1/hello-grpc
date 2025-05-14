package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	pb "github.com/t0k0sh1/hello-grpc/gen/proto"
	hello "github.com/t0k0sh1/hello-grpc/internal/service/hello"
	"google.golang.org/grpc/reflection"
)

func main() {
	addr := ":50051"
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Printf("gRPC server listening at %s", addr)

	grpcServer := grpc.NewServer()

	pb.RegisterHelloServiceServer(grpcServer, hello.NewService())

	reflection.Register(grpcServer)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
