# myITS-v2 use cases

![Use-case diagram showing Student, Lecturer, and their available portal actions](use_case_diagram.png)

The Student and Lecturer are fictional accounts. Both roles sign in before using protected commands and complete the Classroom demo code prompt once per signed-in session. Publishing an assignment changes the shared data in the running CLI, so the student can see it after a role switch.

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

1. The student enters `frs select EF234307 EF234302`.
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

## UC04 Simulate a section closing or reopening

- **Actor** Student
- **Requirement** R4
- **Precondition** The student is signed in and has planned `EF234304 EF234305` with the bundled catalog.

1. The student runs `frs close EF234304-A` to simulate a full section.
2. The CLI marks the section closed and recalculates the current FRS draft if one exists.
3. The CLI reports that Teori Graf moved from `EF234304-A` to `EF234304-B` and Matematika Diskrit moved from `EF234305-B` to `EF234305-A`. The student can run `frs reopen EF234304-A` to restore the original options.

**Alternate flow** An unknown code or repeated state change gets a clear message. If no combination works after a valid closure, the existing draft becomes invalid.

## UC05 Export the FRS draft

- **Actor** Student
- **Requirement** R5
- **Precondition** The current session contains a valid FRS draft.

1. The student runs `frs export schedule.txt`.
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
