package main_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	pb "grpc_gateway/pb/hello"
	"grpc_gateway/server"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func startServers(t *testing.T, logger *zap.Logger) (grpcAddr, httpAddr string) {
	t.Helper()

	grpcLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	grpcAddr = grpcLis.Addr().String()

	grpcServer := grpc.NewServer()
	pb.RegisterHelloServiceServer(grpcServer, server.NewHelloServer(logger))
	go grpcServer.Serve(grpcLis)
	t.Cleanup(grpcServer.GracefulStop)

	conn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}

	mux := runtime.NewServeMux()
	if err := pb.RegisterHelloServiceHandler(context.Background(), mux, conn); err != nil {
		t.Fatal(err)
	}

	httpLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	httpAddr = httpLis.Addr().String()

	httpServer := &http.Server{Handler: mux}
	go httpServer.Serve(httpLis)
	t.Cleanup(func() { httpServer.Close() })

	time.Sleep(50 * time.Millisecond)
	return grpcAddr, httpAddr
}

func TestSayHello_HTTP(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	logger := zap.New(core)

	_, httpAddr := startServers(t, logger)

	resp, err := http.Get(fmt.Sprintf("http://%s/v1/hello/World", httpAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("want 200, got %d", resp.StatusCode)
	}

	entries := logs.FilterMessage("SayHello called").All()
	if len(entries) == 0 {
		t.Fatal("expected log entry not found")
	}
	if got := entries[0].ContextMap()["name"]; got != "World" {
		t.Errorf("want name=World, got %s", got)
	}
}

func TestSayHello_EmptyName_HTTP(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	logger := zap.New(core)

	_, httpAddr := startServers(t, logger)

	resp, err := http.Get(fmt.Sprintf("http://%s/v1/hello/", httpAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		t.Error("want non-200 status for empty name")
	}

	if logs.FilterMessage("SayHello called").Len() != 0 {
		t.Error("expected no log for invalid request")
	}
}
