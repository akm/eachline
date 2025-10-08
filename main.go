package main

import (
	"bufio"
	"bytes"
	"flag"
	"os"
	"os/exec"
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
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdin = bytes.NewBufferString(scanner.Text())
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Env = os.Environ()
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	return nil
}
