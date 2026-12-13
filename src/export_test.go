package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

const (
	exportedAB = `[Proposed FRS Draft]
Day | Time | Course | Section | Room
Monday | 08:00-10:30 | EF234304 | EF234304-A | IF-105
Tuesday | 08:00-10:00 | EF234305 | EF234305-B | IF-102
`
	exportedBA = `[Proposed FRS Draft]
Day | Time | Course | Section | Room
Monday | 08:00-10:30 | EF234305 | EF234305-A | IF-107
Tuesday | 08:00-10:00 | EF234304 | EF234304-B | IF-105
`
)

func exportCourses(t *testing.T) []data.Course {
	t.Helper()
	courses, err := data.LoadCourses()
	if err != nil {
		t.Fatal(err)
	}
	return courses
}

func exportSession() Session {
	return Session{
		SelectedCourses: []string{"EF234304", "EF234305"},
		Draft: &FRSDraft{
			SectionsByCourse: map[string]string{"EF234304": "EF234304-A", "EF234305": "EF234305-B"},
			Valid:            true,
		},
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("file %s = %q, want %q", path, got, want)
	}
}

func assertNoFile(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("file %s exists or stat failed with %v", path, err)
	}
}

func TestExportDraftMatchesScheduleDraft(t *testing.T) {
	courses := exportCourses(t)
	session := exportSession()
	path := filepath.Join(t.TempDir(), "schedule.txt")

	var output bytes.Buffer
	session.exportDraft(&output, courses, []string{path})
	if want := "Exported FRS draft to " + path + ".\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
	assertFileContent(t, path, exportedAB)

	var schedule bytes.Buffer
	session.showSchedule(&schedule, []string{"draft"}, courses, nil)
	if schedule.String() != exportedAB {
		t.Errorf("schedule draft = %q, want %q", schedule.String(), exportedAB)
	}
}

func TestExportDraftUsesReplannedDraft(t *testing.T) {
	courses := exportCourses(t)
	session := exportSession()
	var closeOutput bytes.Buffer
	session.closeSection(&closeOutput, courses, []string{"EF234304-A"})

	path := filepath.Join(t.TempDir(), "schedule.txt")
	var output bytes.Buffer
	session.exportDraft(&output, courses, []string{path})
	if want := "Exported FRS draft to " + path + ".\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
	assertFileContent(t, path, exportedBA)
}

func TestExportDraftRejectsUnavailableDraft(t *testing.T) {
	courses := exportCourses(t)
	tests := []struct {
		name    string
		session Session
	}{
		{"no draft", Session{}},
		{"stale draft", Session{Draft: &FRSDraft{
			SectionsByCourse: map[string]string{"EF234304": "EF234304-A"},
			Valid:            true,
			Stale:            true,
		}}},
		{"invalid draft", Session{Draft: &FRSDraft{
			SectionsByCourse: map[string]string{"EF234304": "EF234304-A"},
			Valid:            false,
		}}},
		{"empty draft", Session{Draft: &FRSDraft{SectionsByCourse: map[string]string{}, Valid: true}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			session := test.session
			path := filepath.Join(t.TempDir(), "schedule.txt")
			var output bytes.Buffer
			session.exportDraft(&output, courses, []string{path})
			if want := "No valid FRS draft available. Run: frs plan\n"; output.String() != want {
				t.Errorf("output = %q, want %q", output.String(), want)
			}
			assertNoFile(t, path)
		})
	}
}

func TestExportDraftRejectsDraftInvalidatedByClose(t *testing.T) {
	courses := exportCourses(t)
	session := exportSession()
	var closeOutput bytes.Buffer
	session.closeSection(&closeOutput, courses, []string{"EF234304-A"})
	session.closeSection(&closeOutput, courses, []string{"EF234305-A"})
	if session.Draft == nil || session.Draft.Valid {
		t.Fatalf("draft = %+v, want an invalid draft", session.Draft)
	}

	path := filepath.Join(t.TempDir(), "schedule.txt")
	var output bytes.Buffer
	session.exportDraft(&output, courses, []string{path})
	if want := "No valid FRS draft available. Run: frs plan\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
	assertNoFile(t, path)
}

