package main

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"
	"testing"
)

var classroomCodePrompt = regexp.MustCompile("Demo authenticator code: ([0-9]{6})\nCode: ")

type classroomCodeReply struct {
	output *bytes.Buffer
	reply  *strings.Reader
	wrong  bool
}

func (r *classroomCodeReply) Read(p []byte) (int, error) {
	if r.reply == nil {
		prompts := classroomCodePrompt.FindAllStringSubmatch(r.output.String(), -1)
		if len(prompts) == 0 {
			return 0, fmt.Errorf("Classroom did not display a six-digit code above its input prompt")
		}
		code := []byte(prompts[len(prompts)-1][1])
		if r.wrong {
			code[0] = '0' + (code[0]-'0'+1)%10
		}
		r.reply = strings.NewReader(string(code) + "\n")
	}
	return r.reply.Read(p)
}

func TestRunClassroomVerifiesEachSignedInSession(t *testing.T) {
	var output bytes.Buffer
	input := io.MultiReader(
		strings.NewReader("classroom\nlogin Yudhistira\ndemo-lecturer-only\nclassroom publish EF234307\nclassroom\n"),
		&classroomCodeReply{output: &output, wrong: true},
		&classroomCodeReply{output: &output},
		strings.NewReader("classroom\nclassroom publish EF234307\nlogout\nlogin Boy\ndemo-student-only\nclassroom\n"),
		&classroomCodeReply{output: &output},
		strings.NewReader("classroom\nclassroom publish EF234307\nexit\n"),
	)
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"myits> Please sign in first: login <demo-user>\n",
		"myits> Open Classroom and verify access before publishing.\n",
		"[Classroom Verification]\nEnter the six-digit demo code to open Classroom. Type cancel to return.\nDemo authenticator code: ",
		"Incorrect code. Try again or type cancel.\nDemo authenticator code: ",
		"myits> Assignment publishing is planned for a later release.\nmyits> Signed out.\n",
		"myits> Command available to lecturers only.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	for _, heading := range []string{"[Classroom Verification]", "[Lecturer Classroom]", "[Classroom Assignments]"} {
		if count := strings.Count(got, heading); count != 2 {
			t.Errorf("%s appeared %d times, want 2:\n%s", heading, count, got)
		}
	}
	prompts := classroomCodePrompt.FindAllStringSubmatch(got, -1)
	if len(prompts) != 3 || prompts[0][1] != prompts[1][1] {
		t.Errorf("expected one retry with the same code and one prompt after switching accounts:\n%s", got)
	}
}

func TestRunClassroomCancellationLeavesAccessUnverified(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("login Yudhistira\ndemo-lecturer-only\nclassroom\ncancel\n" +
		"classroom publish EF234307\nclassroom extra\nclassroom\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"Code: Classroom verification canceled.\nmyits> Open Classroom and verify access before publishing.\n",
		"myits> Usage: classroom\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "[Lecturer Classroom]") || strings.Contains(got, "[Classroom Assignments]") {
		t.Errorf("a Classroom view opened without verification:\n%s", got)
	}
	if count := len(classroomCodePrompt.FindAllString(got, -1)); count != 2 || !strings.HasSuffix(got, "Code: ") {
		t.Errorf("expected a new challenge after cancellation and normal shutdown at input EOF:\n%s", got)
	}
}
