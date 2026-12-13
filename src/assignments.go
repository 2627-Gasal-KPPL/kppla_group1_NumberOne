package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func showStudentAssignments(output io.Writer, courses []data.Course, enrolled []string, assignments []data.Assignment) {
	enrolledCourses := enrolledCourseCodes(courses, enrolled)

	var visible []data.Assignment
	for _, assignment := range assignments {
		if assignment.Open && enrolledCourses[assignment.CourseCode] {
			visible = append(visible, assignment)
		}
	}
	slices.SortFunc(visible, func(a, b data.Assignment) int {
		// Due dates use the YYYY-MM-DD format.
		return cmp.Or(
			cmp.Compare(a.DueDate, b.DueDate),
			cmp.Compare(a.CourseCode, b.CourseCode),
			cmp.Compare(a.Title, b.Title),
		)
	})

	fmt.Fprintln(output, "[Classroom Assignments]")
	if len(visible) == 0 {
		fmt.Fprintln(output, "No open assignments found.")
		return
	}
	fmt.Fprintln(output, "Course | Assignment | Due date")
	for _, assignment := range visible {
		fmt.Fprintf(output, "%s | %s | %s\n", assignment.CourseCode, assignment.Title, assignment.DueDate)
	}
}
