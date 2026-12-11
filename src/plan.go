package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func solvePlan(courses []data.Course, selected []string, overrides map[string]bool) (map[string]string, bool) {
	byCode := make(map[string]data.Course, len(courses))
	for _, course := range courses {
		byCode[course.Code] = course
	}

	candidates := make([][]data.Section, 0, len(selected))
	for _, code := range selected {
		course, ok := byCode[code]
		if !ok {
			return nil, false
		}
		open := make([]data.Section, 0, len(course.Sections))
		for _, section := range course.Sections {
			if sectionOpen(section, overrides) {
				open = append(open, section)
			}
		}
		if len(open) == 0 {
			return nil, false
		}
		slices.SortFunc(open, func(a, b data.Section) int {
			return strings.Compare(a.Code, b.Code)
		})
		candidates = append(candidates, open)
	}

	chosen := make([]data.Section, 0, len(candidates))
	var place func(int) bool
	place = func(i int) bool {
		if i == len(candidates) {
			return true
		}
		for _, candidate := range candidates[i] {
			if slices.ContainsFunc(chosen, func(other data.Section) bool {
				return sectionsOverlap(candidate, other)
			}) {
				continue
			}
			chosen = append(chosen, candidate)
			if place(i + 1) {
				return true
			}
			chosen = chosen[:len(chosen)-1]
		}
		return false
	}
	if !place(0) {
		return nil, false
	}

	sectionsByCourse := make(map[string]string, len(selected))
	for i, code := range selected {
		sectionsByCourse[code] = chosen[i].Code
	}
	return sectionsByCourse, true
}

func sectionsOverlap(a, b data.Section) bool {
	return a.Day == b.Day && a.Start < b.End && b.Start < a.End
}

func (s *Session) refreshDraft(output io.Writer, courses []data.Course) bool {
	sectionsByCourse, ok := solvePlan(courses, s.SelectedCourses, s.SectionOverrides)
	if !ok {
		if s.Draft != nil {
			s.Draft.Valid = false
		}
		fmt.Fprintln(output, "No conflict-free schedule found for the selected courses.")
		return false
	}
	s.Draft = &FRSDraft{SectionsByCourse: sectionsByCourse, Valid: true}
	return true
}

func (s *Session) planCourses(output io.Writer, courses []data.Course) {
	if len(s.SelectedCourses) == 0 {
		s.Draft = nil
		fmt.Fprintln(output, "No courses selected. Run: frs select <code...>")
		return
	}

	if !s.refreshDraft(output, courses) {
		return
	}

	entries := timetableEntries(courses, func(course, section string) bool {
		code, ok := s.Draft.SectionsByCourse[course]
		return ok && code == section
	})
	sortTimetableEntries(entries)

	day := ""
	var items []string
	for _, entry := range entries {
		if entry.section.Day != day {
			if day != "" {
				fmt.Fprintf(output, "%s: %s\n", day, strings.Join(items, ", "))
			}
			day = entry.section.Day
			items = items[:0]
		}
		items = append(items, fmt.Sprintf("%s-%s %s (%s)", entry.section.Start, entry.section.End, entry.section.Code, entry.section.Room))
	}
	if day != "" {
		fmt.Fprintf(output, "%s: %s\n", day, strings.Join(items, ", "))
	}
}
