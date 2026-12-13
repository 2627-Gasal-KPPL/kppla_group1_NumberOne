package main

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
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
		strings.NewReader("classroom\nclassroom publish EF234307 2026-12-16 Review a pull request\nlogout\nlogin Boy\ndemo-student-only\nclassroom\n"),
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
		"Lecturer menu\nTaught courses:\n  EF234307 - Konsep Pengembangan Perangkat Lunak\n",
		"[Lecturer Classroom]\nTaught courses:\n  EF234307 - Konsep Pengembangan Perangkat Lunak\n" + publishCommand,
		"myits> Published Review a pull request for EF234307 (due 2026-12-16).\nmyits> Signed out.\n",
		"Code: [Classroom Assignments]\nCourse | Assignment | Due date\n" +
			"EF234307 | Read the sprint plan | 2026-12-14\nEF234307 | Review a pull request | 2026-12-16\n",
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

func TestPublishAssignmentRejectsInvalidRequests(t *testing.T) {
	lecturer := &data.Account{Role: data.Lecturer, TeachingCourses: []string{"EF234307"}}
	student := &data.Account{Role: data.Student}
	const valid = "EF234307 2026-12-16 Review a pull request"
	for _, tt := range []struct {
		name     string
		account  *data.Account
		verified bool
		args     string
		want     string
	}{
		{"signed out", nil, false, valid, "Please sign in first: login <demo-user>"},
		{"student", student, true, valid, "Command available to lecturers only."},
		{"unverified", lecturer, false, valid, "Open Classroom and verify access before publishing."},
		{"missing date", lecturer, true, "EF234307", "Usage: " + publishCommand},
		{"other course", lecturer, true, "EF234302 2026-12-16 Review", "You do not teach EF234302."},
		{"invalid day", lecturer, true, "EF234307 2026-02-29 Review", "Invalid due date. Use YYYY-MM-DD."},
		{"invalid format", lecturer, true, "EF234307 16-12-2026 Review", "Invalid due date. Use YYYY-MM-DD."},
		{"blank title", lecturer, true, "EF234307 2026-12-16   ", "Assignment title cannot be empty."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			session := Session{Account: tt.account, ClassroomVerified: tt.verified}
			assignments := []data.Assignment{{Title: "Existing"}}
			before := slices.Clone(assignments)
			var output bytes.Buffer
			session.publishAssignment(&output, strings.Fields(tt.args), &assignments)
			if output.String() != tt.want+"\n" {
				t.Errorf("got %q, want %q", output.String(), tt.want)
			}
			if !slices.Equal(assignments, before) {
				t.Errorf("rejected publication changed assignments: %v", assignments)
			}
		})
	}
}

func TestPublishedAssignmentSurvivesLogout(t *testing.T) {
	assignments, err := data.LoadAssignments()
	if err != nil {
		t.Fatal(err)
	}
	session := Session{
		Account:           &data.Account{Role: data.Lecturer, TeachingCourses: []string{"EF234307"}},
		ClassroomVerified: true,
	}
	var output bytes.Buffer
	session.publishAssignment(&output, strings.Fields("EF234307 2028-02-29 Review a pull request"), &assignments)
	session.logout(&output)
	want := []data.Assignment{
		{CourseCode: "EF234307", Title: "Read the sprint plan", DueDate: "2026-12-14", Open: true},
		{CourseCode: "EF234307", Title: "Review a pull request", DueDate: "2028-02-29", Open: true},
	}
	if session.ClassroomVerified || !slices.Equal(assignments, want) {
		t.Fatalf("after logout: %+v, %v", session, assignments)
	}
	fresh, err := data.LoadAssignments()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(fresh, want[:1]) {
		t.Errorf("unexpected assignments on restart: %v", fresh)
	}
}

func TestShowTeachingCoursesEmpty(t *testing.T) {
	var output bytes.Buffer
	showTeachingCourses(&output, []data.Course{{Code: "EF234302"}}, nil)
	if output.String() != "No taught courses found.\n" {
		t.Fatal(output.String())
	}
}
