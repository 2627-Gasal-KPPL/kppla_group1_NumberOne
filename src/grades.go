package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

type gradeRow struct {
	data.GradeRecord
	name    string
	credits int
}

func calculateGPA(rows []gradeRow) float64 {
	credits := 0
	weighted := 0.0
	for _, row := range rows {
		credits += row.credits
		weighted += float64(row.credits) * row.Points
	}
	if credits == 0 {
		return 0
	}
	return weighted / float64(credits)
}

func showGrades(output io.Writer, args []string, courses []data.Course, records []data.GradeRecord, current int) {
	const usage = "Usage: grades [semester|all]"
	all := len(args) == 1 && args[0] == "all"
	semester := 0
	switch {
	case len(args) > 1:
		fmt.Fprintln(output, usage)
		return
	case len(args) == 0:
		for _, record := range records {
			semester = max(semester, record.Semester)
		}
	case !all:
		n, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintln(output, usage)
			return
		}
		if n < 1 || n > current {
			fmt.Fprintf(output, "Unknown semester: %d.\n", n)
			return
		}
		semester = n
	}

	catalog := make(map[string]data.Course, len(courses))
	for _, course := range courses {
		catalog[course.Code] = course
	}
	var rows []gradeRow
	for _, record := range records {
		if !all && record.Semester != semester {
			continue
		}
		course, ok := catalog[record.CourseCode]
		if !ok || course.Credits <= 0 {
			fmt.Fprintf(output, "Missing course or credits for %s.\n", record.CourseCode)
			return
		}
		rows = append(rows, gradeRow{record, course.Name, course.Credits})
	}
	if len(rows) == 0 {
		if semester == 0 {
			fmt.Fprintln(output, "No grade records found.")
		} else {
			fmt.Fprintf(output, "No grades found for semester %d.\n", semester)
		}
		return
	}
	slices.SortFunc(rows, func(a, b gradeRow) int {
		if order := cmp.Compare(a.Semester, b.Semester); order != 0 {
			return order
		}
		return cmp.Compare(a.CourseCode, b.CourseCode)
	})

	label := "Semester"
	if all {
		label = "Cumulative"
		fmt.Fprintln(output, "[Academic Transcript]")
		fmt.Fprint(output, "Semester | ")
	} else {
		fmt.Fprintf(output, "[Semester %d Grades]\n", semester)
	}
	fmt.Fprintln(output, "Code | Course | Credits | Grade")
	for _, row := range rows {
		if all {
			fmt.Fprintf(output, "%d | ", row.Semester)
		}
		fmt.Fprintf(output, "%s | %s | %d | %s\n", row.CourseCode, row.name, row.credits, row.Grade)
	}
	fmt.Fprintf(output, "%s GPA: %.2f\n", label, calculateGPA(rows))
}
