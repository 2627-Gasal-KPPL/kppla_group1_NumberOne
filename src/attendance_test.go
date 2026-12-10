package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func TestRunAttendanceUsesStudentEnrollment(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("attendance\nlogin Boy\ndemo-student-only\nattendance extra\n" +
		"frs select EF234303\nattendance\nlogout\nlogin Yudhistira\ndemo-lecturer-only\nattendance\nexit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"myits> Please sign in first: login <demo-user>\n",
		"myits> Usage: attendance\n",
		"myits> Selected: EF234303 (4 SKS).\n" +
			"myits> [Course Attendance]\nCode | Course | Attended | Held | Attendance\n" +
			"EF234301 | Pemrograman Web | 0 | 0 | -\n" +
			"EF234302 | Pemrograman Berorientasi Objek | 7 | 8 | 87.5%\n" +
			"EF234307 | Konsep Pengembangan Perangkat Lunak | 8 | 8 | 100.0%\nmyits> ",
		"myits> Command available to students only.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	if count := strings.Count(got, "[Course Attendance]"); count != 1 {
		t.Errorf("attendance opened %d times, want once:\n%s", count, got)
	}
}

func TestShowAttendanceHandlesMissingAndUnenrolledRecords(t *testing.T) {
	courses, err := data.LoadCourses()
	if err != nil {
		t.Fatal(err)
	}
	enrolled := []string{"EF234301-B", "EF234301-C", "EF234302-A"}
	otherCourse := data.AttendanceRecord{CourseCode: "EF234307", Attended: 8, Held: 8}

	var output bytes.Buffer
	showAttendance(&output, courses, enrolled, []data.AttendanceRecord{otherCourse})
	if want := "No attendance records found.\n"; output.String() != want {
		t.Errorf("attendance without matching records = %q, want %q", output.String(), want)
	}

	output.Reset()
	showAttendance(&output, courses, enrolled, []data.AttendanceRecord{
		otherCourse,
		{CourseCode: "EF234301", Attended: 2, Held: 3},
	})
	want := "[Course Attendance]\nCode | Course | Attended | Held | Attendance\n" +
		"EF234301 | Pemrograman Web | 2 | 3 | 66.7%\n" +
		"EF234302 | Pemrograman Berorientasi Objek | - | - | -\n"
	if output.String() != want {
		t.Errorf("attendance = %q, want %q", output.String(), want)
	}
}
