package helloworld

import (
	"context"
	"net"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	"blancos.dev/env/gen/go/playground/helloworld/greeterpb"
	"blancos.dev/env/gen/go/playground/helloworld/greetingpb"
	"google.golang.org/grpc"
)

type greeterServer struct {
	greeterpb.UnimplementedGreeterServer
}

func (greeterServer) SayHello(_ context.Context, req *greeterpb.HelloRequest) (*greetingpb.Greeting, error) {
	return New(req.GetName(), time.Unix(1700000000, 123456789)), nil
}

func TestJavaClientCallsGoServer(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	greeterpb.RegisterGreeterServer(server, greeterServer{})
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	defer func() {
		server.Stop()
		if err := <-done; err != nil {
			t.Errorf("Go gRPC server failed: %v", err)
		}
	}()

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	client := exec.CommandContext(ctx, os.Getenv("GRPC_JAVA_CLIENT"), port)
	output, err := client.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("Java gRPC client timed out: %s", output)
	}
	if err != nil {
		t.Fatalf("Java gRPC client failed: %v\n%s", err, output)
	}
}
