package main

import (
	"bufio"
	"fmt"
	"io"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

type Session struct {
	Account           *data.Account
	SelectedCourses   []string
	Draft             *FRSDraft
	ClassroomVerified bool
}

type FRSDraft struct {
	SectionsByCourse map[string]string
	Stale            bool
	Valid            bool
}

// login returns false when the passphrase input ends or fails.
func (s *Session) login(scanner *bufio.Scanner, output io.Writer, accounts []data.Account, args []string) bool {
	if s.Account != nil {
		fmt.Fprintf(output, "Already signed in as %s. Run logout first.\n", s.Account.Username)
		return true
	}
	if len(args) != 1 {
		fmt.Fprintln(output, "Usage: login <demo-user>")
		return true
	}

	fmt.Fprint(output, "Passphrase: ")
	if !scanner.Scan() {
		return false
	}
	passphrase := scanner.Text()
	for i := range accounts {
		account := &accounts[i]
		if account.Username == args[0] && account.Passphrase == passphrase {
			s.Account = account
			fmt.Fprintf(output, "Signed in as %s (%s).\n", account.Name, account.Role)
			printMenu(output, account)
			return true
		}
	}
	fmt.Fprintln(output, "Invalid credentials.")
	return true
}

func (s *Session) logout(output io.Writer) {
	if s.Account == nil {
		fmt.Fprintln(output, "You are not signed in.")
		return
	}

	*s = Session{}
	fmt.Fprintln(output, "Signed out.")
}

func (s *Session) requireRole(output io.Writer, role data.Role) bool {
	if s.Account == nil {
		fmt.Fprintln(output, "Please sign in first: login <demo-user>")
		return false
	}
	if role != "" && s.Account.Role != role {
		fmt.Fprintf(output, "Command available to %ss only.\n", role)
		return false
	}
	return true
}

func (s *Session) openClassroom(output io.Writer, args []string) {
	role := data.Role("")
	if len(args) > 0 && args[0] == "publish" {
		role = data.Lecturer
	}
	if !s.requireRole(output, role) {
		return
	}
	if role == data.Lecturer && !s.ClassroomVerified {
		fmt.Fprintln(output, "Open Classroom and verify access before publishing.")
		return
	}
	fmt.Fprintln(output, "Classroom is planned for a later release.")
}
