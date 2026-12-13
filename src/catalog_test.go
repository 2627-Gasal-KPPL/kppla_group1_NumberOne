package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func TestLoadCoursesSortedOrder(t *testing.T) {
	courses, err := data.LoadCourses()
	if err != nil {
		t.Fatal(err)
	}
	if len(courses) != 6 {
		t.Fatalf("len(courses) = %d, want 6", len(courses))
	}
	if courses[0].Code != "EF234301" || courses[1].Code != "EF234302" || courses[2].Code != "EF234303" || courses[3].Code != "EF234304" || courses[4].Code != "EF234305" || courses[5].Code != "EF234307" {
		t.Errorf("course order = [%s, %s, %s, %s, %s, %s], want [EF234301, EF234302, EF234303, EF234304, EF234305, EF234307]", courses[0].Code, courses[1].Code, courses[2].Code, courses[3].Code, courses[4].Code, courses[5].Code)
	}
	if len(courses[5].Sections) != 3 ||
		courses[5].Sections[0].Code != "EF234307-A" ||
		courses[5].Sections[1].Code != "EF234307-B" ||
		courses[5].Sections[2].Code != "EF234307-C" {
		t.Errorf("unexpected sections for EF234307: %+v", courses[5].Sections)
	}
}

func TestHandleCatalogEmpty(t *testing.T) {
	var output bytes.Buffer
	handleCatalog(&output, nil, nil)

	want := "No courses available in catalog.\n"
	if output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
}

func TestRunFRSCatalogAsStudent(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("login Boy\ndemo-student-only\nfrs catalog\nexit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"  frs catalog - Browse the class catalog\n",
		"EF234301 - Pemrograman Web (3 SKS)",
		"EF234301-A | Tuesday 15:30-18:00 | IF-305 | OPEN",
		"EF234301-B | Wednesday 09:40-12:10 | IF-309 | OPEN",
		"EF234301-C | Thursday 12:30-15:00 | IF-309 | OPEN",
		"EF234302 - Pemrograman Berorientasi Objek (3 SKS)",
		"EF234302-A | Monday 08:00-10:00 | IF-101 | OPEN",
		"EF234302-B | Tuesday 12:30-15:00 | IF-101 | OPEN",
		"EF234303 - Jaringan Komputer (4 SKS)",
		"EF234303-A | Thursday 12:30-15:00 | IF-105 | OPEN",
		"EF234303-B | Tuesday 15:30-18:00 | IF-105 | OPEN",
		"EF234303-C | Wednesday 12:30-15:00 | IF-105 | OPEN",
		"EF234304 - Teori Graf (3 SKS)",
		"EF234304-A | Monday 08:00-10:30 | IF-105 | OPEN",
		"EF234304-B | Tuesday 08:00-10:00 | IF-105 | OPEN",
		"EF234305 - Matematika Diskrit (3 SKS)",
		"EF234305-A | Monday 08:00-10:30 | IF-107 | OPEN",
		"EF234305-B | Tuesday 08:00-10:00 | IF-102 | OPEN",
		"EF234307 - Konsep Pengembangan Perangkat Lunak (2 SKS)",
		"EF234307-A | Monday 12:30-14:10 | IF-105 | OPEN",
		"EF234307-B | Tuesday 10:30-12:10 | IF-105 | OPEN",
		"EF234307-C | Tuesday 12:30-14:10 | IF-105 | OPEN",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q\nfull output:\n%s", want, got)
		}
	}
}

func TestRunFRSCatalogRequiresStudentRole(t *testing.T) {
	var output bytes.Buffer
	input := strings.NewReader("login Yudhistira\ndemo-lecturer-only\nfrs catalog\nexit\n")
	if err := run(input, &output); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(output.String(), "Command available to students only.") {
		t.Errorf("expected student role error, got:\n%s", output.String())
	}
}
