package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func TestRunGradesShowsStudentResultsAndTranscript(t *testing.T) {
	input := strings.NewReader("grades\nlogin Boy\ndemo-student-only\n" +
		"grades\ngrades 2\ngrades all\nlogout\n" +
		"login Yudhistira\ndemo-lecturer-only\ngrades all\nexit\n")
	var output bytes.Buffer
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}
	const header = "Code | Course | Credits | Grade\n"
	const oop = "EF234302 | Pemrograman Berorientasi Objek | 3 | AB\n"
	const kppl = "EF234307 | Konsep Pengembangan Perangkat Lunak | 2 | A\n"
	for _, want := range []string{
		"Please sign in first: login <demo-user>",
		"[Semester 3 Grades]\n" + header + kppl + "Semester GPA: 4.00",
		"[Semester 2 Grades]\n" + header + oop + "Semester GPA: 3.50",
		"[Academic Transcript]\nSemester | " + header + "2 | " + oop + "3 | " + kppl + "Cumulative GPA: 3.70",
		"Command available to students only.",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("missing %q in %s", want, output.String())
		}
	}
	if strings.Count(output.String(), "GPA:") != 3 {
		t.Errorf("unexpected grade views: %s", output.String())
	}
}

func TestShowGradesHandlesInvalidArgumentsAndEmptyRecords(t *testing.T) {
	for arg, want := range map[string]string{
		"":    "No grade records found.",
		"all": "No grade records found.",
		"1":   "No grades found for semester 1.",
		"9":   "Unknown semester: 9.",
		"0":   "Unknown semester: 0.",
		"-1":  "Unknown semester: -1.",
		"abc": "Usage: grades [semester|all]",
		"2 3": "Usage: grades [semester|all]",
	} {
		var output bytes.Buffer
		showGrades(&output, strings.Fields(arg), nil, nil, 3)
		if output.String() != want+"\n" {
			t.Errorf("grades %s: got %q, want %q", arg, output.String(), want)
		}
	}
}

func TestShowGradesSelectsLatestGradedSemester(t *testing.T) {
	courses := []data.Course{{Code: "B", Name: "Beta", Credits: 3}, {Code: "A", Name: "Alpha", Credits: 1}}
	records := []data.GradeRecord{
		{Semester: 2, CourseCode: "B", Grade: "B", Points: 3},
		{Semester: 2, CourseCode: "A", Grade: "A", Points: 4},
		{Semester: 1, CourseCode: "A", Grade: "B", Points: 3},
	}
	var output bytes.Buffer
	showGrades(&output, nil, courses, records, 3)
	want := "[Semester 2 Grades]\n" +
		"Code | Course | Credits | Grade\n" +
		"A | Alpha | 1 | A\nB | Beta | 3 | B\nSemester GPA: 3.25\n"
	if output.String() != want {
		t.Errorf("got %q, want %q", output.String(), want)
	}
}

func TestShowGradesRejectsMissingCourse(t *testing.T) {
	var output bytes.Buffer
	showGrades(&output, nil, nil, []data.GradeRecord{{Semester: 1, CourseCode: "X"}}, 1)
	if output.String() != "Missing course or credits for X.\n" {
		t.Fatal(output.String())
	}
}

func TestCalculateGPAHandlesEmptyRows(t *testing.T) {
	if calculateGPA(nil) != 0 {
		t.Error("expected zero for empty GPA")
	}
}
