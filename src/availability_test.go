package main

import (
	"bytes"
	"maps"
	"strings"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func availabilityCourses(t *testing.T) []data.Course {
	t.Helper()
	courses, err := data.LoadCourses()
	if err != nil {
		t.Fatal(err)
	}
	return courses
}

func TestSectionOpenUsesOverrides(t *testing.T) {
	tests := []struct {
		name      string
		section   data.Section
		overrides map[string]bool
		want      bool
	}{
		{"catalog open", data.Section{Code: "A", Open: true}, nil, true},
		{"catalog closed", data.Section{Code: "B", Open: false}, nil, false},
		{"closed by override", data.Section{Code: "A", Open: true}, map[string]bool{"A": false}, false},
		{"opened by override", data.Section{Code: "B", Open: false}, map[string]bool{"B": true}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := sectionOpen(test.section, test.overrides); got != test.want {
				t.Errorf("sectionOpen = %v, want %v", got, test.want)
			}
		})
	}
}

func TestCloseSectionReplansDraft(t *testing.T) {
	courses := availabilityCourses(t)
	session := Session{
		SelectedCourses: []string{"EF234304", "EF234305"},
		Draft: &FRSDraft{
			SectionsByCourse: map[string]string{"EF234304": "EF234304-A", "EF234305": "EF234305-B"},
			Valid:            true,
		},
	}

	var output bytes.Buffer
	session.closeSection(&output, courses, []string{"EF234304-A"})

	wantOutput := "Closed EF234304-A.\n" +
		"EF234304: EF234304-A (Monday 08:00-10:30) -> EF234304-B (Tuesday 08:00-10:00)\n" +
		"EF234305: EF234305-B (Tuesday 08:00-10:00) -> EF234305-A (Monday 08:00-10:30)\n"
	if output.String() != wantOutput {
		t.Errorf("output = %q, want %q", output.String(), wantOutput)
	}
	if open, ok := session.SectionOverrides["EF234304-A"]; !ok || open {
		t.Errorf("override = %v, %v; want closed", open, ok)
	}
	want := map[string]string{"EF234304": "EF234304-B", "EF234305": "EF234305-A"}
	if session.Draft == nil || !session.Draft.Valid || session.Draft.Stale {
		t.Fatalf("draft = %+v, want valid", session.Draft)
	}
	if !maps.Equal(session.Draft.SectionsByCourse, want) {
		t.Errorf("draft sections = %v, want %v", session.Draft.SectionsByCourse, want)
	}
}

func TestReopenSectionRestoresDraft(t *testing.T) {
	courses := availabilityCourses(t)
	session := Session{
		SelectedCourses: []string{"EF234304", "EF234305"},
		Draft: &FRSDraft{
			SectionsByCourse: map[string]string{"EF234304": "EF234304-B", "EF234305": "EF234305-A"},
			Valid:            true,
		},
		SectionOverrides: map[string]bool{"EF234304-A": false},
	}

	var output bytes.Buffer
	session.reopenSection(&output, courses, []string{"EF234304-A"})

	wantOutput := "Reopened EF234304-A.\n" +
		"EF234304: EF234304-B (Tuesday 08:00-10:00) -> EF234304-A (Monday 08:00-10:30)\n" +
		"EF234305: EF234305-A (Monday 08:00-10:30) -> EF234305-B (Tuesday 08:00-10:00)\n"
	if output.String() != wantOutput {
		t.Errorf("output = %q, want %q", output.String(), wantOutput)
	}
	if open, ok := session.SectionOverrides["EF234304-A"]; !ok || !open {
		t.Errorf("override = %v, %v; want open", open, ok)
	}
	want := map[string]string{"EF234304": "EF234304-A", "EF234305": "EF234305-B"}
	if session.Draft == nil || !session.Draft.Valid || !maps.Equal(session.Draft.SectionsByCourse, want) {
		t.Errorf("draft = %+v, want %v", session.Draft, want)
	}
}

func TestAvailabilityChangeWithoutDraftDoesNotPlan(t *testing.T) {
	courses := availabilityCourses(t)
	session := Session{SelectedCourses: []string{"EF234304", "EF234305"}}

	var output bytes.Buffer
	session.closeSection(&output, courses, []string{"EF234304-A"})
	if session.Draft != nil {
		t.Fatalf("close without a draft created one: %+v", session.Draft)
	}
	if want := "Closed EF234304-A.\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}

	output.Reset()
	session.planCourses(&output, courses)
	want := map[string]string{"EF234304": "EF234304-B", "EF234305": "EF234305-A"}
	if session.Draft == nil || !session.Draft.Valid || !maps.Equal(session.Draft.SectionsByCourse, want) {
		t.Errorf("draft = %+v, want %v", session.Draft, want)
	}
	for _, line := range []string{
		"Tuesday: 08:00-10:00 EF234304-B (IF-105)",
		"Monday: 08:00-10:30 EF234305-A (IF-107)",
	} {
		if !strings.Contains(output.String(), line) {
			t.Errorf("plan output missing %q:\n%s", line, output.String())
		}
	}
}

