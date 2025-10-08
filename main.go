package main

import (
	"flag"
)

var help = flag.Bool("help", false, "print help message")

func main() {
	flag.Parse()
	if help != nil && *help {
		flag.Usage()
		return
	}

	if err := process(); err != nil {
		panic(err)
	}
}

func process() error {
	return nil
}
