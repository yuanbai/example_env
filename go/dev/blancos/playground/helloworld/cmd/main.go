// Command helloworld prints a greeting constructed with the Go Protobuf library.
package main

import (
	"fmt"
	"time"

	"blancos.dev/env/go/dev/blancos/playground/helloworld"
)

func main() {
	fmt.Println(helloworld.Render(helloworld.New("blancos_env", time.Now())))
}