func TestRejectedAvailabilityChangesPreserveState(t *testing.T) {
	courses := availabilityCourses(t)
	draft := &FRSDraft{SectionsByCourse: map[string]string{"EF234304": "EF234304-A"}, Valid: true}
	session := Session{
		SelectedCourses:  []string{"EF234304"},
		Draft:            draft,
		SectionOverrides: map[string]bool{"EF234304-B": false},
	}
	overrides := maps.Clone(session.SectionOverrides)

	tests := []struct {
		name string
		run  func(*bytes.Buffer)
		want string
	}{
		{"unknown section", func(out *bytes.Buffer) {
			session.closeSection(out, courses, []string{"XYZ"})
		}, "Unknown section code: XYZ.\n"},
		{"already closed", func(out *bytes.Buffer) {
			session.closeSection(out, courses, []string{"EF234304-B"})
		}, "EF234304-B is already closed.\n"},
		{"already open", func(out *bytes.Buffer) {
			session.reopenSection(out, courses, []string{"EF234304-A"})
		}, "EF234304-A is already open.\n"},
		{"close usage", func(out *bytes.Buffer) {
			session.closeSection(out, courses, nil)
		}, "Usage: frs close <section>\n"},
		{"close extra args", func(out *bytes.Buffer) {
			session.closeSection(out, courses, []string{"EF234304-A", "extra"})
		}, "Usage: frs close <section>\n"},
		{"reopen usage", func(out *bytes.Buffer) {
			session.reopenSection(out, courses, nil)
		}, "Usage: frs reopen <section>\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			test.run(&output)
			if output.String() != test.want {
				t.Errorf("output = %q, want %q", output.String(), test.want)
			}
			if session.Draft != draft || !draft.Valid || draft.Stale {
				t.Errorf("rejected change altered draft: %+v", session.Draft)
			}
			if !maps.Equal(session.SectionOverrides, overrides) {
				t.Errorf("rejected change altered overrides: %v, want %v", session.SectionOverrides, overrides)
			}
		})
	}
}

func TestAvailabilityFailureInvalidatesDraftAndReopenRecovers(t *testing.T) {
	courses := availabilityCourses(t)
	session := Session{
		SelectedCourses: []string{"EF234304", "EF234305"},
		Draft: &FRSDraft{
			SectionsByCourse: map[string]string{"EF234304": "EF234304-A", "EF234305": "EF234305-B"},
			Valid:            true,
		},
	}

	var output bytes.Buffer
	session.closeSection(&output, courses, []string{"EF234304-A"})
	output.Reset()
	session.closeSection(&output, courses, []string{"EF234305-A"})

	want := "Closed EF234305-A.\nNo valid FRS draft available: all combinations of open sections have timetable conflicts.\n"
	if output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
	if session.Draft == nil || session.Draft.Valid {
		t.Fatalf("draft = %+v, want an invalid draft", session.Draft)
	}

	var schedule bytes.Buffer
	session.showSchedule(&schedule, []string{"draft"}, courses, nil)
	if want := "No valid FRS draft available. Run: frs plan\n"; schedule.String() != want {
		t.Errorf("schedule draft = %q, want %q", schedule.String(), want)
	}

	output.Reset()
	session.reopenSection(&output, courses, []string{"EF234304-A"})
	if want := "Reopened EF234304-A.\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
	wantSections := map[string]string{"EF234304": "EF234304-A", "EF234305": "EF234305-B"}
	if session.Draft == nil || !session.Draft.Valid || session.Draft.Stale || !maps.Equal(session.Draft.SectionsByCourse, wantSections) {
		t.Errorf("draft = %+v, want %v", session.Draft, wantSections)
	}
}

