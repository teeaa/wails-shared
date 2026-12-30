# Go code that BullSQL and Kermitt have in common

What both apps solve on their own today, what moved here, and what to change when an app starts using it. From 30 December 2026, comparing [BullSQL at 70c7f79](https://github.com/teeaa/bullsql/tree/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f) with [Kermitt at 4dfdcff](https://github.com/teeaa/kermitt/tree/4dfdcfff55a0bbcfc2ab3de589def04b59153916). Links go to those commits.

Almost nothing is copied word for word. The apps mostly solve the same problem in different ways, so each move means choosing the better version.

## What moved, most useful first

| | What | BullSQL | Kermitt | Why this place | State |
|---|---|---|---|---|---|
| 1 | **Files**: load JSON, move a damaged file aside, replace a file only once writing has succeeded | [store.go][b-store], [transfer.go][b-transfer] | [store.go][k-store], [main.go][k-main] | Protects user data, and BullSQL's version is already tested | Here, as `files`. Both apps use it on their `wails-shared` branches |
| 2 | **File dialogs**: open and save, where Cancel is not an error | [backend.go][b-dialog] | [bridge.go][k-dialog] | Very small | Here, as `dialogs`. Both apps use it on their `wails-shared` branches |
| 3 | **Menus**: a list of items with their actions, turned into a FluidUI menu | [menu.go][b-menu] | [win.go][k-menu] | The closest match in the interface code, and used a lot in both | Here, as `menus`. Both apps use it on their `wails-shared` branches |
| 4 | **Drawing helpers**: shorten text with "…", scrollbar maths | [screen.go][b-shorten], [grid.go][b-bars] | [paint.go][k-shorten], [paint.go][k-bars] | Same algorithms. Take BullSQL's text shortening and Kermitt's scrollbar | Here, as `draw`. Both apps use it on their `wails-shared` branches |
| 5 | **Interface test helpers**: lay out a window, wait, click | [ui_test.go][b-test] | [fake_test.go][k-test] | Useful for new apps, but little code | Here, as `uitest`. Both apps use it on their `wails-shared` branches |
| 6 | **About dialog**: icon, name, description, version and a link | [dialogs.go][b-about] | [chrome.go][k-about] | Nearly the same content in both | Here, as `about`. Both apps use it on their `wails-shared` branches |

`menus`, `about` and `uitest` depend on FluidUI, which is still experimental. The others do not.

### How the differences were settled

- **Menus:** BullSQL's items also have shortcuts and radio buttons, and Kermitt's have headings. `menus` has all of them. Kermitt runs the action a moment later, so that a dialog can give the focus back. That is not needed: Wails 3.2 closes the menu and moves the focus before it runs the action.
- **Shortening text:** BullSQL also turns line breaks into spaces and measures at most 500 characters. `draw.Shorten` does the same. Kermitt remembers the results, for text that is drawn on every frame, and can keep doing that around it.
- **Scrollbars:** Kermitt has one type for either direction, with a test. BullSQL has the same sums inside its table, and `draw.Scrollbar` gives the same results there. Each app keeps drawing its own bar.
- **About:** Kermitt has a dialog, and BullSQL a small window of its own. `about` is a dialog like Kermitt's, without its title and with the `X` closer to the corner. It also scales the icon down, which gets jagged edges in both apps today.

## A problem this found in BullSQL

**The column picker of the table designer picked nothing**, so an index or a foreign key couldn't get its columns there. FluidUI reports a chosen checkbox or radio button twice, as a change and as a click, and [BullSQL's menus][b-twice] ran the action both times: [the picker][b-picker] added the column and removed it again. Fixed in BullSQL after the commit compared here, with a test. `menus` runs each action once, too.

## Problems this fixes in Kermitt

Found by reading the code. Fixed on its `wails-shared` branch, where a test reproduces the first one; the others have no test in Kermitt.

- **Settings can be lost.** If `settings.json` exists but can't be read, [loading][k-load] starts with defaults, and the next save replaces the file. A power cut during a save can leave the file empty, because it is not flushed to disk before the rename.
- **A failed log export can destroy an older file.** [The export][k-export] writes straight over the file that the user chose.
- **Cancelling a file dialog on Windows gives an error.** Wails reports it as the error "cancelled by user" there. BullSQL [ignores it][b-cancel], and Kermitt passes it on.

