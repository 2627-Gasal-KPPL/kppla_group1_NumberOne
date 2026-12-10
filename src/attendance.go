package main

import (
	"fmt"
	"io"
	"slices"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func showAttendance(output io.Writer, courses []data.Course, enrolled []string, records []data.AttendanceRecord) {
	enrolledCourses := make(map[string]bool)
	for _, entry := range timetableEntries(courses, func(_, section string) bool {
		return slices.Contains(enrolled, section)
	}) {
		enrolledCourses[entry.course] = true
	}

	byCourse := make(map[string]data.AttendanceRecord)
	for _, record := range records {
		if enrolledCourses[record.CourseCode] {
			byCourse[record.CourseCode] = record
		}
	}
	if len(byCourse) == 0 {
		fmt.Fprintln(output, "No attendance records found.")
		return
	}

	fmt.Fprintln(output, "[Course Attendance]")
	fmt.Fprintln(output, "Code | Course | Attended | Held | Attendance")
	for _, course := range courses {
		if !enrolledCourses[course.Code] {
			continue
		}
		record, ok := byCourse[course.Code]
		if !ok {
			fmt.Fprintf(output, "%s | %s | - | - | -\n", course.Code, course.Name)
			continue
		}
		rate := "-"
		if record.Held > 0 {
			rate = fmt.Sprintf("%.1f%%", 100*float64(record.Attended)/float64(record.Held))
		}
		fmt.Fprintf(output, "%s | %s | %d | %d | %s\n", course.Code, course.Name, record.Attended, record.Held, rate)
	}
}
