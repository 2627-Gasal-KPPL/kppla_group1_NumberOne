package main

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
	"strings"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

// openClassroom returns false when input ends during verification.
func (s *Session) openClassroom(scanner *bufio.Scanner, output io.Writer, args []string) bool {
	if len(args) > 0 && args[0] == "publish" {
		if !s.requireRole(output, data.Lecturer) {
			return true
		}
		if !s.ClassroomVerified {
			fmt.Fprintln(output, "Open Classroom and verify access before publishing.")
			return true
		}
		fmt.Fprintln(output, "Assignment publishing is planned for a later release.")
		return true
	}

	if !s.requireRole(output, "") {
		return true
	}
	if len(args) != 0 {
		fmt.Fprintln(output, "Usage: classroom")
		return true
	}

	if !s.ClassroomVerified {
		verified, inputOpen := promptClassroomCode(scanner, output)
		if !verified {
			return inputOpen
		}
		s.ClassroomVerified = true
	}

	switch s.Account.Role {
	case data.Student:
		fmt.Fprintln(output, "[Classroom Assignments]")
		fmt.Fprintln(output, "Assignment listing is planned for a later release.")
	case data.Lecturer:
		fmt.Fprintln(output, "[Lecturer Classroom]")
		fmt.Fprintln(output, "Assignment publishing is planned for a later release.")
	}
	return true
}

func promptClassroomCode(scanner *bufio.Scanner, output io.Writer) (verified, inputOpen bool) {
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		fmt.Fprintln(output, "Could not generate a demo code. Run: classroom")
		return false, true
	}
	code := fmt.Sprintf("%06d", number.Int64())

	fmt.Fprintln(output, "[Classroom Verification]")
	fmt.Fprintln(output, "Enter the six-digit demo code to open Classroom. Type cancel to return.")
	for {
		fmt.Fprintf(output, "Demo authenticator code: %s\nCode: ", code)
		if !scanner.Scan() {
			return false, false
		}
		switch strings.TrimSpace(scanner.Text()) {
		case code:
			return true, true
		case "cancel":
			fmt.Fprintln(output, "Classroom verification canceled.")
			return false, true
		default:
			fmt.Fprintln(output, "Incorrect code. Try again or type cancel.")
		}
	}
}
