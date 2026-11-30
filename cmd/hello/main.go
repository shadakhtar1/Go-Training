package main

import (
	"fmt"
	"os"

	"github.com/shadakhtar1/go-training/internal/greeter"
)

func main() {
	name := "Shad"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	msg, err := greeter.Greet(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(msg)
}
