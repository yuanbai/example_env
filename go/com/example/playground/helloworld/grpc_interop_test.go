package helloworld

import (
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	"example.com/env/gen/go/playground/helloworld/greeterpb"
	"example.com/env/gen/go/playground/helloworld/greetingpb"
	"google.golang.org/grpc"
)

type greeterServer struct {
	greeterpb.UnimplementedGreeterServer
}

func greetingFor(req *greeterpb.HelloRequest) *greetingpb.Greeting {
	return New(req.GetName(), time.Unix(1700000000, 123456789))
}

func (greeterServer) SayHello(
	_ context.Context, req *greeterpb.HelloRequest,
) (*greetingpb.Greeting, error) {
	return greetingFor(req), nil
}

func (greeterServer) ListGreetings(
	batch *greeterpb.HelloBatch, stream grpc.ServerStreamingServer[greetingpb.Greeting],
) error {
	for _, req := range batch.GetRequests() {
		if err := stream.Send(greetingFor(req)); err != nil {
			return err
		}
	}
	return nil
}

func (greeterServer) CollectGreetings(
	stream grpc.ClientStreamingServer[greeterpb.HelloRequest, greeterpb.GreetingBatch],
) error {
	batch := &greeterpb.GreetingBatch{}
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(batch)
		}
		if err != nil {
			return err
		}
		batch.Greetings = append(batch.Greetings, greetingFor(req))
	}
}

func (greeterServer) ExchangeGreetings(
	stream grpc.BidiStreamingServer[greeterpb.HelloRequest, greetingpb.Greeting],
) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := stream.Send(greetingFor(req)); err != nil {
			return err
		}
	}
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
