package diamond

import (
	"testing"

	"example.com/env/gen/go/playground/diamond/apb"
	"example.com/env/gen/go/playground/diamond/bpb"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// Import only A and B. The selected version of C comes from their requirements.
func TestSharedCommon(t *testing.T) {
	var a apb.A
	input := `{"common":{"id":"42"}}`
	if _, newer := any(&bpb.B{}).(interface{ GetDescription() string }); newer {
		// A was generated against C v1.2.0. It must still understand the field
		// added in v1.5.0 when B requires that version.
		input = `{"common":{"id":"42","label":"new field"}}`
	}
	if err := protojson.Unmarshal([]byte(input), &a); err != nil {
		t.Fatal(err)
	}
	b := &bpb.B{Common: a.GetCommon()}
	data, err := proto.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	var got bpb.B
	if err := proto.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.GetCommon().GetId() != "42" || !proto.Equal(got.GetCommon(), a.GetCommon()) {
		t.Fatalf("A and B disagree on C: %v, %v", &a, &got)
	}
}
