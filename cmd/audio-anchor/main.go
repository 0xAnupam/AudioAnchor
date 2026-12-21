package main

import (
	"fmt"
	"os"

	"audio-anchor/internal/audioanchor"
)

func main() {
	if err := audioanchor.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
