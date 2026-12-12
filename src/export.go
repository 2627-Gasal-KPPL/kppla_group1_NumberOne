package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

const (
	exportCommand      = "frs export <filename.txt>"
	webTerminalBindEnv = "MYITS_BIND_ADDRESS"
)

func fileExportAvailable() bool {
	// The web terminal's systemd unit exports its bind address to ttyd and the CLI.
	_, webTerminal := os.LookupEnv(webTerminalBindEnv)
	return !webTerminal
}

func (s *Session) exportDraft(output io.Writer, courses []data.Course, args []string) {
	if len(args) != 1 {
		fmt.Fprintln(output, "Usage: "+exportCommand)
		return
	}
	entries := s.draftEntries(courses)
	if len(entries) == 0 {
		fmt.Fprintln(output, "No valid FRS draft available. Run: frs plan")
		return
	}

	name := args[0]
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			fmt.Fprintf(output, "File already exists: %s.\n", name)
		} else {
			fmt.Fprintf(output, "Could not write %s: %v.\n", name, err)
		}
		return
	}

	var body strings.Builder
	writeTimetable(&body, "[Proposed FRS Draft]", entries)
	if _, err := io.WriteString(file, body.String()); err != nil {
		file.Close()
		os.Remove(name)
		fmt.Fprintf(output, "Could not write %s: %v.\n", name, err)
		return
	}
	if err := file.Close(); err != nil {
		os.Remove(name)
		fmt.Fprintf(output, "Could not write %s: %v.\n", name, err)
		return
	}
	fmt.Fprintf(output, "Exported FRS draft to %s.\n", name)
}
