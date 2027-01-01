package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Printf("go-project: %s\n", runtime.Version())
}
