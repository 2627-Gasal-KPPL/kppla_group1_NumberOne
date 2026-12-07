# Design: myITS-v2

This document specifies the Sprint 1 CLI design, shared sample data, in-process session state, and conflict-free scheduling rules before implementation.

## Commands

| Command | Arguments | Allowed Roles | What it does | Example |
| --- | --- | --- | --- | --- |
| `login` | `<demo-user>` | Signed-out | Prompts for passphrase, verifies demo account, and shows role menu. | `login Boy` |
| `logout` | None | Student, Lecturer | Clears signed-in account, selection, FRS draft, and Classroom verification. | `logout` |
| `home` | None | Student | Displays student profile (name, NRP, program, semester) and available commands. | `home` |
| `frs catalog` | None | Student | Lists all courses, credits, and available/closed class sections. | `frs catalog` |
| `frs select` | `<code...>` | Student | Replaces the selection and marks an existing draft stale when the ordered list changes. | `frs select EF234307 EF234302` |
| `frs plan` | None | Student | Generates a conflict-free FRS draft from the current selection. | `frs plan` |
| `schedule` | `[draft]` | Student | Shows enrolled timetable (`schedule`) or proposed FRS draft (`schedule draft`). | `schedule draft` |

### Command Output Examples and Error Behavior

Student-only commands reject signed-out users with `Please sign in first: login <demo-user>` and signed-in lecturers with `Command available to students only.`

- **`login <demo-user>`**
  - *Success*: Prompts `Passphrase: `, prints `Signed in as Boy Steven Benaya Aritonang (student).` and the role menu.
  - *Error*: Unknown user or wrong passphrase prints `Invalid credentials.` and keeps the user signed out. Missing argument prints `Usage: login <demo-user>`. When already signed in, prints `Already signed in as <username>. Run logout first.`
- **`logout`**
  - *Success*: Prints `Signed out.` and resets session state.
  - *Error*: When signed out, prints `You are not signed in.`
- **`home`**
  - *Success*: Prints student name, ID, study program, current semester, and student commands (e.g., `Boy Steven Benaya Aritonang (0000000001) - Informatics, Semester 3`).
  - *Error*: Returns the standard signed-out or role error.
- **`frs catalog`**
  - *Success*: Prints each course (`EF234307 - Konsep Pengembangan Perangkat Lunak (2 SKS)`) and its sections (e.g., `EF234307-A | Monday 12:30-14:10 | IF-105 | OPEN`).
  - *Error*: Empty catalog prints `No courses available in catalog.` Unauthorized roles get the standard role error.
- **`frs select <code...>`**
  - *Success*: Prints accepted courses and total credits (e.g., `Selected: EF234307, EF234302 (5 SKS).`).
  - *Error*: Empty input, unknown course code, or duplicate code prints a clear error (e.g., `Unknown course code: XYZ.`) and **preserves** the previous selection and draft.
- **`frs plan`**
  - *Success*: Prints the chosen section per selected course, grouped by weekday (e.g., `Monday: 08:00-10:00 EF234302-A (IF-101), 12:30-14:10 EF234307-A (IF-105)`).
  - *Error*: Empty selection prints `No courses selected. Run: frs select <code...>`. If no non-overlapping combination exists, prints `No conflict-free schedule found for the selected courses.` and leaves no valid draft.
- **`schedule [draft]`**
  - *Success*: `schedule` prints `[Enrolled Timetable]` sorted by weekday and start time (e.g., `Monday | 12:30-14:10 | EF234307-A | IF-105`); `schedule draft` prints `[Proposed FRS Draft]` with the same columns.
  - *Error*: `schedule` with no enrolled sections prints `No enrolled classes found.` `schedule draft` with no draft, a stale draft, or an invalid draft prints `No valid FRS draft available. Run: frs plan`. Any other argument prints `Usage: schedule [draft]`.

## Data Storage

Bundled sample data is loaded from `data/sample.json` at startup. Accounts, courses, class sections, and the enrolled timetable are linked using stable codes (`username`, `course_code`, `section_code`). The demo accounts use team members' names, fictional academic records, and public demo passphrases.

