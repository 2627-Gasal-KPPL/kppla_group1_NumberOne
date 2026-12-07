package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

type Role string

const (
	Student  Role = "student"
	Lecturer Role = "lecturer"
)

type Account struct {
	Username        string   `json:"username"`
	Passphrase      string   `json:"passphrase"`
	Role            Role     `json:"role"`
	Name            string   `json:"name"`
	ID              string   `json:"id"`
	Program         string   `json:"program"`
	Semester        int      `json:"semester"`
	TeachingCourses []string `json:"teaching_courses"`
}

//go:embed sample.json
var sampleJSON []byte

func LoadAccounts() ([]Account, error) {
	var sample struct {
		Accounts []Account `json:"accounts"`
	}
	if err := json.Unmarshal(sampleJSON, &sample); err != nil {
		return nil, fmt.Errorf("load demo accounts: %w", err)
	}
	return sample.Accounts, nil
}
