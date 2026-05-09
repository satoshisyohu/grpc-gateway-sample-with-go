package main

import (
	"context"
	"net"
	"net/http"

	pb "grpc_gateway/pb/hello"
	"grpc_gateway/server"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

const (
	grpcAddr = ":50051"
	httpAddr = ":8080"
)

func run(logger *zap.Logger) error {
	grpcServer := grpc.NewServer()
	pb.RegisterHelloServiceServer(grpcServer, server.NewHelloServer(logger))
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return err
	}

	logger.Info("gRPC server listening", zap.String("addr", grpcAddr))
	go grpcServer.Serve(lis)

	conn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}

	mux := runtime.NewServeMux()
	if err := pb.RegisterHelloServiceHandler(context.Background(), mux, conn); err != nil {
		return err
	}

	logger.Info("HTTP gateway listening", zap.String("addr", httpAddr))
	return http.ListenAndServe(httpAddr, mux)
}

func main() {
	logger := zap.NewExample()
	defer logger.Sync()

	if err := run(logger); err != nil {
		logger.Fatal("server error", zap.Error(err))
	}
}
