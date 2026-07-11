package main

import (
	"fmt"
	"os"
)

func main() {
	if err := build(defaultOptions()); err != nil {
		fmt.Fprintln(os.Stderr, "snoopy:", err)
		os.Exit(1)
	}
	fmt.Println("Built output/index.html")
}