func TestClosingLastOpenSectionExplainsUnavailableDraft(t *testing.T) {
	courses := availabilityCourses(t)
	session := Session{SelectedCourses: []string{"EF234304"}}
	var output bytes.Buffer

	session.closeSection(&output, courses, []string{"EF234304-B"})
	session.planCourses(&output, courses)
	output.Reset()
	session.closeSection(&output, courses, []string{"EF234304-A"})

	want := "Closed EF234304-A.\nNo valid FRS draft available: no open sections for EF234304.\n"
	if output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
	if session.Draft == nil || session.Draft.Valid {
		t.Fatalf("draft = %+v, want an invalid draft", session.Draft)
	}
}

func TestAvailabilityChangeReplansStaleDraft(t *testing.T) {
	courses := availabilityCourses(t)
	session := Session{
		SelectedCourses: []string{"EF234304", "EF234305"},
		Draft: &FRSDraft{
			SectionsByCourse: map[string]string{"EF234304": "EF234304-A", "EF234305": "EF234305-B"},
			Valid:            true,
			Stale:            true,
		},
	}

	var output bytes.Buffer
	session.closeSection(&output, courses, []string{"EF234304-A"})
	if want := "Closed EF234304-A.\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
	want := map[string]string{"EF234304": "EF234304-B", "EF234305": "EF234305-A"}
	if session.Draft == nil || !session.Draft.Valid || session.Draft.Stale || !maps.Equal(session.Draft.SectionsByCourse, want) {
		t.Errorf("draft = %+v, want %v", session.Draft, want)
	}
}

func TestRunCloseReopenFlow(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader(
		"frs close EF234304-A\n" +
			"login Boy\ndemo-student-only\n" +
			"frs close\n" +
			"frs close EF234304-A extra\n" +
			"frs select EF234304 EF234305\n" +
			"frs plan\n" +
			"frs close EF234304-A\n" +
			"schedule draft\n" +
			"frs catalog\n" +
			"frs close EF234304-A\n" +
			"frs close EF234305-A\n" +
			"schedule draft\n" +
			"frs plan\n" +
			"frs reopen EF234304-A\n" +
			"schedule draft\n" +
			"frs catalog\n" +
			"schedule\n" +
			"logout\n" +
			"login Yudhistira\ndemo-lecturer-only\n" +
			"frs close EF234304-A\n" +
			"exit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"myits> Please sign in first: login <demo-user>\n",
		"  frs close <section> - Simulate a full class section\n",
		"  frs reopen <section> - Reopen a simulated section\n",
		"myits> Selected: EF234304, EF234305 (6 SKS).\n",
		"myits> Monday: 08:00-10:30 EF234304-A (IF-105)\nTuesday: 08:00-10:00 EF234305-B (IF-102)\n",
		"myits> Closed EF234304-A.\n" +
			"EF234304: EF234304-A (Monday 08:00-10:30) -> EF234304-B (Tuesday 08:00-10:00)\n" +
			"EF234305: EF234305-B (Tuesday 08:00-10:00) -> EF234305-A (Monday 08:00-10:30)\n" +
			"myits> [Proposed FRS Draft]\nDay | Time | Course | Section | Room\n" +
			"Monday | 08:00-10:30 | EF234305 | EF234305-A | IF-107\n" +
			"Tuesday | 08:00-10:00 | EF234304 | EF234304-B | IF-105\nmyits> ",
		"EF234304-A | Monday 08:00-10:30 | IF-105 | CLOSED",
		"EF234304-A | Monday 08:00-10:30 | IF-105 | OPEN",
		"myits> EF234304-A is already closed.\n",
		"myits> Closed EF234305-A.\nNo valid FRS draft available: all combinations of open sections have timetable conflicts.\n" +
			"myits> No valid FRS draft available. Run: frs plan\n" +
			"myits> No conflict-free schedule found for the selected courses.\n",
		"myits> Reopened EF234304-A.\nmyits> [Proposed FRS Draft]\nDay | Time | Course | Section | Room\n" +
			"Monday | 08:00-10:30 | EF234304 | EF234304-A | IF-105\n" +
			"Tuesday | 08:00-10:00 | EF234305 | EF234305-B | IF-102\nmyits> ",
		"myits> [Enrolled Timetable]\nDay | Time | Course | Section | Room\n" +
			"Monday | 08:00-10:00 | EF234302 | EF234302-A | IF-101\n" +
			"Monday | 12:30-14:10 | EF234307 | EF234307-A | IF-105\n" +
			"Wednesday | 09:40-12:10 | EF234301 | EF234301-B | IF-309\nmyits> ",
		"myits> Command available to students only.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	if count := strings.Count(got, "Usage: frs close <section>"); count != 2 {
		t.Errorf("close usage appeared %d times, want 2:\n%s", count, got)
	}
}
