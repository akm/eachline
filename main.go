package main

import (
	"flag"
	"fmt"
	"os"
)

var help = flag.Bool("help", false, "print help message")

func main() {
	flag.Parse()
	if help != nil && *help {
		flag.Usage()
		return
	}

	if len(os.Args) < 2 {
		flag.Usage()
		os.Exit(1)
	}

	if err := process(os.Args[1:]); err != nil {
		panic(err)
	}
}

func process(args []string) error {
	fmt.Printf("args: %q\n", args)
	return nil
}
