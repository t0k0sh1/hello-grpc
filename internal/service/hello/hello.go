package hello

import (
	"context"
	"fmt"

	pb "github.com/t0k0sh1/hello-grpc/gen/proto"
)

type Service struct {
	pb.UnimplementedHelloServiceServer
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	message := fmt.Sprintf("Hello, %s!", req.GetName())
	return &pb.HelloResponse{
		Message: message,
	}, nil
}
