# wails-shared

What the Wails 3 apps (BullSQL, Kermitt and new ones) have in common: Taskfiles, GitHub workflows and Go packages. The apps use it by version, so nothing here changes for them until they upgrade. README.md says what is in here and how an app uses it.

## Commands

Run everything through the `Taskfile`. Do not call `go` or `golangci-lint` directly; if a command is missing, add a task. Extra arguments go after `--`.

| Command | What it does |
|---|---|
| `task tidy` | Updates `go.mod` and `go.sum` |
| `task vet` | go vet |
| `task lint` | golangci-lint |
| `task test` | go test |
| `task check` | All of the above |

To try a change in an app before it is released, run the app's tasks with `WAILS_SHARED=<path to this repository>`.

## Rules

### Document every change

Every change adds an entry to `CHANGELOG.md` under `## Unreleased`, in the same piece of work. Write it for someone who uses the library: what changed, and what they have to do. Group entries under Added, Changed, Fixed, Removed or Breaking. If the change affects how an app uses something, update README.md too.

### Never break the apps without permission

Do not make a breaking change unless the user has explicitly allowed that change. Ask **before** editing. Say what breaks, in which apps, and what a compatible alternative would look like.

These are breaking:

- Go: removing or renaming anything exported, changing its signature or type, or adding a method to an interface that apps implement.
- Taskfiles: removing or renaming a task, file or variable, changing a default, or changing where a build puts its files.
- Workflows: removing or renaming a file or input, adding a required input, needing more permissions, or renaming a job. Apps require the checks by name.
- Behaviour that apps rely on: results, errors, stored files, or the names of released files.
- Requirements: a newer minimum version of Go, Task or Wails.

Prefer adding something new next to the old one, and mark the old one as deprecated (`// Deprecated:` in Go). If an existing test has to change to pass, the change is probably breaking.

### Tag every release

- Every release has its own tag, `vMAJOR.MINOR.PATCH`. Fixes raise PATCH and additions raise MINOR. Breaking changes raise MAJOR, or MINOR while the version is below v1.0.0.
- Never move, reuse or delete a pushed tag. Apps cache what a tag contains, so a mistake needs a new version.
- From v2 on, Go requires the module path to end in the major version: `github.com/teeaa/wails-shared/v2`.
- The user releases by hand. Do not commit, tag or push for them. The steps:
  1. Run `task check`.
  2. Rename `## Unreleased` in `CHANGELOG.md` to the version and date, such as `## v0.1.0 - 2026-12-30`, and commit it.
  3. Tag that commit and push the branch and the tag.

### Keep it shared

- Shared tasks cover the normal case. What only one app needs belongs in that app, which can replace a single task (see README.md).
- This repository is public. Never add secrets, private addresses or anything about unreleased apps.

## Taskfiles

- `taskfiles/app.yml` has the commands of an app. `common.yml`, `darwin.yml`, `linux.yml` and `windows.yml` come from the Wails 3.2 project template, without its Docker cross-compiling and web frontend.
- Test a change both ways: with `WAILS_SHARED` set to a local path, and through a URL. The two resolve folders differently, which is why the includes in `app.yml` must keep their short form: with `dir: .`, or any other key, a nested include runs in the app's folder when it comes from a URL, but in `taskfiles/` when it comes from a local path.
- Call `:build:mac` and `:build:win` with the leading colon from the platform files, so that an app's own version is used.
- The release tasks must build everything before the first `gh` command that changes something.
