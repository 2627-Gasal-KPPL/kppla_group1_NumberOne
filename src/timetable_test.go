package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func TestRunScheduleUsesStudentEnrollment(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("schedule\nlogin Boy\ndemo-student-only\nschedule\nschedule draft\nschedule extra\nlogout\n" +
		"login Yudhistira\ndemo-lecturer-only\nschedule\nexit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}
	got := output.String()
	for _, want := range []string{
		"myits> Please sign in first: login <demo-user>\n",
		"myits> [Enrolled Timetable]\nDay | Time | Course | Section | Room\n" +
			"Monday | 08:00-10:00 | EF234302 | EF234302-A | IF-101\n" +
			"Monday | 12:30-14:10 | EF234307 | EF234307-A | IF-105\n" +
			"Wednesday | 09:40-12:10 | EF234301 | EF234301-B | IF-309\nmyits> ",
		"myits> No valid FRS draft available. Run: frs plan\n",
		"myits> Usage: schedule [draft]\n",
		"myits> Command available to students only.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestScheduleSortsTimetablesAndRejectsStaleDraft(t *testing.T) {
	courses, err := data.LoadCourses()
	if err != nil {
		t.Fatal(err)
	}
	session := Session{Draft: &FRSDraft{
		SectionsByCourse: map[string]string{
			"EF234301": "EF234301-A",
			"EF234302": "EF234302-A",
			"EF234307": "EF234307-B",
		},
		Valid: true,
	}}
	enrolled := []string{"EF234301-C", "EF234307-A", "EF234302-A"}

	assertSchedule := func(args, enrollment []string, want string) {
		t.Helper()
		var output bytes.Buffer
		session.showSchedule(&output, args, courses, enrollment)
		if output.String() != want {
			t.Errorf("schedule %v output = %q, want %q", args, output.String(), want)
		}
	}
	wantEnrolled := "[Enrolled Timetable]\nDay | Time | Course | Section | Room\n" +
		"Monday | 08:00-10:00 | EF234302 | EF234302-A | IF-101\n" +
		"Monday | 12:30-14:10 | EF234307 | EF234307-A | IF-105\n" +
		"Thursday | 12:30-15:00 | EF234301 | EF234301-C | IF-309\n"
	wantDraft := "[Proposed FRS Draft]\nDay | Time | Course | Section | Room\n" +
		"Monday | 08:00-10:00 | EF234302 | EF234302-A | IF-101\n" +
		"Tuesday | 10:30-12:10 | EF234307 | EF234307-B | IF-105\n" +
		"Tuesday | 15:30-18:00 | EF234301 | EF234301-A | IF-305\n"
	assertSchedule(nil, enrolled, wantEnrolled)
	assertSchedule([]string{"draft"}, enrolled, wantDraft)
	assertSchedule(nil, nil, "No enrolled classes found.\n")

	session.Draft.Stale = true
	assertSchedule([]string{"draft"}, enrolled, "No valid FRS draft available. Run: frs plan\n")
	assertSchedule(nil, enrolled, wantEnrolled)
}
