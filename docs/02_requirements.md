# myITS-v2 requirements

myITS-v2 is a local Go CLI for two fictional users. A student plans and reviews academic work. A lecturer checks the courses they teach and publishes assignments. The CLI uses sample data, and a Classroom assignment published during a session stays available when users switch accounts in that same running process.

## Functional requirements

| ID | Actor | Requirement | Observable result |
| --- | --- | --- | --- |
| R1 | Student | Browse the class catalog. | `frs catalog` lists course codes, names, credits, and each section's code, day, time, and room. |
| R2 | Student | Replace the current course selection. | `frs select <code...>` lists the accepted courses and total credits. Empty input, unknown codes, or duplicates leave the previous selection and draft intact. Changing the selection makes the previous draft stale. |
| R3 | Student | Generate a conflict-free FRS draft. | `frs plan` chooses one available section per selected course. Same-day time ranges cannot overlap, and a class may start when another ends. Empty selections and impossible combinations produce distinct messages. |
| R4 | Student | Simulate a section closing or reopening. | `frs close <section>` and `frs reopen <section>` update availability and recompute an existing draft. The CLI reports changed sections or indicates that no valid draft remains. |
| R5 | Student | Export a valid FRS draft to a text file. | `frs export <filename.txt>` writes the course, section, day, time, and room for each entry. A missing, stale, or invalid draft is rejected. Existing files are preserved. |
| R6 | Student | View the signed-in student home. | `home` displays the demo student's name, student ID, study program, semester, and available commands. |
| R7 | Student | View the enrolled timetable or the current FRS draft. | `schedule` lists enrolled sections by day and start time. `schedule draft` shows the valid proposed sections with the same columns, or a message when no valid draft is available. |
| R8 | Student | View semester grades and the cumulative transcript. | `grades` opens the latest graded semester, `grades <semester>` opens that semester, and `grades all` shows all grade records and the cumulative GPA. Each GPA is weighted by course credits. |
| R9 | Student | View course attendance. | `attendance` shows attended and held sessions with a percentage for each enrolled course. A course with zero held sessions displays a placeholder. |
| R10 | Student | View open Classroom assignments. | After Classroom verification, `classroom` lists open assignments for enrolled courses by due date. It displays a clear empty state when no assignments match. |
| R11 | Student and Lecturer | Sign in and out with a local demo account. | `login <demo-user>` verifies the passphrase and displays the menu for the account's role. Each command enforces role permissions. `logout` clears the identity, course selection, FRS draft, and Classroom verification. Invalid credentials do not sign the user in. |
| R12 | Student and Lecturer | Verify Classroom access within the current session. | On opening `classroom`, the CLI shows a six-digit demo code at the bottom, directly above the input prompt. The matching code unlocks Classroom for that session. A wrong code keeps it locked. |
| R13 | Lecturer | View taught courses and publish a Classroom assignment. | After verification, a lecturer can publish a title and due date for a course they teach. A student enrolled in that course can see the assignment after switching accounts in the same running CLI. Invalid dates and unauthorized actions leave the assignment list intact. |

## Access and validation

- Signed-out users can use `help`, `login`, and `exit`. Student academic commands require the student role. Lecturer publishing requires the lecturer role, verification in the current session, and an assigned course.
- Invalid commands and arguments provide a clear response and return control to the prompt. An unsuccessful operation preserves the previous data unless the operation successfully changes conditions and makes a draft invalid.
- The application runs from the group repository with Go and bundled sample data. The README specifies how to launch it and run its tests.

See the [use-case descriptions](03_use_case/use_cases.md) for the actors, normal flows, and alternate results.
