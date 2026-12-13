package main

import (
	"fmt"
	"io"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func handleCatalog(output io.Writer, courses []data.Course, overrides map[string]bool) {
	if len(courses) == 0 {
		fmt.Fprintln(output, "No courses available in catalog.")
		return
	}

	for _, course := range courses {
		fmt.Fprintf(output, "%s - %s (%d SKS)\n", course.Code, course.Name, course.Credits)
		for _, sec := range course.Sections {
			status := "CLOSED"
			if sectionOpen(sec, overrides) {
				status = "OPEN"
			}
			fmt.Fprintf(output, "  %s | %s %s-%s | %s | %s\n", sec.Code, sec.Day, sec.Start, sec.End, sec.Room, status)
		}
	}
}
