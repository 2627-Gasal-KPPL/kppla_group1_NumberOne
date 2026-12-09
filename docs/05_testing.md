# Sprint 1 test results

The team tested commit `def15cd` on December 10, 2026 (WIB) with Go 1.25.1 on Windows. `go test -count=1 ./...` and `go vet ./...` passed. Start the CLI with `go run ./src` from the repository root. The demo credentials are listed in the [README](../README.md).

| Test ID | Requirement | Input | Expected result | Actual result | Status |
| --- | --- | --- | --- | --- | --- |
| S1-T01 | R11 | Try `login Boy` with a wrong passphrase, then retry with the demo passphrase. | The first attempt is rejected. The second opens the student menu. | CLI printed `Invalid credentials.` and then opened the student menu. | Pass |
| S1-T02 | R11 | Sign in as `Yudhistira`, then run `frs plan`. | The lecturer menu opens and the student command is rejected. | CLI showed the lecturer menu and printed `Command available to students only.` | Pass |
| S1-T03 | R11 | Run `logout` as Boy, then run `home`. | The session is cleared and the CLI asks for sign-in. | CLI printed `Signed out.` and then prompted for sign-in. | Pass |
| S1-T04 | R1 | Sign in as Boy and run `frs catalog`. | The catalog lists courses, credits, section codes, times, rooms, and availability. | Six courses appeared in code order with their section details and availability. | Pass |
| S1-T05 | R2 | After planning for `EF234304 EF234305`, submit `frs select EF234304 UNKNOWN` and `frs select EF234304 EF234304`. | Each invalid selection is rejected and the draft remains available. | CLI reported the unknown code and duplicate separately. `schedule draft` still showed the original classes. | Pass |
| S1-T06 | R2, R7 | Reverse the same selection to `EF234305 EF234304`, then run `schedule draft`. | The replacement is accepted and the draft becomes stale until replanning. | CLI accepted the new order and printed `No valid FRS draft available. Run: frs plan`. | Pass |
| S1-T07 | R3, R7 | Select `EF234304 EF234305`, run `frs plan`, then `schedule draft`. Repeat with the course order reversed. | Each plan chooses the first course's A section and the second course's B section because the A sections overlap. The draft reflects each plan. | The original plan showed `EF234304-A` and `EF234305-B`. Replanning after reversal showed `EF234305-A` and `EF234304-B`. Both drafts matched. | Pass |
| S1-T08 | R3 | Run `TestSolvePlanBacktracksAndAllowsBackToBackSections`. | The solver abandons the conflicting first candidate and allows consecutive sessions at 11:00. | The test confirmed `AAA-B` replaced `AAA-A`, and `BBB-A` and `CCC-A` met at 11:00. | Pass |
| S1-T09 | R3 | Run `TestPlanFailureLeavesNoValidDraft` and `TestSolvePlanRejectsImpossibleSelections`. | An impossible selection or an empty selection clears any prior draft and prints the corresponding message. | Both tests passed. The impossible and empty cases cleared the draft and emitted distinct messages. | Pass |
| S1-T10 | R6 | Sign in as Boy and run `home`. | The profile shows the demo student's name, ID, program, semester, and command menu. | The profile showed the expected demo ID and Informatics, Semester 3, followed by the student menu. | Pass |
| S1-T11 | R7 | Sign in as Boy and run `schedule`. | The timetable shows the seeded enrolled class independently of the draft. | `[Enrolled Timetable]` showed `EF234307-A` on Monday from 12:30 to 14:10 in IF-105. | Pass |

## Sprint 2 follow-up

- Use the `EF234304` and `EF234305` pair for the class closure demo. Verify that closing and reopening a section changes the draft without changing the enrolled timetable.
- Extend the stale-draft tests to cover export and add role-switching cases for the Classroom verification and publishing flow.
