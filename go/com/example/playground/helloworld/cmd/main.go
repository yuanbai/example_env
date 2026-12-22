// Command helloworld prints a greeting constructed with the Go Protobuf library.
package main

import (
	"fmt"
	"time"

	"example.com/env/go/com/example/playground/helloworld"
)

func main() {
	fmt.Println(helloworld.Render(helloworld.New("example_env", time.Now())))
}
