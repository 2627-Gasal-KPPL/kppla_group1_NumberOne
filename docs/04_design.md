# Design: myITS-v2

Sprint 1 defines the CLI, local sign-in, and conflict-free scheduling. Sprint 2 extends the same session and sample data with FRS simulation and export, academic records, and Classroom.

## Commands

| Command | Arguments | Allowed Roles | What it does | Example |
| --- | --- | --- | --- | --- |
| `login` | `<demo-user>` | Signed-out | Prompts for passphrase, verifies demo account, and shows role menu. | `login Boy` |
| `logout` | None | Student, Lecturer | Clears signed-in account, selection, FRS draft, and Classroom verification. | `logout` |
| `home` | None | Student | Displays student profile (name, NRP, program, semester) and available commands. | `home` |
| `frs catalog` | None | Student | Lists all courses, credits, and available/closed class sections. | `frs catalog` |
| `frs select` | `<code...>` | Student | Replaces the selection and marks an existing draft stale when the ordered list changes. | `frs select EF234307 EF234302` |
| `frs plan` | None | Student | Generates a conflict-free FRS draft from the current selection. | `frs plan` |
| `frs close` | `<section>` | Student | Marks a section closed in this session and recalculates an existing draft. | `frs close EF234304-A` |
| `frs reopen` | `<section>` | Student | Marks a section open in this session and recalculates an existing draft. | `frs reopen EF234304-A` |
| `frs export` | `<filename.txt>` | Student | Writes the current valid draft to a text file. | `frs export schedule.txt` |
| `schedule` | `[draft]` | Student | Shows enrolled timetable (`schedule`) or proposed FRS draft (`schedule draft`). | `schedule draft` |
| `grades` | `[semester\|all]` | Student | Shows the latest graded semester, a requested semester, or the cumulative transcript. | `grades 3` |
| `attendance` | None | Student | Shows attended and held sessions for enrolled courses. | `attendance` |
| `classroom` | None | Student, Lecturer | Verifies Classroom access on first use in a session, then opens the role's view. | `classroom` |
| `classroom publish` | `<course-code> <YYYY-MM-DD> <title...>` | Verified lecturer | Publishes an assignment for a course the lecturer teaches. | `classroom publish EF234307 2026-12-16 Review a pull request` |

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

### Sprint 2 Output and Validation

| Command | Example result | Rejected input or empty state |
| --- | --- | --- |
| `frs close EF234304-A` | `Closed EF234304-A.` A recalculated draft reports both section changes, including `EF234304-A (Monday 08:00-10:30) -> EF234304-B (Tuesday 08:00-10:00)`. | `Unknown section code: XYZ.` or `EF234304-A is already closed.` |
| `frs reopen EF234304-A` | `Reopened EF234304-A.` When a draft exists, recalculation can restore `EF234304-A` and `EF234305-B`. | Unknown or already-open sections leave the draft and availability as they were. |
| `frs export schedule.txt` | `Exported FRS draft to schedule.txt.` The file contains a row for each scheduled section, with the same columns as `schedule draft`. | `No valid FRS draft available. Run: frs plan` or `File already exists: schedule.txt.` An unwritable path reports its error. |
| `grades [semester\|all]` | With the sample below, `grades 3` shows `EF234307` with grade `A` and `Semester GPA: 4.00`. `grades all` combines both graded semesters and prints `Cumulative GPA: 3.70`. | `Unknown semester: 9.` for an out-of-range semester, `No grades found for semester 1.` for a valid semester with no grades, and `No grade records found.` for an empty transcript. |
| `attendance` | `[Course Attendance]` shows `EF234302` with 7 of 8 sessions attended and `87.5%`. | `No attendance records found.` when no records match the current student's enrollment. Unexpected arguments print `Usage: attendance`. |
| `classroom` as student | `[Classroom Assignments]` shows `Review a pull request` for `EF234307`, due `2026-12-16`, after publication and verification. | `No open assignments found.` when there are no open assignments for enrolled courses. |
| `classroom` as lecturer | `[Lecturer Classroom]` lists `EF234307` with its name and shows the publish command. | `No taught courses found.` when the lecturer has no course assignments. |
| `classroom publish EF234307 2026-12-16 Review a pull request` | `Published Review a pull request for EF234307 (due 2026-12-16).` | Verification, role, course ownership, a valid calendar date, and a nonblank title are required. An invalid request leaves assignments as they were. |

Grades list each course's code, name, credits, and final grade. GPA is the sum of each course's credits multiplied by its grade points, divided by the total credits. With no argument, `grades` selects the highest semester with grade records. A semester argument must be a whole number from 1 through the student's current semester.

Attendance uses attended sessions divided by held sessions, multiplied by 100 and displayed to one decimal place. A recorded course with zero held sessions shows `0 | 0 | -`. If only some enrolled courses have records, a course without a record shows `- | - | -`.

## Data Storage

Bundled sample data is loaded from `data/sample.json` at startup. Grade and attendance records are grouped by the account's `username` and joined to the catalog by `course_code`. The `enrolled` map stores section codes. Resolve each section to its parent course to determine membership for attendance and student Classroom. The lecturer's `teaching_courses` lists course codes directly and controls publishing access. The demo accounts use team members' names, fictional academic records, and public demo passphrases.