If the settings can't be read, Kermitt now keeps changes only until it quits, and leaves the file alone.

## What stays in the apps

- **Window basics** (updating the screen, dialogs, toasts, background work): the biggest overlap, but the designs differ. [Kermitt][k-win] redraws named regions, and [BullSQL][b-screen] redraws from its whole state. Decide on one design when a third app starts.
- **Tables:** Kermitt shows typed rows with buttons and statuses, and BullSQL shows database cells. Only the scrollbar maths is really shared.
- **Themes, settings fields, app menus and startup:** specific to each app.
- **Small widgets**, such as icon buttons and checkboxes: a few lines each, and tied to each app's sizes and colours.

## When an app starts using `files` or `dialogs`

- **Who can read the settings:** BullSQL's settings files are readable only by their owner (0600). Kermitt's own mode would let everyone read them (0644), although on macOS the folder around them prevents that. `files.SaveJSON` uses 0600, also for a file that had 0644 before.
- **Names of damaged files:** BullSQL uses `.damaged` and `.damaged-2`, and Kermitt `.damaged-<date>`. `files.LoadJSON` uses BullSQL's names. Kermitt's old files stay where they are.
- **Links:** both apps replace a settings file that is a symbolic link. `files` writes to the file behind the link.
- **Kermitt's copies out of a container** keep their own code in [cp.go][k-cp], because they must stay inside the chosen folder.

Trying both packages in copies of the apps showed what else has to change. With that, the tests of both apps pass:

- **BullSQL:** `TestIgnoreCancel` goes, as `dialogs` has that test now. `internal/db` has a test variable called `files`, so import the package there under another name.
- **Kermitt:** two tests in `pkg/settings` expect the old file names. `TestDamagedSettingsAreBackedUp` looks for `.damaged-*`, and `TestFailedSaveKeepsChangeForTheNextOne` blocks `settings.json.tmp`; a read-only folder does the same.
- **Kermitt's loading** also has to stop saving when `LoadJSON` returns another error than `DamagedError`. Using the package does not fix that by itself.

## When an app starts using `menus`, `about`, `draw` or `uitest`

Also tried in copies of the apps, where the tests of the root package of BullSQL and of `pkg/ui` in Kermitt pass with these changes:

- **Both:** the fields of a menu item start with a capital. `type menuItem = menus.Item` keeps the rest of the code as it is.
- **BullSQL:** `swatch` returns `fluidui.IconOptions`, as an item has `Icon` and `IconOptions` instead of `icons`. Keep `WithTabStop` on the result of `menus.Context`, and give it `Basis(fluidui.Px(0))` where it grows beside something else. Without that it asks for all of its parent's height and squeezes the rest. The messages under a result have a height of their own, which is their basis. For `draw.Scrollbar`, leave the width of the bar out of both the content and the view.
- **Kermitt:** a heading needs `Kind: fluidui.MenuLabel`; before, any item without an action was one. `checkbox: true` becomes `Kind: fluidui.MenuCheckbox`. The menu that opens at a point can be a `menus.Context` that returns the items set last.
- **About in BullSQL:** the dialog opens in the main window, so the menu item goes through `onMain`, like Settings. Add it with `AddTree` when the item is chosen, unless it is there already, and remove it in `OnOpenChange`, through `post`.
- **About in Kermitt:** give the dialog to `show`, with `closing("about")` as its `OnOpenChange`.
- **About in both:** call `Blur` after opening it, or a control looks chosen.
- **Tests:** make one `uitest.Window` for each UI and keep it, because a second one would start its clock again.

## What changed in Kermitt

What moving Kermitt to these packages took, file by file, as an example for BullSQL and other apps. It is on Kermitt's `wails-shared` branch.

