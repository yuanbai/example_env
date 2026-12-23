package grpc_test

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"example.com/env/gen/go/playground/helloworld/greeterpb"
	"example.com/env/gen/go/playground/helloworld/greetingpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type greeter struct {
	greeterpb.UnimplementedGreeterServer
}

func greet(req *greeterpb.HelloRequest) *greetingpb.Greeting {
	return &greetingpb.Greeting{Message: "Hello, " + req.GetName()}
}

func (greeter) SayHello(_ context.Context, req *greeterpb.HelloRequest) (*greetingpb.Greeting, error) {
	return greet(req), nil
}

func (greeter) ListGreetings(batch *greeterpb.HelloBatch, stream grpc.ServerStreamingServer[greetingpb.Greeting]) error {
	for _, req := range batch.GetRequests() {
		if err := stream.Send(greet(req)); err != nil {
			return err
		}
	}
	return nil
}

func (greeter) CollectGreetings(stream grpc.ClientStreamingServer[greeterpb.HelloRequest, greeterpb.GreetingBatch]) error {
	var batch greeterpb.GreetingBatch
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&batch)
		}
		if err != nil {
			return err
		}
		batch.Greetings = append(batch.Greetings, greet(req))
	}
}

func (greeter) ExchangeGreetings(stream grpc.BidiStreamingServer[greeterpb.HelloRequest, greetingpb.Greeting]) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := stream.Send(greet(req)); err != nil {
			return err
		}
	}
}

func TestGreeter(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	greeterpb.RegisterGreeterServer(server, greeter{})
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient(listener.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	client := greeterpb.NewGreeterClient(conn)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	requests := []*greeterpb.HelloRequest{{Name: "Ada"}, {Name: "世界"}, {Name: "Ada"}}
	check := func(t *testing.T, i int, got *greetingpb.Greeting, err error) {
		t.Helper()
		want := "Hello, " + requests[i].GetName()
		if err != nil || got.GetMessage() != want {
			t.Fatalf("response %d: got %v, %v, want %q", i, got, err, want)
		}
	}
	t.Run("unary", func(t *testing.T) {
		got, err := client.SayHello(ctx, requests[0])
		check(t, 0, got, err)
	})
	t.Run("serverStreaming", func(t *testing.T) {
		stream, err := client.ListGreetings(ctx, &greeterpb.HelloBatch{Requests: requests})
		if err != nil {
			t.Fatal(err)
		}
		for i := range requests {
			got, err := stream.Recv()
			check(t, i, got, err)
		}
		if _, err := stream.Recv(); err != io.EOF {
			t.Fatalf("want end of stream, got %v", err)
		}
	})
	t.Run("clientStreaming", func(t *testing.T) {
		stream, err := client.CollectGreetings(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, req := range requests {
			if err := stream.Send(req); err != nil {
				t.Fatal(err)
			}
		}
		batch, err := stream.CloseAndRecv()
		if err != nil {
			t.Fatal(err)
		}
		if len(batch.GetGreetings()) != len(requests) {
			t.Fatalf("unexpected batch: %v", batch)
		}
		for i, got := range batch.GetGreetings() {
			check(t, i, got, nil)
		}
	})
	t.Run("bidirectionalStreaming", func(t *testing.T) {
		stream, err := client.ExchangeGreetings(ctx)
		if err != nil {
			t.Fatal(err)
		}
		// Receiving before the next send proves the server replies incrementally.
		for i, req := range requests {
			if err := stream.Send(req); err != nil {
				t.Fatal(err)
			}
			got, err := stream.Recv()
			check(t, i, got, err)
		}
		if err := stream.CloseSend(); err != nil {
			t.Fatal(err)
		}
		if _, err := stream.Recv(); err != io.EOF {
			t.Fatalf("want end of stream, got %v", err)
		}
	})
}
