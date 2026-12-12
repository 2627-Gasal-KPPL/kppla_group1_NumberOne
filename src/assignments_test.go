package main

import (
	"bytes"
	"slices"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func TestShowStudentAssignmentsUsesEnrollmentAndSortsByDueDate(t *testing.T) {
	courses := []data.Course{
		{Code: "A", Sections: []data.Section{{Code: "A-1"}}},
		{Code: "B", Sections: []data.Section{{Code: "B-1"}}},
		{Code: "C", Sections: []data.Section{{Code: "C-1"}}},
	}
	assignments := []data.Assignment{
		{CourseCode: "A", Title: "Later", DueDate: "2026-12-17", Open: true},
		{CourseCode: "B", Title: "Earlier", DueDate: "2026-12-13", Open: true},
		{CourseCode: "C", Title: "Other course", DueDate: "2026-12-12", Open: true},
		{CourseCode: "A", Title: "Second", DueDate: "2026-12-13", Open: true},
		{CourseCode: "A", Title: "First", DueDate: "2026-12-13", Open: true},
		{CourseCode: "A", Title: "Closed", DueDate: "2026-12-11"},
	}
	before := slices.Clone(assignments)

	var output bytes.Buffer
	showStudentAssignments(&output, courses, []string{"A-1", "B-1"}, assignments)
	want := "[Classroom Assignments]\nCourse | Assignment | Due date\n" +
		"A | First | 2026-12-13\nA | Second | 2026-12-13\nB | Earlier | 2026-12-13\nA | Later | 2026-12-17\n"
	if output.String() != want {
		t.Errorf("got %q, want %q", output.String(), want)
	}
	if !slices.Equal(assignments, before) {
		t.Errorf("display reordered shared assignments: %v", assignments)
	}

	output.Reset()
	showStudentAssignments(&output, courses, []string{"unknown-section"}, assignments)
	want = "[Classroom Assignments]\nNo open assignments found.\n"
	if output.String() != want {
		t.Errorf("got %q, want %q", output.String(), want)
	}
}
