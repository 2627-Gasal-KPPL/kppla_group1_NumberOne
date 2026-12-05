# myITS-v2

myITS-v2 is a Go terminal application for demonstrating student and lecturer workflows with fictional academic data. The initial version provides the command prompt.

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
  help  Show available commands
  exit  Close myITS-v2
myits> exit
Goodbye.
```

## Run tests

```sh
go test ./...
```

Open pull requests against `staging` for review. The `prod` branch is for releases.
