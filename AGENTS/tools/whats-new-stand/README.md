# whats-new-stand

Checks the "What's new" dialog on a real binary: a stand on `127.0.0.1:3105` that is built as any
release you name, upgraded from a released binary, and walked through by a browser. Unit tests
cannot do this: they have no upgrade, no second release and no `option` table.

```
AGENTS/tools/whats-new-stand/run.sh [--no-build]
AGENTS/tools/whats-new-stand/stand.sh build [--pro] <version>... | old <tag> | start <binary> [mode] | stop | status | log [n] | reset | user <login> <password> [--admin] | seen
AGENTS/tools/whats-new-stand/seed.sh
NODE_PATH=<playwright> node AGENTS/tools/whats-new-stand/check.cjs <phase>
NODE_PATH=<playwright> node AGENTS/tools/whats-new-stand/shoot-docs.cjs [out.png]
NODE_PATH=<playwright> node AGENTS/tools/whats-new-stand/shoot-features.cjs [feature...]
```

## Examples

The whole community check from an empty stand, about five minutes:

```
$ AGENTS/tools/whats-new-stand/run.sh
== upgrade
PASS the dialog opens for a user who existed before the upgrade
...
ALL PASSED
```

It downloads `v2.20.24`, creates `admin` / `admin123` and `user1` / `user1pass1` with it, replaces
it by this work copy built as `2.21.0`, then as the patch `2.21.1`, then starts the modes `off`
and `current_plan`, then a new installation on `:3106`.

One phase by hand, after a change to the dialog:

```
$ AGENTS/tools/whats-new-stand/stand.sh build 2.21.0 && AGENTS/tools/whats-new-stand/stand.sh start 2.21.0
$ NODE_PATH=~/.npm/_npx/9833c18b2d85bc59/node_modules node AGENTS/tools/whats-new-stand/check.cjs upsell
PASS Hosts has the Pro badge
8 passed, 0 failed
```

What the server keeps for each user:

```
$ AGENTS/tools/whats-new-stand/stand.sh seen
user1.whatsNew.seenVersion|"2.21"|admin
user2.whatsNew.seenVersion|"2.21"|user1
```

The Pro build (needs the git-ignored `go.work` that points at `pro_impl`):

```
$ AGENTS/tools/whats-new-stand/stand.sh build --pro 2.21.0 && AGENTS/tools/whats-new-stand/stand.sh start 2.21.0-pro
$ node AGENTS/tools/whats-new-stand/check.cjs pro
```

The screenshots the dialog shows, one PNG per feature in `AGENTS/tmp/whats-new-stand/shots/features`
(needs the Pro stand up and seeded; adds a managed inventory and a workflow to it):

```
$ node AGENTS/tools/whats-new-stand/shoot-features.cjs
.../shots/features/ai-agents.png
.../shots/features/hosts.png
$ node AGENTS/tools/whats-new-stand/shoot-features.cjs hosts      # one feature
$ cwebp -q 82 -resize 1440 810 hosts.png -o web/src/whats-new/2_21/images/hosts.webp
```

## Traps

- `build` runs the Vite build, which empties `api/public`: do not run Go tests of the `api`
  package at the same time. A community build after a Pro build needs `build` again, the web UI
  is rebuilt each time.
- The stand has no license, so `check.cjs pro` checks the Pro and Enterprise plans by replacing
  `plan_tier` of `GET /api/info` in the browser. The server side of `plan_tier` is covered by
  `api/system_info_test.go` only.
- `shoot-features.cjs` has no license either: for the Pro features it gives the browser the
  feature flags of `GET /api/info`, and for the Hosts page the list of hosts (`HOST_ROWS`). The
  pictures show the real pages with that data, not a licensed server.
- Every slide of the dialog is on the page at once, and Playwright takes them all for
  visible: look for a control of the slide shown under `ACTIVE` (the slide that is not
  `inert`), and turn to a slide before clicking in it (`slide` in `check.cjs`).
- A swipe of a trackpad is `gesture(..., 'mouse', ...)` in `check.cjs` (CDP
  `Input.synthesizeScrollGesture`), not `page.mouse.wheel`: that one is a notch of a mouse
  wheel, which Chrome smooths and snaps after each, so a row with CSS scroll snap hardly
  moves by it.
- The dialog grows to its size when it opens. A mouse press sent at once lands beside the
  slide: wait until the focus is on the title (`gestures` in `check.cjs`).
- While a slide turns, two slides are on the screen: `await settled(page)` before a click or
  a measurement (`check.cjs`).
- The dialog moves the row to a slide inside the frames of the page. A script that reads the
  place of the row in a frame of its own reads it before the dialog has moved it, one frame
  late: read it in a task after the frame (`watch` in `check.cjs`).
- The mouse takes the row 5 px after it was pressed and the row moves from there, so the row
  stays 5 px behind a mouse that drags it.
- The text of a slide ends with the **Learn more** link, and the mouse does not drag by a link:
  press on the words (`WORDS` in `check.cjs`, their first line), not in the middle of the block.
- Each check sets the value it starts from, but a script of your own that leaves a user "not
  seen" makes the dialog open over the menu the next check clicks.
- The versions in the checks (`2.21`, `"2.20"`) are those of the newest release in
  `web/src/whats-new`. Change them in `check.cjs` and `run.sh` when a release is added.
- Data lives in `AGENTS/tmp/whats-new-stand` (git-ignored); `reset` deletes the database and the
  config, not the binaries.
