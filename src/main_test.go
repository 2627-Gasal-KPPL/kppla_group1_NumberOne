package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunHandlesUnknownCommandAndExits(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("help\nstatus\nexit\nhelp\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	want := "myITS-v2\n" +
		"myits>   help  Show available commands\n" +
		"  exit  Close myITS-v2\n" +
		"myits> Unknown command \"status\". Type help for available commands.\n" +
		"myits> Goodbye.\n"
	if output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
}

func TestRunHandlesBlankInputAndEOF(t *testing.T) {
	var output bytes.Buffer
	if err := run(strings.NewReader("   \n"), &output); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(output.String(), "Unknown command") {
		t.Errorf("blank input was treated as an unknown command: %q", output.String())
	}
}
