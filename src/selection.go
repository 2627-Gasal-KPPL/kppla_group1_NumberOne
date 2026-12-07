package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func (s *Session) selectCourses(output io.Writer, courses []data.Course, codes []string) {
	if len(codes) == 0 {
		fmt.Fprintln(output, "Usage: frs select <code...>")
		return
	}

	creditsByCode := make(map[string]int, len(courses))
	for _, course := range courses {
		creditsByCode[course.Code] = course.Credits
	}
	seen := make(map[string]bool, len(codes))
	total := 0
	for _, code := range codes {
		credits, exists := creditsByCode[code]
		if !exists {
			fmt.Fprintf(output, "Unknown course code: %s.\n", code)
			return
		}
		if seen[code] {
			fmt.Fprintf(output, "Duplicate course code: %s.\n", code)
			return
		}
		seen[code] = true
		total += credits
	}

	if !slices.Equal(s.SelectedCourses, codes) {
		s.SelectedCourses = slices.Clone(codes)
		if s.Draft != nil {
			s.Draft.Stale = true
		}
	}
	fmt.Fprintf(output, "Selected: %s (%d SKS).\n", strings.Join(codes, ", "), total)
}
