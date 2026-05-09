package server

import (
	"context"
	"fmt"

	pb "grpc_gateway/pb/hello"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type HelloServer struct {
	pb.UnimplementedHelloServiceServer
	logger *zap.Logger
}

func NewHelloServer(logger *zap.Logger) *HelloServer {
	return &HelloServer{logger: logger}
}

func (s *HelloServer) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	s.logger.Info("SayHello called", zap.String("name", req.GetName()))

	return &pb.HelloResponse{
		Message: fmt.Sprintf("Hello, %s!", req.GetName()),
	}, nil
}
