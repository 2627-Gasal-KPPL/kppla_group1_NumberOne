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
		"  login <demo-user>  Sign in to a demo account\n" +
		"  exit  Close myITS-v2\n" +
		"myits> Unknown command \"status\". Type help for available commands.\n" +
		"myits> Goodbye.\n"
	if output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
}

func TestRunShowsRoleMenuAndEnforcesAccess(t *testing.T) {
	tests := []struct {
		name            string
		login           string
		command         string
		want            []string
		unavailableMenu string
	}{
		{
			name:    "student",
			login:   "login demo-student\ndemo-student-only",
			command: "classroom publish EF234307",
			want: []string{
				"Passphrase: Signed in as Student Demo (student).\nStudent menu\n",
				"  home  View the student profile",
				"Command available to lecturers only.",
			},
			unavailableMenu: "Lecturer menu",
		},
		{
			name:    "lecturer",
			login:   "login demo-lecturer\ndemo-lecturer-only",
			command: "frs catalog\nclassroom publish EF234307",
			want: []string{
				"Passphrase: Signed in as Lecturer Demo (lecturer).\nLecturer menu\n",
				"  classroom  View taught courses and publish assignments",
				"Command available to students only.",
				"Open Classroom and verify access before publishing.",
			},
			unavailableMenu: "Student menu",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			input := strings.NewReader(tt.login + "\nhelp\n" + tt.command + "\nlogout\nhome\nexit\n")
			if err := run(input, &output); err != nil {
				t.Fatal(err)
			}

			for _, want := range tt.want {
				if !strings.Contains(output.String(), want) {
					t.Errorf("output missing %q: %q", want, output.String())
				}
			}
			if strings.Contains(output.String(), tt.unavailableMenu) {
				t.Errorf("output includes the other role's menu: %q", output.String())
			}
			if !strings.Contains(output.String(), "Signed out.\nmyits> Please sign in first: login <demo-user>") {
				t.Errorf("protected command was not rejected after logout: %q", output.String())
			}
		})
	}
}

func TestRunRejectsInvalidCredentialsAndAllowsRetry(t *testing.T) {
	for _, attempt := range []string{"demo-student\nwrong-passphrase", "unknown-user\ndemo-student-only"} {
		var output bytes.Buffer
		input := strings.NewReader("login " + attempt + "\nclassroom\nlogin demo-student\ndemo-student-only\nexit\n")
		if err := run(input, &output); err != nil {
			t.Fatal(err)
		}

		want := "Passphrase: Invalid credentials.\n" +
			"myits> Please sign in first: login <demo-user>\n" +
			"myits> Passphrase: Signed in as Student Demo (student)."
		if !strings.Contains(output.String(), want) {
			t.Errorf("invalid login and retry did not behave as expected: %q", output.String())
		}
	}
}

func TestRunLoginValidatesArgumentsAndRequiresLogoutToSwitch(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("login\nlogin demo-student extra\n" +
		"login demo-student\ndemo-student-only\nlogin demo-lecturer\nhelp\nexit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	if strings.Count(output.String(), "Usage: login <demo-user>") != 2 || strings.Count(output.String(), "Passphrase:") != 1 {
		t.Errorf("login requested passphrases for unexpected arguments or state: %q", output.String())
	}
	if !strings.Contains(output.String(), "Already signed in as demo-student. Run logout first.\nmyits> Student menu") {
		t.Errorf("attempted account switch did not preserve the signed-in account: %q", output.String())
	}
}

func TestRunEndsAtEOFWhileReadingPassphrase(t *testing.T) {
	var output bytes.Buffer
	if err := run(strings.NewReader("login demo-student\n"), &output); err != nil {
		t.Fatal(err)
	}
	if want := "myITS-v2\nmyits> Passphrase: "; output.String() != want {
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
