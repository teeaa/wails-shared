# wails-shared

What my Wails v3 apps have in common, so that each app only sets its name and what is really its own.

| Part | Where | How an app uses it |
|---|---|---|
| Commands for building, testing and releasing | `taskfiles/` | Includes them by URL |
| GitHub workflows | `.github/workflows/` | Calls them with `uses:` |
| Go packages | `files/`, `dialogs/`, `menus/`, `about/`, `draw/`, `uitest/` | `go get github.com/teeaa/wails-shared@v0.1.0` |

Every use names a version, so an app changes only when you upgrade it. The versions are in [CHANGELOG.md](CHANGELOG.md). How the Go packages came from the apps, and what to change when an app starts using them, is in [GO-COMPARISON.md](GO-COMPARISON.md).

## Set up an app

You need [Task](https://taskfile.dev) 3.53.1 or newer, Go 1.27 or newer, and the `wails3` command. The app needs the `build` folder that `wails3 init` creates.

The tasks are for apps with a native interface, [FluidUI](https://wails.io/experimental/fluidui/). They do not build a web frontend.

1. Replace the app's `Taskfile.yml` with this, and set the name. The app's own tasks go under `tasks:` in the same file.

   ```yaml
   version: '3'

   vars:
     APP_NAME: myapp

   includes:
     shared:
       taskfile: '{{.WAILS_SHARED | default "https://raw.githubusercontent.com/teeaa/wails-shared/v0.1.0"}}/taskfiles/app.yml'
       dir: .
       flatten: true
   ```

2. Add `.taskrc.yml`. Without it, Task asks whether to trust the file, which fails in CI, and downloads it again on every run.

   ```yaml
   remote:
     trusted-hosts: [raw.githubusercontent.com]
     # A version never changes, so its files can stay cached.
     cache-expiry: 8760h
   ```

3. In `build/config.yml`, change the commands under `dev_mode` that build and run the app: `wails3 build DEV=true` becomes `task build DEV=true`, and `wails3 task run` becomes `task run`.
4. Delete `build/Taskfile.yml` and the `Taskfile.yml` in `build/darwin`, `build/linux` and `build/windows`. Keep everything else in `build`.
5. Make sure that `.gitignore` has `.task` and `bin`.
6. Copy [.golangci.yml](.golangci.yml) into the app. golangci-lint can't read its settings from a URL.

The shared file includes others from this repository. They always come from the same version, and their tasks run in the app's folder.

A tag could in theory be moved. To rule that out, use the hash of a commit in the URL instead of `v0.1.0`, which holds for the included files too. Task's own `checksum:` covers only `app.yml`, not the files that it includes.

From then on, use `task` instead of `wails3 build`, `wails3 package` and `wails3 task`. The version of Task inside `wails3` can't include files by URL. `wails3 dev` still works.

## Commands

| Command | What it does |
|---|---|
| `task dev` | Runs the app and rebuilds it on changes |
| `task build` | Builds the app for this system into `bin/` |
| `task build:mac` | Builds the macOS app. Needs a Mac |
| `task build:win` | Builds the Windows app (x64), on any system. Uses no cgo |
| `task package` | Packages the app for this system, such as `bin/myapp.app` |
| `task run` | Runs the app that was built last |
| `task shot` | Draws the first window to `bin/shot.png` without opening it. Only for apps that open a FluidUI window at the start |
| `task tidy` | Updates `go.mod` and `go.sum` |
| `task vet` | go vet |
| `task lint` | golangci-lint |
| `task test` | go test |
| `task check` | `tidy`, `vet`, `lint` and `test`. Stops at the first that fails |
| `task release VERSION=v0.3.0` | `check`, then builds both apps of the latest tag and **publishes them**. Signs the macOS app |
| `task release:mac VERSION=v0.3.0` | Builds and signs the macOS app of the latest tag and **publishes it** |
| `task release:win VERSION=v0.3.0` | Builds the Windows app and **publishes it** |

Arguments for `vet`, `lint`, `test` and `shot` go after `--`, such as `task test -- -run TestSplit`. `task --list-all` also shows the tasks for signing, installers and Linux packages.

### Variables

Set `APP_NAME` and `EXTRA_TAGS` under `vars:` in the app's `Taskfile.yml`. The others are for a single run, such as `task build GOOS=windows`.

| Variable | Default | What it is |
|---|---|---|
| `APP_NAME` | | Required. The name of the program and of the released files |
| `GOOS`, `ARCH` | This computer; for Windows `amd64` | Target of `build` and `package` |
| `VERSION` | | Goes into `main.version`, so the app needs `var version = "dev"` in its `main` package |
| `EXTRA_TAGS` | | More Go build tags, separated by commas |
| `DEV` | | `true` builds without optimising, for debugging |

### Replace a task

An app that needs something different excludes the shared task and defines its own with the same name. Every other shared task then uses the app's version: here `build`, `package`, `release` and `release:win`.

```yaml
includes:
  shared:
    # taskfile, dir and flatten as above
    excludes: ['build:win']

tasks:
  build:win:
    desc: Builds the Windows app. Needs Windows, because it uses cgo
    preconditions:
      - sh: '{{eq OS "windows"}}'
        msg: "The Windows app can only be built on Windows."
    cmds:
      - go build -tags production -o "bin/{{.APP_NAME}}.exe" # with the flags the app needs
```

An own `build:win` must write `bin/{{.APP_NAME}}.exe`, and an own `build:mac` `bin/{{.APP_NAME}}`. Both should use `VERSION` when it is set.

## Release an app

1. Push a tag, such as `v0.3.0`.
2. Check out that tag or its commit, with no uncommitted changes, and run `task release VERSION=v0.3.0` on a Mac. It stops if `task tidy` changes anything, so run `task check` before you tag.

This needs the GitHub command line tool, signed in: `brew install gh`, then `gh auth login`. The macOS app also needs the setup under [Sign the macOS app](#sign-the-macos-app).

- `release` and `release:mac` fetch the tags and stop if `VERSION` is not the latest one. The latest is the one with the highest version number, and `v0.3.0` is higher than `v0.3.0-test1`. `release:win` does not check this.
- The apps are built from a fresh clone of the tag, so nothing from your folder gets in.
- Nothing is sent to GitHub until every build has succeeded.
- The release gets `myapp-darwin-arm64.zip`, `myapp.exe` and a `.sha256` file for each. It is created if it does not exist yet. A version with a hyphen, such as `v0.3.0-test1`, becomes a pre-release.
- Published files are never replaced, because their hashes would no longer match. If one is wrong, make a new version.

If the Windows app can only be built on Windows, use `task release:mac` on a Mac and the workflow `release-win.yml` for Windows.

### Sign the macOS app

`release` and `release:mac` sign the app and have Apple notarize it, so that macOS opens it without blocking it. They stop before building if something for that is missing. Set this up once on the Mac that releases:

1. Join the Apple Developer Program and install a **Developer ID Application** certificate in the keychain. Have only one that is valid, or signing stops because it can't choose.
2. Store a login for Apple's notary service under the name `notary`. It asks for your Apple ID, an [app-specific password](https://support.apple.com/102654) and your team ID:

   ```bash
   xcrun notarytool store-credentials notary
   ```

Notarized apps run with Apple's hardened runtime, which blocks some things, such as loading libraries that someone else signed. If the app needs one of them, allow it in `build/darwin/entitlements.plist`, which is used if it exists:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>com.apple.security.cs.disable-library-validation</key>
	<true/>
</dict>
</plist>
```

## GitHub workflows

Each app keeps small workflow files that decide when to run and call the shared ones.

`.github/workflows/test.yml`:

```yaml
name: Tests

on:
  pull_request:
    branches: [main]
  push:
    branches: [main]

permissions:
  contents: read

jobs:
  lint:
    name: Lint
    uses: teeaa/wails-shared/.github/workflows/lint.yml@v0.1.0
  tests:
    name: Tests
    uses: teeaa/wails-shared/.github/workflows/test.yml@v0.1.0
```

The checks are then called `Lint / golangci-lint` and `Tests / go test`. If a branch ruleset requires them, use these names.

`.github/workflows/release.yml`, only for an app that needs Windows to build its Windows app:

```yaml
name: Release

on:
  push:
    tags: ['v*']

jobs:
  windows:
    name: Release
    permissions:
      contents: write
    uses: teeaa/wails-shared/.github/workflows/release-win.yml@v0.1.0
    with:
      tag: ${{ github.ref_name }}
```

| Workflow | Input | Default |
|---|---|---|
| `lint.yml` | | |
| `test.yml` | `command`: what runs the tests | `task test -- -race` |
| `release-win.yml` | `tag`: the tag to release | Required |

## Go packages

`menus`, `about` and `uitest` need FluidUI, which is still experimental in Wails 3.2, so a new version of Wails may need a new version of these.

### `files`

Saves and loads files without losing what was there before.

```go
settings := Settings{Theme: "system"} // the defaults, for what the file does not have
err := files.LoadJSON(path, &settings)
if damage, ok := errors.AsType[*files.DamagedError](err); ok {
	// The file was moved to damage.MovedTo, and settings still has the defaults. Tell the user and go on.
} else if err != nil {
	return err // do not save now: the file may be fine
}

err = files.SaveJSON(path, settings)
```

- `SaveJSON` makes the file readable only by this user.
- `Write` is for any other file, such as an export. It gets a function that writes the content, and keeps the old file if that fails.
- Neither makes the folder. Use `os.MkdirAll` when the app starts.

### `dialogs`

Asks for a file. The path is empty if the user cancels, which is not an error on any system.

```go
path, err := dialogs.SaveFile(application.SaveFileDialogOptions{Filename: "export.csv", CanCreateDirectories: true})
if err != nil || path == "" {
	return err
}
```

`dialogs.OpenFile` works the same way. Set `Window` in the options to attach the dialog to a window.

### `menus`

Turns a list of items with their actions into a FluidUI menu.

```go
items := []menus.Item{
	{Label: "Edit", Kind: fluidui.MenuLabel}, // a heading
	{Label: "Copy", Icon: lucide.Copy, Shortcut: "⌘C", Do: copyRow},
	{Label: "Wrap lines", Kind: fluidui.MenuCheckbox, Checked: wrap, Do: toggleWrap},
	{}, // a line
	{Label: "Delete", Danger: true, Disabled: locked, Do: deleteRow},
}
button := menus.Dropdown("Actions", fluidui.DropdownMenuProps{Variant: fluidui.Outline}, items)
table = menus.Context(table, func(x, y float64) []menus.Item { return items }).Fill() // right mouse button
```

- `Context` asks for its items each time the menu opens, with the place in the window. Size what it returns like the content. If it should take the space that is left beside something else, give it `.Grow(1).Basis(fluidui.Px(0))`, or it squeezes the rest.
- `Children` makes a submenu.
- The menu has closed and given the focus back when an action runs, so the action can open a dialog. A checkbox leaves the menu open.
- `Options` is for a menu that you build yourself. Give its function to `OnAction` only: FluidUI reports a checkbox to `OnChange` too, and the action would run twice.

### `about`

An About dialog, with the app's icon, texts and a link. It has no title, and an `X` in the corner closes it.

```go
content := fluidui.FlexColumn(page, about.Dialog(about.Info{
	Icon:        iconFile, // build/appicon.png, embedded
	Name:        "My app",
	Description: "What it is, in a few words",
	Version:     version,
	LinkText:    "My app on GitHub",
	URL:         "https://github.com/me/myapp",
	OnError:     showError, // if the browser can't be opened
}).ID("about"))

// In the menu item, through ui.Post:
err := ui.OpenOverlay("about")
ui.Blur() // otherwise a control looks chosen
```

- The icon is a square PNG of any size. It is scaled down here, because FluidUI gives a large picture jagged edges.
- `Dialog` reads the icon each time you call it, which takes about 0.1 seconds for one of 2048 pixels. To keep that out of the start of the app, add the dialog when the menu item is chosen, and remove it in `OnOpenChange`.

### `draw`

For elements that an app draws itself.

- `Shorten` cuts text to what fits, with "…" after it. It asks you what fits, usually with `Renderer.Measure`.
- `Scrollbar` does the sums of one scrollbar: where its handle is, and where dragging it scrolls to. The app draws the handle.

```go
var bar draw.Scrollbar
bar.Resize(contentHeight, viewHeight)
bar.ScrollTo(bar.Offset + event.DeltaY)
start, length := bar.Handle() // the length is 0 if everything fits
```

### `uitest`

Runs a FluidUI window in a test, without a screen.

```go
ui := fluidui.NewUI()
w := uitest.New(t, ui, 1280, 800) // one for each UI
if err := ui.AddTree(content); err != nil {
	t.Fatal(err)
}
w.Click("save")
w.WaitFor("the file to be saved", func() bool { return saved })
```

`Frame` runs what was posted and lays out the window once, for a test that changes something itself. The size of text is a guess, so don't test exact widths.

## Instructions for coding agents

`CLAUDE.md` can import only local files, so an app links to this page instead. An agent reads a linked page only when it decides to, so the rules that always apply are in the block itself. Copy it into the app's `CLAUDE.md`:

```markdown
## Shared code

Building, testing, releasing and the GitHub workflows come from wails-shared. Before you change any of them, or add something another Wails app could use, read https://raw.githubusercontent.com/teeaa/wails-shared/v0.1.0/README.md

- **Ask the user before you replace or change shared code.** Without their approval of that specific change, do not override, copy or reimplement a task, workflow or Go package of wails-shared in this repository, and do not edit wails-shared itself. If the shared version does not fit, stop and say what is missing and whether you would solve it there or only here.
- Run everything through `task`; `task --list` shows the commands. Do not use `wails3 build`, `wails3 package` or `wails3 task`.
- `Taskfile.yml` has only what this app needs for itself. Do not copy shared tasks into it.
- Never run `task release`, `task release:mac` or `task release:win`. They publish the app.
- Do not change the version of wails-shared unless asked.
```

## Upgrade an app

1. Read what changed in [CHANGELOG.md](CHANGELOG.md), above all under Breaking.
2. Replace the old version everywhere in the app: `Taskfile.yml`, `.github/workflows/`, `CLAUDE.md`, and `go.mod` with `go get`.
3. Run `task check` and `task build`.

## Try a change before releasing it

Point an app to your local copy of this repository. Every task then uses the local files:

```bash
cd ~/code/myapp
WAILS_SHARED=~/code/wails-shared task build
```

For a Go package, point the app's `go.mod` to it. A `go.work` file is not enough, because `wails3 shot` does not accept one, and `task build` can't find a package that has no release yet.

```bash
go mod edit -replace=github.com/teeaa/wails-shared=../wails-shared
```

Take that out again before you commit, with `go mod edit -dropreplace=github.com/teeaa/wails-shared`.
