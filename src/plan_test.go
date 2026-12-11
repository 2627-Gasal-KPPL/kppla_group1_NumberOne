package main

import (
	"bytes"
	"maps"
	"strings"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func TestSolvePlanUsesSelectionAndSectionOrder(t *testing.T) {
	courses := []data.Course{
		{Code: "EF234304", Sections: []data.Section{
			{Code: "EF234304-B", Day: "Tuesday", Start: "08:00", End: "10:00", Open: true},
			{Code: "EF234304-A", Day: "Monday", Start: "08:00", End: "10:30", Open: true},
		}},
		{Code: "EF234305", Sections: []data.Section{
			{Code: "EF234305-B", Day: "Tuesday", Start: "08:00", End: "10:00", Open: true},
			{Code: "EF234305-A", Day: "Monday", Start: "08:00", End: "10:30", Open: true},
		}},
	}

	tests := []struct {
		name     string
		selected []string
		want     map[string]string
	}{
		{
			name:     "EF234304 first",
			selected: []string{"EF234304", "EF234305"},
			want:     map[string]string{"EF234304": "EF234304-A", "EF234305": "EF234305-B"},
		},
		{
			name:     "EF234305 first",
			selected: []string{"EF234305", "EF234304"},
			want:     map[string]string{"EF234304": "EF234304-B", "EF234305": "EF234305-A"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := solvePlan(courses, test.selected, nil)
			if !ok {
				t.Fatalf("solvePlan reported no valid schedule for %v", test.selected)
			}
			if !maps.Equal(got, test.want) {
				t.Errorf("solvePlan = %v, want %v", got, test.want)
			}
		})
	}
}

func TestSolvePlanBacktracksAndAllowsBackToBackSections(t *testing.T) {
	courses := []data.Course{
		{Code: "AAA", Sections: []data.Section{
			{Code: "AAA-B", Day: "Monday", Start: "13:00", End: "15:00", Open: true},
			{Code: "AAA-A", Day: "Monday", Start: "08:00", End: "10:00", Open: true},
		}},
		{Code: "BBB", Sections: []data.Section{
			{Code: "BBB-A", Day: "Monday", Start: "09:00", End: "11:00", Open: true},
		}},
		{Code: "CCC", Sections: []data.Section{
			{Code: "CCC-A", Day: "Monday", Start: "11:00", End: "12:00", Open: true},
		}},
	}

	got, ok := solvePlan(courses, []string{"AAA", "BBB", "CCC"}, nil)
	if !ok {
		t.Fatal("solvePlan reported no valid schedule")
	}
	want := map[string]string{"AAA": "AAA-B", "BBB": "BBB-A", "CCC": "CCC-A"}
	if !maps.Equal(got, want) {
		t.Errorf("solvePlan = %v, want %v (backtrack past AAA-A, then allow BBB-A/CCC-A back-to-back)", got, want)
	}
}

func TestSolvePlanSkipsClosedSections(t *testing.T) {
	courses := []data.Course{
		{Code: "AAA", Sections: []data.Section{
			{Code: "AAA-A", Day: "Monday", Start: "08:00", End: "10:00", Open: false},
			{Code: "AAA-B", Day: "Tuesday", Start: "08:00", End: "10:00", Open: true},
		}},
		{Code: "BBB", Sections: []data.Section{
			{Code: "BBB-A", Day: "Tuesday", Start: "10:00", End: "12:00", Open: true},
		}},
	}

	got, ok := solvePlan(courses, []string{"AAA", "BBB"}, nil)
	if !ok {
		t.Fatal("solvePlan reported no valid schedule")
	}
	want := map[string]string{"AAA": "AAA-B", "BBB": "BBB-A"}
	if !maps.Equal(got, want) {
		t.Errorf("solvePlan = %v, want %v", got, want)
	}
}

func TestSolvePlanRejectsImpossibleSelections(t *testing.T) {
	overlapping := []data.Course{
		{Code: "AAA", Sections: []data.Section{
			{Code: "AAA-A", Day: "Monday", Start: "08:00", End: "10:00", Open: true},
		}},
		{Code: "BBB", Sections: []data.Section{
			{Code: "BBB-A", Day: "Monday", Start: "09:00", End: "11:00", Open: true},
		}},
	}
	if got, ok := solvePlan(overlapping, []string{"AAA", "BBB"}, nil); ok {
		t.Errorf("solvePlan = %v, want no schedule for overlapping sections", got)
	}

	closed := []data.Course{
		{Code: "AAA", Sections: []data.Section{
			{Code: "AAA-A", Day: "Monday", Start: "08:00", End: "10:00", Open: false},
		}},
	}
	if got, ok := solvePlan(closed, []string{"AAA"}, nil); ok {
		t.Errorf("solvePlan = %v, want no schedule when every section is closed", got)
	}

	known := []data.Course{{Code: "AAA", Sections: []data.Section{
		{Code: "AAA-A", Day: "Monday", Start: "08:00", End: "10:00", Open: true},
	}}}
	if got, ok := solvePlan(known, []string{"AAA", "UNKNOWN"}, nil); ok {
		t.Errorf("solvePlan = %v, want no schedule for an unknown course", got)
	}
}

func TestRunPlanDisplaysDraftByDayAndFeedsSchedule(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("frs plan\nlogin Boy\ndemo-student-only\nfrs plan\n" +
		"frs select EF234307 EF234302\nfrs plan\nschedule draft\n" +
		"frs select EF234303\nschedule draft\nfrs plan\n" +
		"frs plan extra\nexit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"myits> Please sign in first: login <demo-user>\n",
		"myits> No courses selected. Run: frs select <code...>\n",
		"Monday: 08:00-10:00 EF234302-A (IF-101), 12:30-14:10 EF234307-A (IF-105)\n",
		"myits> [Proposed FRS Draft]\nDay | Time | Course | Section | Room\n" +
			"Monday | 08:00-10:00 | EF234302 | EF234302-A | IF-101\n" +
			"Monday | 12:30-14:10 | EF234307 | EF234307-A | IF-105\n",
		"myits> Selected: EF234303 (4 SKS).\n" +
			"myits> No valid FRS draft available. Run: frs plan\n" +
			"myits> Thursday: 12:30-15:00 EF234303-A (IF-105)\n",
		"myits> Usage: frs plan\n",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("output missing %q:\n%s", want, output.String())
		}
	}
}

func TestPlanFailureLeavesNoValidDraft(t *testing.T) {
	courses := []data.Course{
		{Code: "AAA", Sections: []data.Section{
			{Code: "AAA-A", Day: "Monday", Start: "08:00", End: "10:00", Open: true},
		}},
		{Code: "BBB", Sections: []data.Section{
			{Code: "BBB-A", Day: "Monday", Start: "09:00", End: "11:00", Open: true},
		}},
	}
	session := Session{
		SelectedCourses: []string{"AAA", "BBB"},
		Draft:           &FRSDraft{SectionsByCourse: map[string]string{"OLD": "OLD-A"}, Valid: true},
	}

	var output bytes.Buffer
	session.planCourses(&output, courses)
	if session.Draft == nil || session.Draft.Valid {
		t.Errorf("conflicting plan should keep an invalid draft for availability changes: %+v", session.Draft)
	}
	if want := "No conflict-free schedule found for the selected courses.\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}

	session.SelectedCourses = nil
	session.Draft = &FRSDraft{Valid: true}
	output.Reset()
	session.planCourses(&output, courses)
	if session.Draft != nil {
		t.Errorf("empty selection kept a draft: %+v", session.Draft)
	}
	if want := "No courses selected. Run: frs select <code...>\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
}
