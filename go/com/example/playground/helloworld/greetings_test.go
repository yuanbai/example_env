package helloworld

import (
	"testing"
	"time"

	"example.com/env/gen/go/playground/helloworld/greetingpb"
	"google.golang.org/protobuf/proto"
)

func TestGreeting(t *testing.T) {
	sentAt := time.Unix(1700000000, 123456789)
	wire, err := proto.Marshal(New("世界", sentAt))
	if err != nil {
		t.Fatal(err)
	}
	var decoded greetingpb.Greeting
	if err := proto.Unmarshal(wire, &decoded); err != nil {
		t.Fatal(err)
	}
	if got := Render(&decoded); got != "Hello, 世界!" {
		t.Errorf("unexpected greeting: %q", got)
	}
	if got := decoded.GetDelivery().GetSentAt().AsTime(); !got.Equal(sentAt) {
		t.Errorf("got timestamp %v, want %v", got, sentAt)
	}
}
