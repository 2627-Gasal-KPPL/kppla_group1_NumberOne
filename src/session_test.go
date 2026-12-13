package main

import (
	"io"
	"testing"

	"github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/data"
)

func TestLogoutClearsSession(t *testing.T) {
	session := Session{
		Account:           &data.Account{Username: "Boy", Role: data.Student},
		SelectedCourses:   []string{"EF234307"},
		Draft:             &FRSDraft{SectionsByCourse: map[string]string{"EF234307": "EF234307-A"}, Valid: true},
		SectionOverrides:  map[string]bool{"EF234307-A": false},
		ClassroomVerified: true,
	}
	session.logout(io.Discard)

	if session.Account != nil || session.SelectedCourses != nil || session.Draft != nil || session.SectionOverrides != nil || session.ClassroomVerified {
		t.Fatal("logout left authenticated session data behind")
	}
}
