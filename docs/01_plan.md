# myITS-v2 project plan

## Problem and users

Students need a quick way to check academic information and see how a full class affects their study plan. Lecturers need a simple way to publish an assignment that students in the course can see. myITS-v2 models those workflows as a local Go CLI with fictional academic data.

The **student** uses the portal, builds an FRS plan, and views the timetable, grades, attendance, and Classroom assignments. The **lecturer** sees their teaching courses and publishes assignments after Classroom verification.

## Deliverables

| Area | Sprint outcome |
| --- | --- |
| Portal | Demo sign-in and sign-out, with menus and permissions for both roles |
| FRS planner | Catalog, course selection, conflict-free draft, full-section simulation, and text export |
| Timetable | Enrolled timetable and a preview of the active FRS draft |
| Grades and transcript | Semester results and GPA, plus the cumulative transcript |
| Attendance | Sessions attended, sessions held, and percentages by course |
| Classroom | Demo code verification, student assignment list, and lecturer publishing |

The demo uses one fictional account per role and one shared set of sample records. Classroom verification uses a code displayed in the terminal. Published assignments are visible across role changes within the running session.

## Method

Use Agile across two one-week sprints. Each sprint starts with requirements and design, builds a working increment, then ends with a review and recorded test results. The team can validate the basic Go CLI and FRS planner in Sprint 1 before integrating the two-role Classroom workflow in Sprint 2.

| Sprint | Dates (WIB) | Goal and review result |
| --- | --- | --- |
| 1 | December 4 to 10, 2026 | Run the Go CLI, sign in with both roles, and demonstrate the student home, catalog, enrolled timetable, and a basic FRS draft. |
| 2 | December 11 to 17, 2026 | Demonstrate the two-section FRS swap and export, grades and attendance, and the verified lecturer-to-student assignment flow. Record final tests and present the project. |

## Team responsibilities

| Work area | Primary | Reviewer |
| --- | --- | --- |
| CLI commands, role menus, and terminal output | Boyeep | Teammate B |
| Sample data, schedule solver, and Classroom data | Teammate B | Boyeep |
| Documentation, cross-testing, and presentation | Both | Each teammate reviews the other's changes |

Teammate B is a role placeholder until the second member's GitHub account is confirmed. Both teammates work on code and documentation, test each other's implementation, and commit from their own GitHub accounts.

## Daily schedule

| Date (WIB) | Checkpoint | Tickets |
| --- | --- | --- |
| Dec 4 | Set up the repository, write the plan, and start requirements | S1-01, S1-02, S1-03 |
| Dec 5 | Finish requirements and use cases, and start the design | S1-03, S1-04 |
| Dec 6 | Complete initial design and start demo sign-in and catalog | S1-04, S1-05, S1-06 |
| Dec 7 | Finish sign-in and catalog, and start course selection and home | S1-05, S1-06, S1-07, S1-08 |
| Dec 8 | Finish course selection and start the FRS solver | S1-07, S1-09 |
| Dec 9 | Complete home, the solver, and the timetable views | S1-08, S1-09, S1-10 |
| Dec 10 | Run and review Sprint 1 tests | S1-11 |
| Dec 11 | Design Sprint 2 and start Classroom verification and FRS simulation | S2-01, S2-02, S2-03 |
| Dec 12 | Finish the code prompt and start export, grades, and attendance | S2-02, S2-04, S2-05, S2-06 |
| Dec 13 | Finish FRS simulation and start the change summary and student assignments | S2-03, S2-07, S2-08 |
| Dec 14 | Finish academic views and start lecturer publishing and regression tests | S2-04, S2-05, S2-06, S2-07, S2-08, S2-09, S2-10 |
| Dec 15 | Complete lecturer publishing and start a clean-clone check | S2-09, S2-11 |
| Dec 16 | Finish regression testing and the clean-clone check, then prepare the presentation | S2-10, S2-11, S2-12 |
| Dec 17 | Rehearse, verify deliverables, and submit | S2-12, S2-13 |

Track progress on the [myITS-v2 GitHub Project](https://github.com/orgs/2627-Gasal-KPPL/projects/3). Use one branch per ticket and open a pull request to `staging`. Review the changes before merging. Use `prod` for releases.
