// Package helloworld builds and renders greetings using the generated Go API.
package helloworld

import (
	"time"

	"example.com/env/gen/go/playground/helloworld/commonpb"
	"example.com/env/gen/go/playground/helloworld/greetingpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// New creates a greeting addressed to recipient at the given time.
func New(recipient string, sentAt time.Time) *greetingpb.Greeting {
	return &greetingpb.Greeting{
		Message: "Hello",
		Delivery: &commonpb.Delivery{
			Recipient: &commonpb.Person{Name: recipient},
			SentAt:    timestamppb.New(sentAt),
		},
	}
}

// Render formats a greeting for display.
func Render(g *greetingpb.Greeting) string {
	return g.GetMessage() + ", " + g.GetDelivery().GetRecipient().GetName() + "!"
}
