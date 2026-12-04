package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Read command: %v\n", err)
		os.Exit(1)
	}
}

func run(input io.Reader, output io.Writer) error {
	fmt.Fprintln(output, "myITS-v2")
	scanner := bufio.NewScanner(input)

	for {
		fmt.Fprint(output, "myits> ")
		if !scanner.Scan() {
			return scanner.Err()
		}

		command := strings.TrimSpace(scanner.Text())
		switch command {
		case "":
			continue
		case "help":
			fmt.Fprintln(output, "  help  Show available commands")
			fmt.Fprintln(output, "  exit  Close myITS-v2")
		case "exit":
			fmt.Fprintln(output, "Goodbye.")
			return nil
		default:
			fmt.Fprintf(output, "Unknown command %q. Type help for available commands.\n", command)
		}
	}
}
