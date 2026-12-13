# myITS-v2

myITS-v2 is a Go terminal application for demonstrating student and lecturer workflows with fictional academic data.

For the final presentation, open the [PowerPoint](docs/slides.pptx), [PDF](docs/slides.pdf), or [demo script](docs/07_demo.md).

## Team members

| NRP        | Name                        |
| :--------: | --------------------------- |
| 5025251154 | Boy Steven Benaya Aritonang |
| 5025251136 | Yudhistira Eka Pratama      |

## Run locally

Install Go 1.25 or newer, then run this command from the repository root.

```sh
go run ./src
```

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

## Run tests

```sh
go test ./...
```

Open pull requests against `staging` for review. The `prod` branch is for releases.
