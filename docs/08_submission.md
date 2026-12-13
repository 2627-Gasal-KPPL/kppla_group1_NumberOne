# Final submission handoff

The submission candidate combines S2-10 through S2-13. Verification started from the evaluator repository’s `staging` commit `5e5f210`. The four tickets are tracked in [GitHub Projects](https://github.com/orgs/2627-Gasal-KPPL/projects/3). The board records December 13, 2026 WIB for S2-13. The original repository plan places submission on December 17.

## Deliverables

Check the following paths after the four pull requests land on `staging`.

| Required item | File or directory |
| --- | --- |
| Setup, demo accounts, commands, and test instructions | [Root README](../README.md) |
| Plan and functional requirements | [Plan](01_plan.md), [requirements](02_requirements.md) |
| Use cases and diagram | [Use-case descriptions](03_use_case/use_cases.md), [diagram](03_use_case/use_case_diagram.png) |
| Design and implementation | [Design](04_design.md), [Go CLI source](../src/), [module definition](../go.mod), [bundled records](../data/sample.json) |
| Regression results | [Sprint 1 and Sprint 2 results](05_testing.md) |
| Presentation and rehearsal material | [PowerPoint](slides.pptx), [slides PDF](slides.pdf), [demo script](07_demo.md) |

## Local verification

- A clean clone of the evaluator repository at `5e5f210` passed the launch, test, and sample workflow checks. A separate clean clone passed the same checks with the updated README.
- A fresh local clone of the combined candidate passed `go run ./src`, `go test -count=1 ./...`, and `go vet ./...`. The bundled demo reproduced the FRS swap and export and the lecturer-to-student Classroom handoff. The Windows run used Go 1.25.1. The PowerPoint and PDF were checked in PowerPoint.
- GitHub commit attribution confirms contributions from [Boyeep](https://github.com/Boyeep) and [Yep-Py](https://github.com/Yep-Py) in both sprints. Boyeep contributed Sprint 1 [demo sign-in](https://github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/pull/12) and Sprint 2 [student Classroom](https://github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/pull/48). Yep-Py contributed Sprint 1 [conflict-free scheduling](https://github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/pull/21) and Sprint 2 [lecturer Classroom](https://github.com/2627-Gasal-KPPL/kppla_group1_NumberOne/pull/44).

## Pending handoff

1. Complete the two-person rehearsal using [the demo script](07_demo.md).
2. After the four pull requests merge to `staging`, confirm the evaluator repository contains the reviewed files and passes CI. Capture the canonical repository URL and exact commit with `git rev-parse HEAD` on that version.
3. Submit the URL and commit, or the corresponding artifact if required, through the course’s designated channel. The repository and project board do not specify that channel. Verify that the submission points to the reviewed version and retain the course confirmation.
