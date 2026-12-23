package messages

import (
	"testing"
	"time"

	"example.com/env/gen/go/playground/helloworld/commonpb"
	"example.com/env/gen/go/playground/helloworld/greetingpb"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestGreetingRoundTrip(t *testing.T) {
	want := &greetingpb.Greeting{
		Message: "Hello",
		Delivery: &commonpb.Delivery{
			Recipient: &commonpb.Person{Name: "世界"},
			SentAt:    timestamppb.New(time.Unix(1700000000, 42)),
		},
	}
	data, err := proto.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got greetingpb.Greeting
	if err := proto.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(&got, want) {
		t.Fatalf("got %v, want %v", &got, want)
	}
}
