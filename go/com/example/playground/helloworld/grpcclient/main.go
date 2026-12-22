// Command grpcclient checks the Java test server with the generated Go client.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"example.com/env/gen/go/playground/helloworld/greeterpb"
	"example.com/env/gen/go/playground/helloworld/greetingpb"
	"example.com/env/go/com/example/playground/helloworld"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

func main() {
	if err := run(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func run(address string) error {
	// The test server listens only on the loopback interface.
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := greeterpb.NewGreeterClient(conn)
	request := &greeterpb.HelloRequest{Name: "世界"}
	reply, err := client.SayHello(ctx, request)
	if err != nil {
		return fmt.Errorf("SayHello: %w", err)
	}
	want := expected(request)
	if !proto.Equal(reply, want) {
		return fmt.Errorf("SayHello returned %v, want %v", reply, want)
	}

	input := []*greeterpb.HelloRequest{request, {Name: "Go 🌏"}, request, {Name: "Zoë"}}
	if err := checkStreams(ctx, client, input); err != nil {
		return err
	}
	if err := checkStreams(ctx, client, nil); err != nil {
		return fmt.Errorf("empty stream: %w", err)
	}
	return nil
}

func expected(request *greeterpb.HelloRequest) *greetingpb.Greeting {
	return helloworld.New(request.GetName(), time.Unix(1700000000, 123456789))
}

func checkStreams(
	ctx context.Context, client greeterpb.GreeterClient, input []*greeterpb.HelloRequest,
) error {
	want := &greeterpb.GreetingBatch{}
	for _, request := range input {
		want.Greetings = append(want.Greetings, expected(request))
	}

	list, err := client.ListGreetings(ctx, &greeterpb.HelloBatch{Requests: input})
	if err != nil {
		return fmt.Errorf("ListGreetings: %w", err)
	}
	for i, greeting := range want.Greetings {
		if err := checkReply(list, greeting); err != nil {
			return fmt.Errorf("ListGreetings reply %d: %w", i, err)
		}
	}
	if extra, err := list.Recv(); err != io.EOF {
		return fmt.Errorf("ListGreetings expected EOF, got %v, %v", extra, err)
	}

	collect, err := client.CollectGreetings(ctx)
	if err != nil {
		return fmt.Errorf("CollectGreetings: %w", err)
	}
	for i, request := range input {
		if err := collect.Send(request); err != nil {
			return fmt.Errorf("CollectGreetings send %d: %w", i, err)
		}
	}
	batch, err := collect.CloseAndRecv()
	if err != nil {
		return fmt.Errorf("CollectGreetings close: %w", err)
	}
	if !proto.Equal(batch, want) {
		return fmt.Errorf("CollectGreetings returned %v, want %v", batch, want)
	}

	exchange, err := client.ExchangeGreetings(ctx)
	if err != nil {
		return fmt.Errorf("ExchangeGreetings: %w", err)
	}
	for i, request := range input {
		if err := exchange.Send(request); err != nil {
			return fmt.Errorf("ExchangeGreetings send %d: %w", i, err)
		}
		// Require each reply while the request stream is still open.
		if err := checkReply(exchange, want.Greetings[i]); err != nil {
			return fmt.Errorf("ExchangeGreetings reply %d: %w", i, err)
		}
	}
	if err := exchange.CloseSend(); err != nil {
		return fmt.Errorf("ExchangeGreetings close: %w", err)
	}
	if extra, err := exchange.Recv(); err != io.EOF {
		return fmt.Errorf("ExchangeGreetings expected EOF, got %v, %v", extra, err)
	}
	return nil
}

func checkReply(
	stream grpc.ServerStreamingClient[greetingpb.Greeting], want *greetingpb.Greeting,
) error {
	got, err := stream.Recv()
	if err != nil {
		return err
	}
	if !proto.Equal(got, want) {
		return fmt.Errorf("got %v, want %v", got, want)
	}
	return nil
}
