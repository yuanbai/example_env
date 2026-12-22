// Command reply validates Java's binary greeting and sends an independent Go response.
package main

import (
	"io"
	"log"
	"os"
	"time"

	"example.com/env/gen/go/playground/helloworld/greetingpb"
	"example.com/env/go/com/example/playground/helloworld"
	"google.golang.org/protobuf/proto"
)

func main() {
	wire, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	var request greetingpb.Greeting
	if err := proto.Unmarshal(wire, &request); err != nil {
		log.Fatal(err)
	}
	want := helloworld.New("Go 🌏", time.Unix(1700000000, 123456789))
	if !proto.Equal(&request, want) {
		log.Fatalf("unexpected greeting from Java: %v", &request)
	}

	reply := helloworld.New("Java 🌍", time.Unix(1700000001, 987654321))
	response, err := proto.Marshal(reply)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := os.Stdout.Write(response); err != nil {
		log.Fatal(err)
	}
}
