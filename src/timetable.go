package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

type timetableEntry struct {
	course  string
	section data.Section
}

var weekdayOrder = map[string]int{
	"Monday":    1,
	"Tuesday":   2,
	"Wednesday": 3,
	"Thursday":  4,
	"Friday":    5,
	"Saturday":  6,
	"Sunday":    7,
}

func (s *Session) showSchedule(output io.Writer, args []string, courses []data.Course, enrolled []string) {
	var title, emptyMessage string
	var entries []timetableEntry
	switch {
	case len(args) == 0:
		title = "[Enrolled Timetable]"
		emptyMessage = "No enrolled classes found."
		entries = timetableEntries(courses, func(_, section string) bool {
			return slices.Contains(enrolled, section)
		})
	case len(args) == 1 && args[0] == "draft":
		title = "[Proposed FRS Draft]"
		emptyMessage = "No valid FRS draft available. Run: frs plan"
		entries = s.draftEntries(courses)
	default:
		fmt.Fprintln(output, "Usage: schedule [draft]")
		return
	}

	if len(entries) == 0 {
		fmt.Fprintln(output, emptyMessage)
		return
	}
	writeTimetable(output, title, entries)
}

func (s *Session) draftEntries(courses []data.Course) []timetableEntry {
	draft := s.Draft
	if draft == nil || !draft.Valid || draft.Stale {
		return nil
	}
	entries := timetableEntries(courses, func(course, section string) bool {
		code, selected := draft.SectionsByCourse[course]
		return selected && section == code
	})
	if len(entries) != len(draft.SectionsByCourse) {
		return nil
	}
	return entries
}

func writeTimetable(output io.Writer, title string, entries []timetableEntry) {
	sortTimetableEntries(entries)
	fmt.Fprintln(output, title)
	fmt.Fprintln(output, "Day | Time | Course | Section | Room")
	for _, entry := range entries {
		section := entry.section
		fmt.Fprintf(output, "%s | %s-%s | %s | %s | %s\n", section.Day, section.Start, section.End, entry.course, section.Code, section.Room)
	}
}

func sortTimetableEntries(entries []timetableEntry) {
	slices.SortFunc(entries, func(a, b timetableEntry) int {
		return cmp.Or(
			cmp.Compare(weekdayOrder[a.section.Day], weekdayOrder[b.section.Day]),
			strings.Compare(a.section.Start, b.section.Start),
			strings.Compare(a.course, b.course),
			strings.Compare(a.section.Code, b.section.Code),
		)
	})
}

func timetableEntries(courses []data.Course, includes func(course, section string) bool) []timetableEntry {
	var entries []timetableEntry
	for _, course := range courses {
		for _, section := range course.Sections {
			if includes(course.Code, section.Code) {
				entries = append(entries, timetableEntry{course: course.Code, section: section})
			}
		}
	}
	return entries
}

func enrolledCourseCodes(courses []data.Course, enrolled []string) map[string]bool {
	enrolledCourses := make(map[string]bool)
	for _, entry := range timetableEntries(courses, func(_, section string) bool {
		return slices.Contains(enrolled, section)
	}) {
		enrolledCourses[entry.course] = true
	}
	return enrolledCourses
}
