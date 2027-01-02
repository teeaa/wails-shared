# Changelog

Every change to this library, newest first. Versions follow [Semantic Versioning](https://semver.org/). While the version is below v1.0.0, a breaking change raises the minor version.

## Unreleased

### Breaking

- `task release` and `task release:mac` sign the macOS app with a Developer ID certificate and have Apple notarize it, and stop if they can't. Before your next release, install the certificate and run `xcrun notarytool store-credentials notary` once, as README.md describes under "Sign the macOS app". If the app loads libraries that others signed, it also needs `build/darwin/entitlements.plist`. Afterwards, remove the instructions for opening an unsigned app from the app's README.
- `task release` and `task release:mac` fetch the tags and stop if `VERSION` is not the latest one, so they can't add files to an older release any more. `task release:win` still can.

### Added

- `taskfiles/app.yml`: the commands of a Wails 3 app, which an app includes by URL: `dev`, `build`, `build:mac`, `build:win`, `package`, `run`, `shot`, `tidy`, `vet`, `lint`, `test`, `check`, `release`, `release:mac` and `release:win`.
- `taskfiles/go.yml`: `tidy`, `vet`, `lint`, `test` and `check` for any Go repository.
- GitHub workflows that an app can call: `lint.yml`, `test.yml` and `release-win.yml`.
- Go package `files`: `Write` replaces a file only once writing has succeeded, `SaveJSON` does that for JSON, and `LoadJSON` moves a damaged file aside and reports it as a `DamagedError`.
- Go package `dialogs`: `OpenFile` and `SaveFile` ask for a file, and return an empty path instead of an error if the user cancels. This needs Wails v3.2.0 or newer.
- Go package `menus`: turns a list of items with their actions into a FluidUI context menu or dropdown menu.
- Go package `about`: a dialog with the app's icon, name, description, version and a link.
- Go package `draw`: `Shorten` cuts text to what fits, and `Scrollbar` does the sums of a scrollbar that an app draws itself.
- Go package `uitest`: lays out a FluidUI window in a test, clicks in it and waits for something, without a screen.
- README.md with how to use all of this, and CLAUDE.md with the rules for changing it.
- README.md: the block for an app's `CLAUDE.md` now tells coding agents to ask before they replace shared code in the app or change wails-shared. Copy the new line into the `CLAUDE.md` of apps that already have the block.
- GO-COMPARISON.md with the Go code that BullSQL and Kermitt have in common, what to change when they start using these packages, and what changed in Kermitt as an example.
