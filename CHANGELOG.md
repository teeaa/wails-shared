# Changelog

Every change to this library, newest first. Versions follow [Semantic Versioning](https://semver.org/). While the version is below v1.0.0, a breaking change raises the minor version.

## Unreleased

### Added

- `taskfiles/app.yml`: the commands of a Wails 3 app, which an app includes by URL: `dev`, `build`, `build:mac`, `build:win`, `package`, `run`, `shot`, `tidy`, `vet`, `lint`, `test`, `check`, `release`, `release:mac` and `release:win`.
- `taskfiles/go.yml`: `tidy`, `vet`, `lint`, `test` and `check` for any Go repository.
- GitHub workflows that an app can call: `lint.yml`, `test.yml` and `release-win.yml`.
- README.md with how to use all of this, and CLAUDE.md with the rules for changing it.
