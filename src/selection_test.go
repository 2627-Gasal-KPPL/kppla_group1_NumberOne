package main

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func TestSelectCoursesPreservesDraftUntilSelectionChanges(t *testing.T) {
	courses, err := data.LoadCourses()
	if err != nil {
		t.Fatal(err)
	}
	selected := []string{"EF234307", "EF234302"}
	draft := &FRSDraft{SectionsByCourse: map[string]string{"EF234307": "EF234307-A", "EF234302": "EF234302-A"}, Valid: true}
	session := Session{SelectedCourses: slices.Clone(selected), Draft: draft}

	for _, codes := range [][]string{nil, {"EF234307", "UNKNOWN"}, {"EF234307", "EF234307"}, selected} {
		session.selectCourses(io.Discard, courses, codes)
		if !slices.Equal(session.SelectedCourses, selected) || session.Draft != draft || !draft.Valid || draft.Stale {
			t.Fatalf("select %v changed the existing selection or draft", codes)
		}
	}

	reordered := []string{"EF234302", "EF234307"}
	session.selectCourses(io.Discard, courses, reordered)
	if !slices.Equal(session.SelectedCourses, reordered) || !session.Draft.Stale {
		t.Fatalf("reordering did not replace the selection and mark the draft stale: %+v", session)
	}
}

func TestRunSelectCourses(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("frs select EF234307\nlogin Boy\ndemo-student-only\n" +
		"frs select EF234307 EF234302\nfrs select\nfrs select EF234307 EF234307\n" +
		"frs select EF234307 UNKNOWN\nfrs select EF234303\nexit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"myits> Please sign in first: login <demo-user>\n",
		"myits> Selected: EF234307, EF234302 (5 SKS).\n",
		"myits> Usage: frs select <code...>\n",
		"myits> Duplicate course code: EF234307.\n",
		"myits> Unknown course code: UNKNOWN.\n",
		"myits> Selected: EF234303 (4 SKS).\n",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("output missing %q:\n%s", want, &output)
		}
	}
}
