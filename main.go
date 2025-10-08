package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
)

var help = flag.Bool("help", false, "print help message")
var addNewLine = flag.Bool("n", false, "add a new line")

func main() {
	flag.Parse()
	if help != nil && *help {
		flag.Usage()
		return
	}

	if len(flag.Args()) < 2 {
		flag.Usage()
		os.Exit(1)
	}

	if err := process(flag.Args()); err != nil {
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
		if addNewLine != nil && *addNewLine {
			fmt.Fprintf(os.Stdout, "\n")
		}
	}
	return nil
}
