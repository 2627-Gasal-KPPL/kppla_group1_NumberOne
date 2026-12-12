package main

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

// openClassroom returns false when input ends during verification.
func (s *Session) openClassroom(scanner *bufio.Scanner, output io.Writer, args []string, courses []data.Course, assignments *[]data.Assignment) bool {
	if len(args) > 0 && args[0] == "publish" {
		s.publishAssignment(output, args[1:], assignments)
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
		showTeachingCourses(output, courses, s.Account.TeachingCourses)
		fmt.Fprintln(output, publishCommand)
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

const publishCommand = "classroom publish <course-code> <YYYY-MM-DD> <title...>"

func showTeachingCourses(output io.Writer, courses []data.Course, teaching []string) {
	found := false
	for _, course := range courses {
		if !slices.Contains(teaching, course.Code) {
			continue
		}
		if !found {
			fmt.Fprintln(output, "Taught courses:")
			found = true
		}
		fmt.Fprintf(output, "  %s - %s\n", course.Code, course.Name)
	}
	if !found {
		fmt.Fprintln(output, "No taught courses found.")
	}
}

func (s *Session) publishAssignment(output io.Writer, args []string, assignments *[]data.Assignment) {
	if !s.requireRole(output, data.Lecturer) {
		return
	}
	if !s.ClassroomVerified {
		fmt.Fprintln(output, "Open Classroom and verify access before publishing.")
		return
	}
	if len(args) < 2 {
		fmt.Fprintln(output, "Usage:", publishCommand)
		return
	}

	code, due := args[0], args[1]
	if !slices.Contains(s.Account.TeachingCourses, code) {
		fmt.Fprintf(output, "You do not teach %s.\n", code)
		return
	}
	if _, err := time.Parse(time.DateOnly, due); err != nil {
		fmt.Fprintln(output, "Invalid due date. Use YYYY-MM-DD.")
		return
	}
	title := strings.TrimSpace(strings.Join(args[2:], " "))
	if title == "" {
		fmt.Fprintln(output, "Assignment title cannot be empty.")
		return
	}

	*assignments = append(*assignments, data.Assignment{
		CourseCode: code, Title: title, DueDate: due, Open: true,
	})
	fmt.Fprintf(output, "Published %s for %s (due %s).\n", title, code, due)
}
