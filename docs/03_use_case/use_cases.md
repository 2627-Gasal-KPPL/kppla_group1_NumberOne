# myITS-v2 use cases

![Use-case diagram showing Student, Lecturer, and their available portal actions](use_case_diagram.png)

The Student and Lecturer are fictional accounts. Both roles sign in before using protected commands and complete the Classroom demo code prompt once per signed-in session. Publishing an assignment changes the shared data in the running CLI, so the student can see it after a role switch.

## Use-case summary

| ID | Actor | Goal | Main flow and result | Alternate flow |
| --- | --- | --- | --- | --- |
| [UC01](#uc01-browse-the-class-catalog) | Student | Browse the class catalog | Run `frs catalog`. The CLI shows course and section codes, credits, day, time, and room. | If the catalog is empty, the CLI reports that there are no courses. |
| [UC02](#uc02-select-courses) | Student | Replace the course selection | Run `frs select <code...>`. The CLI saves the valid selection, shows total credits, and marks an existing draft stale if the selection changes. | Empty input, unknown codes, and duplicates leave the prior selection and draft in place. |
| [UC03](#uc03-generate-an-frs-draft) | Student | Generate a conflict-free draft | Run `frs plan` after selecting courses. The CLI chooses one open section per course and displays the draft by day. | An empty selection prompts the student to select courses. An impossible combination leaves no valid draft. |
| [UC04](#uc04-simulate-a-section-closing-or-reopening) | Student | Simulate a section closing or reopening | Run `frs close <section>` or `frs reopen <section>`. The CLI updates availability, recalculates an existing draft, and reports changes. | An unknown or repeated change is rejected. If no combination works after a valid change, the draft becomes invalid. |
| [UC05](#uc05-export-the-frs-draft) | Student | Export the current FRS draft | Run `frs export schedule.txt` in the local CLI. A valid draft is written with each class's course, section, day, time, and room. | The CLI rejects missing, stale, or invalid drafts and keeps existing files intact. |
| [UC06](#uc06-view-the-student-home) | Student | View the demo profile | Run `home` after signing in. The CLI shows the student's name, ID, study program, semester, and available commands. | A signed-out user is prompted to sign in. |
| [UC07](#uc07-view-a-timetable) | Student | View the enrolled or proposed timetable | Run `schedule` for enrolled classes or `schedule draft` for the current FRS plan. The CLI sorts the chosen timetable by day and start time. | The CLI shows an empty state for no enrolled classes and rejects an unavailable draft. |
| [UC08](#uc08-view-grades-or-transcript) | Student | View grades or the transcript | Run `grades`, `grades <semester>`, or `grades all`. The CLI shows the latest semester, the requested semester, or the transcript with a credit-weighted GPA. | An unknown semester and a semester with no grades produce distinct messages. |
| [UC09](#uc09-view-attendance) | Student | View course attendance | Run `attendance`. The CLI shows attended sessions, held sessions, and attendance percentages for enrolled courses. | Zero held sessions show a placeholder. An empty record shows an empty state. |
| [UC10](#uc10-view-classroom-assignments) | Student | View open Classroom assignments | Run `classroom`. After verification, the CLI lists open assignments for enrolled courses in due-date order. | An unverified session starts UC12. If no assignments match, the CLI shows an empty state. |
| [UC11](#uc11-sign-in-or-out) | Student, Lecturer | Start or end an account session | Run `login <demo-user>` and enter the passphrase to open the role's menu. Run `logout` to clear the account session. | Invalid credentials leave the user signed out. Protected commands check the current identity and role. |
| [UC12](#uc12-verify-classroom-access) | Student, Lecturer | Unlock Classroom for the current session | Open `classroom` and enter the six-digit code above the prompt. The CLI opens the view for the current role. | An incorrect code allows a retry. Cancelling leaves Classroom locked. |
| [UC13](#uc13-view-courses-and-publish-an-assignment) | Lecturer | Publish an assignment for a taught course | Verify Classroom and run `classroom publish <course-code> <YYYY-MM-DD> <title...>`. An enrolled student can see the assignment in the same running CLI. | A wrong role, unverified session, unassigned course, invalid date, or blank title is rejected. |

## UC01 Browse the class catalog

- **Actor** Student
- **Requirement** R1
- **Precondition** The student is signed in.

1. The student runs `frs catalog`.
2. The CLI lists the courses and available section details, including credits, times, and rooms.
3. The student can use the displayed course or section codes in other FRS commands.

**Alternate flow** When the catalog has no records, the CLI reports an empty catalog and returns to the prompt.

## UC02 Select courses

- **Actor** Student
- **Requirement** R2
- **Precondition** The student is signed in and has course codes from the catalog.

1. The student enters `frs select <class1> <class2> ... <classn>` (e.g. `frs select EF234307 EF234302`).
2. The CLI checks each code against the catalog and checks for duplicates.
3. It replaces the selection, displays the accepted courses and total credits, and marks any previous draft stale if the selection changed.

**Alternate flow** Empty input, an unknown code, or a duplicate produces an error. The previous selection and draft are retained.

## UC03 Generate an FRS draft

- **Actor** Student
- **Requirement** R3
- **Precondition** The student is signed in and has selected courses.

1. The student runs `frs plan`.
2. The planner checks the available sections and chooses one per course without any time overlap on the same day.
3. The CLI stores the valid draft for the current session and shows it by weekday.

**Alternate flow** An empty selection prompts the student to select courses. If no combination works, the CLI reports the conflict and leaves no valid draft.

## UC04 Close or reopen section

- **Actor** Student
- **Requirement** R4
- **Precondition** The student is signed in and has planned multiple courses with the bundled catalog.

1. The student runs `frs close <section>` (e.g. `EF234304-A`) to close a section or `frs reopen <section>` to reopen a section.
2. The CLI marks the section as the student requested and recalculates the current FRS draft if one exists.
3. The CLI lists which courses changed sections and times due to the recalculation.

**Alternate flow** An unknown code or repeated state change gets a clear message. If no combination works after a valid closure, the existing draft becomes invalid.

## UC05 Export the FRS draft

- **Actor** Student
- **Requirement** R5
- **Precondition** The current session contains a valid FRS draft.

1. The student runs `frs export <filename>`.
2. The CLI writes each course, section, day, time, and room to the text file.
3. It reports the output location.

**Alternate flow** The CLI rejects a missing, stale, or invalid draft. An existing file or an unwritable path produces an error without overwriting the file.

## UC06 View the student home

- **Actor** Student
- **Requirement** R6
- **Precondition** The student is signed in.

1. The student runs `home`.
2. The CLI shows the student's demo name, ID, study program, semester, and available commands.

**Alternate flow** A signed-out user runs `home` and receives a sign-in instruction before any profile data is displayed.

## UC07 View a timetable

- **Actor** Student
- **Requirement** R7
- **Precondition** The student is signed in.

1. The student runs `schedule` for enrolled classes or `schedule draft` for the current FRS plan.
2. The CLI labels the selected view and lists its classes by weekday and start time.

**Alternate flow** If the selected timetable is empty or the draft is missing or stale, the CLI explains why there is no timetable to display.

## UC08 View grades or transcript

- **Actor** Student
- **Requirement** R8
- **Precondition** The student is signed in.

1. The student runs `grades`, `grades <semester>`, or `grades all`.
2. The CLI selects the latest graded semester, the requested semester, or the full academic record.
3. It lists the courses, credits, and grades, and displays the appropriate credit-weighted GPA.

**Alternate flow** An unknown semester and a semester with no grades each produce an explanatory message.

## UC09 View attendance

- **Actor** Student
- **Requirement** R9
- **Precondition** The student is signed in.

1. The student runs `attendance`.
2. The CLI shows sessions attended and held for each enrolled course and calculates the attendance percentage.

**Alternate flow** A course with no held sessions shows a placeholder for the percentage. An empty attendance record shows an empty state.

## UC10 View Classroom assignments

- **Actor** Student
- **Requirement** R10
- **Precondition** The student is signed in and has completed Classroom verification in this session.

1. The student runs `classroom`.
2. The CLI lists open assignments from enrolled courses by due date, with the course code and assignment title.
3. Published assignments in the running demo appear alongside relevant seeded assignments.

**Alternate flow** A student with no matching assignments receives an empty-state message. An unverified session moves to UC12 before showing assignments.

## UC11 Sign in or out

- **Actors** Student and Lecturer
- **Requirement** R11
- **Precondition** The user has a local demo account.

1. The user supplies their demo username with `login <demo-user>` and enters the demo passphrase.
2. The CLI verifies the credentials and opens the menu for the account's role.
3. The user runs `logout` to clear the authenticated session, Classroom verification, and any active student selection or draft.

**Alternate flow** Invalid credentials keep the user signed out. A protected command checks the current identity and role and rejects unauthorized access.

## UC12 Verify Classroom access

- **Actors** Student and Lecturer
- **Requirement** R12
- **Precondition** The user is signed in and has not verified Classroom in this session.

1. The user runs `classroom`.
2. The CLI prints the Classroom heading and instructions, then displays a six-digit demo code directly above the entry prompt.
3. The user enters the matching code. The CLI verifies the session and opens the view for the signed-in role.

**Alternate flow** An incorrect code leaves Classroom locked and allows a retry. Cancelling leaves verification incomplete. A new session requires verification again.

## UC13 View courses and publish an assignment

- **Actor** Lecturer
- **Requirement** R13
- **Precondition** The lecturer is signed in and has completed Classroom verification.

1. The lecturer opens Classroom and sees the courses they teach.
2. They choose a taught course and enter an assignment title and due date.
3. The CLI validates the data and saves the assignment in the current application session.
4. An enrolled student signs in, verifies Classroom, and sees the published assignment.

**Alternate flow** A blank title, invalid date, unassigned course, wrong role, or unverified session is rejected without adding an assignment.
