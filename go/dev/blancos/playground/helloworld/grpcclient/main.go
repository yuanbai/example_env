// Command grpcclient checks the Java test server with the generated Go client.
package main

import (
	"context"
	"log"
	"os"
	"time"

	"blancos.dev/env/gen/go/playground/helloworld/greeterpb"
	"blancos.dev/env/go/dev/blancos/playground/helloworld"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

func main() {
	// The test server listens only on the loopback interface.
	conn, err := grpc.NewClient(os.Args[1], grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := greeterpb.NewGreeterClient(conn)
	request := &greeterpb.HelloRequest{Name: "世界"}
	reply, err := client.SayHello(ctx, request)
	if err != nil {
		log.Fatal(err)
	}
	want := helloworld.New(request.GetName(), time.Unix(1700000000, 123456789))
	if !proto.Equal(reply, want) {
		log.Fatalf("SayHello returned %v, want %v", reply, want)
	}
}
