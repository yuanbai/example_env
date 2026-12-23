module example.com/consumer/diamond

go 1.27.5

require (
	example.com/env/gen/go/playground/diamond/apb v1.4.0
	example.com/env/gen/go/playground/diamond/bpb v1.8.0
	google.golang.org/protobuf v1.36.12
)

require example.com/env/gen/go/playground/diamond/commonpb v1.5.0 // indirect