| Package | Changed in Kermitt | What went, and what is there now |
|---|---|---|
| `files` | `pkg/settings/store.go` | Its own reading, backup and `.tmp` file became `LoadJSON` and `SaveJSON`. The store keeps the error of `LoadJSON`, and does not save after one that is not a `DamagedError` |
| `files` | `main.go` | The window size is loaded and saved with `LoadJSON` and `SaveJSON`, and errors are logged. They were ignored before |
| `files` | `pkg/ipc/bridge.go` | The log export uses `Write` with 0644 instead of `os.WriteFile` |
| `dialogs` | `pkg/ipc/bridge.go` | The three file dialogs became one call each. What was set with methods, such as `SetFilename` and `AddFilter`, is now in the options |
| `menus` | `pkg/ui/win.go` | `menuItem` is `menus.Item`. `setMenu`, `convertMenu`, `runMenu` and `withMenu` are gone. `menus.Context` replaces `withMenu`, and also makes the menu that buttons open, from the items in `win.menu` |
| `menus` | `forwards.go`, `logbar.go`, `logtext.go`, `pods.go`, `table.go` and `views.go` in `pkg/ui` | The fields start with a capital, headings have `Kind: fluidui.MenuLabel`, and checkboxes `Kind: fluidui.MenuCheckbox` |
| `draw` | `pkg/ui/paint.go` | `ellipsis` calls `Shorten`, and still remembers its results. `scroller` embeds `Scrollbar`, and keeps only its own `paint` |
| `draw` | `pkg/ui/logtext.go`, `table.go` and `logbar.go` | New names: `offset`, `content`, `view` and `dragging` start with a capital, and so do `limit`, `reveal`, `press` and `drag`. `set` is `Resize`, `to` is `ScrollTo`, and `thumb` is `Handle` |
| `about` | `pkg/ui/chrome.go` | `openAbout` shows `about.Dialog` instead of building its own |
| `uitest` | `pkg/ui/fake_test.go` | `until` calls `WaitFor`, on one `uitest.Window` for each window of the app |

The test of the scrollbar, `pkg/ui/paint_test.go`, is gone, because `draw` has it now.

### What users notice

- About has no title, its `X` is closer to the corner, and its icon is smoother.
- Settings and the window size are readable only by their owner (0600), and a damaged file is called `.damaged` instead of `.damaged-<date>`.
- An export goes to a hidden temporary file in the chosen folder first. It therefore needs permission to add files to that folder, also when it replaces a file.
- Shortened text shows line breaks and tabs as spaces, and never more than 500 characters.

Otherwise the old and the new version looked the same, pixel for pixel, in the pod table, its menus, the port dialog and the log drawer. The keyboard focus was the same after each step, too.

### What is left

- **BullSQL:** its `wails-shared` branch uses all six packages too, and has no code of its own left that they replace. Compare its old and new version side by side as well, above all the scrollbars of the grid and the menus.
- **Both apps:** they use the shared Taskfiles, but still have their own workflows. [README.md](README.md) says how to use the shared ones. Kermitt's branch ruleset requires the check "Backend tests", so change that together with its workflows.

## How this was compared

By reading the parts that overlap, not with a tool that finds duplicates. Most of the database and Kubernetes code was skipped, so small overlaps there may be missing.

[b-about]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/dialogs.go#L577
[k-about]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/ui/chrome.go#L444
[b-store]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/internal/store/store.go#L90
[b-transfer]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/internal/db/transfer.go#L20
[b-dialog]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/backend.go#L696
[b-cancel]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/backend.go#L728
[b-menu]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/menu.go#L23
[b-twice]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/menu.go#L74
[b-picker]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/designer.go#L276
[b-shorten]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/screen.go#L557
[b-bars]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/grid.go#L258
[b-test]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/ui_test.go#L52
[b-screen]: https://github.com/teeaa/bullsql/blob/70c7f7963b2d5f8a4db45b0d09b1150fcd8f054f/screen.go#L61
[k-store]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/settings/store.go#L60
[k-load]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/settings/store.go#L60
[k-main]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/main.go#L70
[k-dialog]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/ipc/bridge.go#L1273
[k-export]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/ipc/bridge.go#L1264
[k-menu]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/ui/win.go#L473
[k-win]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/ui/win.go#L35
[k-shorten]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/ui/paint.go#L75
[k-bars]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/ui/paint.go#L118
[k-test]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/ui/fake_test.go#L255
[k-cp]: https://github.com/teeaa/kermitt/blob/4dfdcfff55a0bbcfc2ab3de589def04b59153916/pkg/kube/cp.go#L266
