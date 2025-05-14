package hello_test

import (
	"context"
	"testing"

	pb "github.com/t0k0sh1/hello-grpc/gen/proto"
	service "github.com/t0k0sh1/hello-grpc/internal/service/hello"
)

func TestSayHello(t *testing.T) {
	// Arrange
	s := service.NewService()
	req := &pb.HelloRequest{Name: "Taro"}

	// Act
	resp, err := s.SayHello(context.Background(), req)
	// Assert
	if err != nil {
		t.Fatalf("SayHello returned an error: %v", err)
	}

	expected := "Hello, Taro!"
	if resp.GetMessage() != expected {
		t.Errorf("unexpected response: got %q, want %q", resp.GetMessage(), expected)
	}
}