```json
{
  "accounts": [
    {
      "username": "Boy",
      "passphrase": "demo-student-only",
      "role": "student",
      "name": "Boy Steven Benaya Aritonang",
      "id": "0000000001",
      "program": "Informatics",
      "semester": 3
    },
    {
      "username": "Yudhistira",
      "passphrase": "demo-lecturer-only",
      "role": "lecturer",
      "name": "Yudhistira Eka Pratama",
      "id": "0000000000001",
      "teaching_courses": ["EF234307"]
    }
  ],
  "courses": [
    {
      "code": "EF234307",
      "name": "Konsep Pengembangan Perangkat Lunak",
      "credits": 2,
      "sections": [
        {
          "code": "EF234307-A",
          "day": "Monday",
          "start": "12:30",
          "end": "14:10",
          "room": "IF-105",
          "open": true
        },
        {
          "code": "EF234307-B",
          "day": "Tuesday",
          "start": "10:30",
          "end": "12:10",
          "room": "IF-105",
          "open": true
        },
        {
          "code": "EF234307-C",
          "day": "Tuesday",
          "start": "12:30",
          "end": "14:10",
          "room": "IF-105",
          "open": true
        }
      ]
    },
    {
      "code": "EF234302",
      "name": "Pemrograman Berorientasi Objek",
      "credits": 3,
      "sections": [
        {
          "code": "EF234302-A",
          "day": "Monday",
          "start": "08:00",
          "end": "10:00",
          "room": "IF-101",
          "open": true
        }
      ]
    }
  ],
  "enrolled": {
    "Boy": ["EF234307-A"]
  }
}
```

## Process Session State

The running CLI process maintains an in-memory `Session` struct (reset on `logout` or process exit):

| Field | Type | Purpose |
| --- | --- | --- |
| `Account` | `*Account` | Currently signed-in user (`nil` when signed out). |
| `SelectedCourses` | `[]string` | Ordered list of selected course codes from `frs select`. |
| `Draft` | `*FRSDraft` | Current proposed section mapping (`course_code -> section_code`) and `Stale` / `Valid` flags. |
| `ClassroomVerified` | `bool` | Whether the current signed-in session has passed the 6-digit Classroom code check. |

## Scheduling and Overlap Rules

- **Overlap definition**: Two sections overlap if and only if they are on the **same weekday** and their time ranges intersect: `startA < endB && startB < endA` (using 24-hour `HH:MM` times).
- **Back-to-back classes**: Valid. If one class ends at `10:00` and another starts at `10:00` on the same day, `10:00 < 10:00` is `false`, so they do **not** overlap.
- **Repeatable section order**:
  1. Courses are processed in the order given in `SelectedCourses`.
  2. Within each course, open sections (`open == true`) are tried in catalog order (sorted by `section.code` ascending).
  3. The solver picks the first valid combination found by backtracking, ensuring deterministic output across runs.

### Class Closure Demo (S2-03)

1. Run `frs select EF234304 EF234305` to select Teori Graf and Matematika Diskrit. The A sections overlap on Monday from 08:00 to 10:30, and the B sections overlap on Tuesday from 08:00 to 10:00.
2. With all four sections open, `frs plan` should pick `EF234304-A` and `EF234305-B`.
3. Run `frs close EF234304-A`. The recalculated draft should pick `EF234304-B` and `EF234305-A`.
4. Run `frs reopen EF234304-A` to restore the original draft.

## Draft Lifecycle and Timetable Views

- **Selection changes**: After validation, `frs select` compares the submitted codes with `SelectedCourses` in order. The same codes in the same order preserve the current selection and draft. A change to the codes or their order replaces `SelectedCourses` and marks any existing draft as **stale** (`Draft.Stale = true`). Invalid `frs select` calls preserve both the selection and the draft.
- **Enrolled vs. Proposed**:
  - `schedule` reads from the student's `enrolled` section codes and renders under the header `[Enrolled Timetable]`.
  - `schedule draft` reads from `Session.Draft` (only when `Draft != nil && Draft.Valid && !Draft.Stale`) and renders under the header `[Proposed FRS Draft]`.

## Code Structure

| Function | Job | Req |
| --- | --- | --- |
| `handleLogin()` / `handleLogout()` | Authenticate demo account and reset session state | R11 |
| `handleHome()` | Display signed-in student profile and menu | R6 |
| `handleCatalog()` | List courses and sections from sample data | R1 |
| `handleSelect()` | Validate the submitted codes and mark the draft stale when the ordered selection changes | R2 |
| `solvePlan()` | Backtracking solver with overlap check and deterministic order | R3 |
| `handleSchedule()` | Render enrolled timetable or proposed FRS draft | R7 |
