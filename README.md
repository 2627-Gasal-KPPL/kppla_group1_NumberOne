# myITS-v2

myITS-v2 is a Go terminal application for demonstrating student and lecturer workflows with fictional academic data.

For the final presentation, open the [PowerPoint](docs/slides.pptx), [PDF](docs/slides.pdf), or [demo script](docs/07_demo.md).

## Team members

| NRP        | Name                        |
| :--------: | --------------------------- |
| 5025251154 | Boy Steven Benaya Aritonang |
| 5025251136 | Yudhistira Eka Pratama      |

## Run locally

Install [Git](https://git-scm.com/install/) and [Go 1.25.0 or newer](https://go.dev/dl/). Open a terminal and run these commands.

```sh
git clone https://github.com/2627-Gasal-KPPL/kppla_group1_NumberOne.git
cd kppla_group1_NumberOne
go version
go run ./src
```

The Go build embeds [the sample records](data/sample.json). The CLI runs with those records and needs no database or API setup.

```text
myITS-v2
myits> help
  help - Show available commands
  login <demo-user> - Sign in to a demo account
  exit - Close myITS-v2
myits> exit
Goodbye.
```

## Demo sign-in

Run `login <demo-user>` and enter the matching passphrase at the prompt.

| Role | Username | Passphrase |
| --- | --- | --- |
| Student | `Boy` | `demo-student-only` |
| Lecturer | `Yudhistira` | `demo-lecturer-only` |

Run `logout` to clear the session and switch accounts.

## Student FRS walkthrough

Sign in as `Boy`. Type these commands at `myits>` to select Teori Graf and Matematika Diskrit and generate a draft.

```text
frs catalog
frs select EF234304 EF234305
frs plan
schedule draft
frs close EF234304-A
schedule draft
frs export schedule.txt
```

The initial draft uses `EF234304-A` on Monday and `EF234305-B` on Tuesday. Closing `EF234304-A` moves Teori Graf to `EF234304-B` on Tuesday and Matematika Diskrit to `EF234305-A` on Monday. `frs reopen EF234304-A` restores the original pair. The local export writes the current draft to `schedule.txt` in the directory where you launched the CLI. Use a fresh filename for a second export.

Use `schedule` for your enrolled timetable, `grades` for the latest semester with grades, `grades 2` for semester 2, `grades all` for the transcript, and `attendance` for course attendance.

## Classroom walkthrough

1. Sign in as `Yudhistira` and run `classroom`. At `Code:`, enter the six-digit `Demo authenticator code` printed immediately above the prompt. An incorrect code allows a retry. Enter `cancel` to return to the menu.
2. Publish an assignment for the course taught by the lecturer.

   ```text
   classroom publish EF234307 2026-12-16 Review a pull request
   ```

3. Run `logout`, sign in as `Boy`, and run `classroom` in the same running CLI. Enter the displayed code for this session. The assignments for `EF234307` include `Read the sprint plan` (December 14) followed by `Review a pull request` (December 16).

Published assignments stay available across sign-outs within the running CLI. Restarting the CLI reloads the bundled sample records.

## Run tests

Run the suite from the repository root.

```sh
go test ./...
```

See [the test results](docs/05_testing.md) for reproducible scenarios and [the use cases](docs/03_use_case/use_cases.md) for expected behavior.

Open pull requests against `staging` for review. The `prod` branch is for releases.