func TestExportDraftPreservesExistingFile(t *testing.T) {
	courses := exportCourses(t)
	path := filepath.Join(t.TempDir(), "schedule.txt")
	if err := os.WriteFile(path, []byte("keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	session := exportSession()
	session.exportDraft(&output, courses, []string{path})
	if want := "File already exists: " + path + ".\n"; output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
	assertFileContent(t, path, "keep\n")
}

func TestExportDraftUsage(t *testing.T) {
	courses := exportCourses(t)
	path := filepath.Join(t.TempDir(), "schedule.txt")
	tests := []struct {
		name string
		args []string
	}{
		{"no filename", nil},
		{"extra argument", []string{path, "extra"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			session := Session{}
			session.exportDraft(&output, courses, test.args)
			if want := "Usage: frs export <filename.txt>\n"; output.String() != want {
				t.Errorf("output = %q, want %q", output.String(), want)
			}
		})
	}
	assertNoFile(t, path)
}

func TestExportDraftReportsWriteError(t *testing.T) {
	courses := exportCourses(t)
	path := filepath.Join(t.TempDir(), "missing", "schedule.txt")

	var output bytes.Buffer
	session := exportSession()
	session.exportDraft(&output, courses, []string{path})
	prefix := "Could not write " + path + ": "
	if !strings.HasPrefix(output.String(), prefix) || !strings.HasSuffix(output.String(), ".\n") {
		t.Errorf("output = %q, want prefix %q and trailing period", output.String(), prefix)
	}
	assertNoFile(t, path)
}

func TestRunExportIntegration(t *testing.T) {
	t.Setenv(webTerminalBindEnv, "")
	if err := os.Unsetenv(webTerminalBindEnv); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	var output bytes.Buffer
	input := strings.NewReader(
		"frs export schedule.txt\n" +
			"login Boy\ndemo-student-only\n" +
			"frs export\n" +
			"frs export schedule.txt extra\n" +
			"frs select EF234304 EF234305\n" +
			"frs plan\n" +
			"frs export schedule.txt\n" +
			"frs export schedule.txt\n" +
			"logout\n" +
			"login Yudhistira\ndemo-lecturer-only\n" +
			"frs export lecturer.txt\n" +
			"exit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"myits> Please sign in first: login <demo-user>\n",
		"  frs export <filename.txt> - Export the current FRS draft\n",
		"myits> Exported FRS draft to schedule.txt.\n",
		"myits> File already exists: schedule.txt.\n",
		"myits> Command available to students only.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
	if count := strings.Count(got, "Usage: frs export <filename.txt>"); count != 2 {
		t.Errorf("export usage appeared %d times, want 2:\n%s", count, got)
	}
	assertFileContent(t, "schedule.txt", exportedAB)
	if _, err := os.Stat("lecturer.txt"); !os.IsNotExist(err) {
		t.Errorf("lecturer export created a file or stat failed with %v", err)
	}
}

func TestRunExportUnavailableInWebTerminal(t *testing.T) {
	t.Setenv(webTerminalBindEnv, "127.0.0.1")
	t.Chdir(t.TempDir())

	var output bytes.Buffer
	input := strings.NewReader(
		"login Boy\ndemo-student-only\n" +
			"frs select EF234304 EF234305\n" +
			"frs plan\n" +
			"frs\n" +
			"frs export schedule.txt\n" +
			"schedule draft\n" +
			"exit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	if !strings.Contains(got, "myits> FRS export is available only in the local CLI.\n") {
		t.Errorf("expected local CLI instruction, got:\n%s", got)
	}
	if strings.Contains(got, exportCommand) {
		t.Errorf("web terminal advertised file export:\n%s", got)
	}
	if !strings.Contains(got, exportedAB) {
		t.Errorf("expected the current draft in the web terminal, got:\n%s", got)
	}
	assertNoFile(t, "schedule.txt")
}
