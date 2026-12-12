package main

import (
	"fmt"
	"io"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func sectionOpen(section data.Section, overrides map[string]bool) bool {
	if open, ok := overrides[section.Code]; ok {
		return open
	}
	return section.Open
}

func findSection(courses []data.Course, code string) (data.Section, bool) {
	for _, course := range courses {
		for _, section := range course.Sections {
			if section.Code == code {
				return section, true
			}
		}
	}
	return data.Section{}, false
}

func (s *Session) closeSection(output io.Writer, courses []data.Course, args []string) {
	s.setSectionAvailability(output, courses, args, false)
}

func (s *Session) reopenSection(output io.Writer, courses []data.Course, args []string) {
	s.setSectionAvailability(output, courses, args, true)
}

func (s *Session) setSectionAvailability(output io.Writer, courses []data.Course, args []string, open bool) {
	command := "close"
	state := "closed"
	if open {
		command = "reopen"
		state = "open"
	}
	if len(args) != 1 {
		fmt.Fprintf(output, "Usage: frs %s <section>\n", command)
		return
	}

	code := args[0]
	section, ok := findSection(courses, code)
	if !ok {
		fmt.Fprintf(output, "Unknown section code: %s.\n", code)
		return
	}
	if sectionOpen(section, s.SectionOverrides) == open {
		fmt.Fprintf(output, "%s is already %s.\n", code, state)
		return
	}

	if s.SectionOverrides == nil {
		s.SectionOverrides = make(map[string]bool)
	}
	s.SectionOverrides[code] = open

	if open {
		fmt.Fprintf(output, "Reopened %s.\n", code)
	} else {
		fmt.Fprintf(output, "Closed %s.\n", code)
	}
	s.replanDraft(output, courses)
}

func (s *Session) replanDraft(output io.Writer, courses []data.Course) {
	previous := s.Draft
	if previous == nil {
		return
	}
	if err := s.refreshDraft(courses); err != nil {
		fmt.Fprintf(output, "No valid FRS draft available: %v.\n", err)
		return
	}
	if !previous.Valid || previous.Stale {
		return
	}

	for _, course := range s.SelectedCourses {
		beforeCode := previous.SectionsByCourse[course]
		afterCode := s.Draft.SectionsByCourse[course]
		if beforeCode == afterCode {
			continue
		}
		before, foundBefore := findSection(courses, beforeCode)
		after, foundAfter := findSection(courses, afterCode)
		if !foundBefore || !foundAfter {
			continue
		}
		fmt.Fprintf(output, "%s: %s (%s %s-%s) -> %s (%s %s-%s)\n",
			course, before.Code, before.Day, before.Start, before.End,
			after.Code, after.Day, after.Start, after.End)
	}
}