The example shows the Sprint 2 record shapes using a shortened catalog.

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
    },
    {
      "code": "EF234301",
      "name": "Pemrograman Web",
      "credits": 3,
      "sections": [
        {
          "code": "EF234301-B",
          "day": "Wednesday",
          "start": "09:40",
          "end": "12:10",
          "room": "IF-309",
          "open": true
        }
      ]
    }
  ],
  "enrolled": {
    "Boy": ["EF234301-B", "EF234302-A", "EF234307-A"]
  },
  "grades": {
    "Boy": [
      {"semester": 2, "course_code": "EF234302", "grade": "AB", "points": 3.5},
      {"semester": 3, "course_code": "EF234307", "grade": "A", "points": 4.0}
    ]
  },
  "attendance": {
    "Boy": [
      {"course_code": "EF234301", "attended": 0, "held": 0},
      {"course_code": "EF234302", "attended": 7, "held": 8},
      {"course_code": "EF234307", "attended": 8, "held": 8}
    ]
  },
  "assignments": [
    {"course_code": "EF234307", "title": "Read the sprint plan", "due_date": "2026-12-14", "open": true}
  ]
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
| Section overrides | Map from section code to open or closed | Simulated availability for the signed-in student's FRS. Unset entries use the catalog availability. |

The assignment list belongs to the CLI process. It begins with the seeded assignments and receives publications during the demo. Logout resets `Session`, including verification and section overrides, while keeping the assignment list available to the next user. Exiting the CLI discards publications made in that process.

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
- **Availability changes** apply a session override. When a draft already exists, the solver reruns for the current selection. A replacement becomes valid with `Stale = false`. If no combination works, mark the draft invalid so reopening a section can trigger another attempt. A rejected availability change leaves the session as it was.
- **Section changes** compare the course-to-section mappings when both the old and new drafts are valid for the current selection. Show the old and new sections with weekdays and times. If replanning fails, report that no valid FRS draft is available and say whether a selected course has no open sections or the remaining combinations have timetable conflicts. The enrolled timetable still uses the seeded enrollment.
- **Export** reads the same valid draft and uses the same day and time order as `schedule draft`. Create the destination exclusively so a repeated export or concurrent file creation preserves existing content. Report success after the complete text file has been written.
- **Enrolled vs. Proposed**:
  - `schedule` reads from the student's `enrolled` section codes and renders under the header `[Enrolled Timetable]`.
  - `schedule draft` reads from `Session.Draft` (only when `Draft != nil && Draft.Valid && !Draft.Stale`) and renders under the header `[Proposed FRS Draft]`.

## Classroom Verification and Publication

On the first bare `classroom` command of a signed-in session, the CLI generates a six-digit demo value for that challenge. The entry prompt immediately follows the labeled code.

```text
[Classroom Verification]
Enter the six-digit demo code to open Classroom. Type cancel to return.
Demo authenticator code: 042719
Code:
```

Leading zeros are significant. A wrong value prints `Incorrect code. Try again or type cancel.` and repeats the displayed code and entry prompt. Typing `cancel` prints `Classroom verification canceled.` and returns to the main command prompt with Classroom still locked. End of input ends the CLI session. A matching value sets `Session.ClassroomVerified` and opens the view for the account role. The challenge does not repeat on later `classroom` commands in the same signed-in session.

A direct `classroom publish` requires the lecturer role and a verified session at command execution. An unverified lecturer receives `Open Classroom and verify access before publishing.` and can run bare `classroom` to start the challenge. After verification, the command checks the course against the lecturer's `teaching_courses`, parses a calendar date in `YYYY-MM-DD` format, and takes the remaining arguments as the title. The title must contain at least one non-whitespace character.

For the demo, Yudhistira signs in, verifies Classroom, and publishes `classroom publish EF234307 2026-12-16 Review a pull request`. The CLI appends an open record to the process list. After logout, Boy signs in and completes a new verification. His enrollment in `EF234307-A` gives him access to both seeded and newly published assignments for `EF234307`. The student view filters by `open` and enrolled course and sorts by ascending due date, then course code and title for ties. The lecturer sees the courses listed in their teaching assignments.

## Code Structure

| Function | Job | Req |
| --- | --- | --- |
| `Session.login()` / `Session.logout()` | Authenticate demo account and reset session state | R11 |
| `home` case in `run()` | Display signed-in student profile and menu | R6 |
| `handleCatalog()` | List courses and sections from sample data | R1 |
| `Session.selectCourses()` | Validate the submitted codes and mark the draft stale when the ordered selection changes | R2 |
| `solvePlan()` | Backtracking solver with overlap check and deterministic order | R3 |
| `Session.showSchedule()` | Render enrolled timetable or proposed FRS draft | R7 |
| FRS availability and export handlers | Apply section overrides, recalculate the draft, and export its current rows | R4, R5 |
| Grades and attendance handlers | Join academic records to the catalog and render the signed-in student's records | R8, R9 |
| Classroom command and verification handlers | Verify the current session, route to the role's view, and validate publications | R10, R12, R13 |
