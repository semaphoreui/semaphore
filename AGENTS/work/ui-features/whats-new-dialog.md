# What's new dialog

After an upgrade to a new minor release every user sees, once, a dialog with the features that
release added: a slider, one feature per slide with its screenshot. Paid features carry a **Pro** or **Enterprise** badge and, where the license does
not include them, a way to upgrade. The dialog can be opened again from **System Information** and
from the version in the user menu. An administrator can stop it opening or hide the upgrade
offers with `whats_new.mode`.

Status (2026-12-01): implemented on `feat/new_features_dialog`, task `TASK@36388BDDF2`, first
entry is release 2.21. The practices it follows and the ones it deliberately breaks are in
`RESEARCH@a60dbfcfc3` (the `research` MCP).

## How it decides

```mermaid
flowchart TD
  A[App.vue loaded /api/user, /api/info, /api/user/options] --> B{whats_new_mode is off?}
  B -- yes --> Z[Stay closed]
  B -- no --> C{release of /api/info is a release?}
  C -- no, dev build --> Z
  C -- yes --> D{An entry R in the build with seen < R <= release<br/>and something to list?}
  D -- no --> Z
  D -- yes --> E{Sign-in page, ?t= ?w= ?new_project=,<br/>or another dialog of App.vue open?}
  E -- yes --> F[Wait for the next change of the route]
  F --> E
  E -- no --> G[Open R, once per page load]
  G --> H[Closed any way: POST /api/user/options, seen = R]
```

- **A release is `major.minor`.** The server parses its own version (`util.MinorVersion`, from
  `util.Ver`, not from `util.Version()` with the commit glued on) and gives it as `release` in
  `GET /api/info`. A patch does not change `release`, so it cannot open the dialog. A development
  build (`Ver` is a branch name or `undefined`) has no release: nothing opens on its own and
  nothing is written. The interface never parses the full version.
- **What a user has seen** is the per-user option `whatsNew.seenVersion`: the row
  `user<ID>.whatsNew.seenVersion` of the `option` table, a JSON string such as `"2.21"`. The
  server accepts only that shape (`validateUserOptionValue` in `api/user_options.go`). The value
  only grows: the interface writes `R` only when `R` is newer than the stored value.
- **A new user is marked at creation.** `markReleaseSeen` in `db/sql/user.go` stores the release
  of the running build for a user made by `CreateUser` or `CreateUserWithoutPassword` (the API,
  LDAP/OIDC first login, `user add`, `setup`). So a new installation and an account made after
  the upgrade never get the dialog; an account older than the upgrade has no value or an older
  one and gets it. `ImportUser` (restore from a backup) does not mark. It lives in the store and
  not in the four callers so that a fifth caller cannot forget it; the price is that the store
  knows about the build version. A failure is logged and does not fail the creation.
- **Closing is what is remembered**, whatever closed the dialog (the cross, Esc, a click outside)
  and however it was opened. The dialog has no button to confirm (the owner removed **Got it**,
  2026-12-01), and no footer unless the build carries more than one release. Opening the dialog of a release already seen writes
  nothing. The release counts as seen in the page at once, whatever the server answers, and a
  failed request is not reported to the user.

## Decisions and why

- **State on the server, per user, in `option`.** The owner's requirement, and the only choice
  that holds in HA and on a second device. `localStorage` is not used at all.
- **No new route, table or dependency.** The value goes through the existing
  `GET/POST /api/user/options` with one more allow-listed suffix; `GET /api/info` got three
  additive fields: `release`, `plan_tier` (`""`, `pro`, `enterprise`, from the same `plan` the
  feature flags are computed from) and `whats_new_mode`. `pro_impl` and `pro_interfaces` are
  untouched: the tier is derived in `api/system_info.go` from the plan name (`enterprise_*` is
  Enterprise, any other plan is Pro).
- **Content is part of the build.** `web/src/whats-new/<release>/`: `release.js` holds the
  structure (id, edition, feature key, docs link), `<locale>.js` the texts, `images/<id>.webp`
  the screenshot of each feature. The structures are loaded with the application because they
  decide whether the dialog opens; the texts are a chunk per release and language (1–2 KB),
  loaded when the dialog opens. Nothing is fetched from outside, so it works air-gapped.
- **A slider, one feature per slide** (the owner's review, 2026-12-01; the first version was a
  list). A row of slides with our own dots and no arrows (the owner took the arrows away,
  2026-12-01): the dots show how many features there are and take the user to any of them.
  The slides turn by the dots, the ← → keys and by dragging, and never on their own — a timer
  takes the text away from a slow reader. A click on the screenshot turns nothing: it turned to
  the next slide for a day, and the owner took it away (2026-12-02); with it went the guard
  that swallowed the click ending a drag, as nothing in a slide but a link and a button, which
  the mouse does not drag by, answers a click. The ends do not wrap. The ← → keys are heard on the document while
  the dialog is open, not on the card: a click on the picture or the text of a slide moves the focus to the wrapper of the
  overlay, outside the card, and a handler on the card stopped answering (the owner's review,
  2026-12-01). They are ignored with a modifier (Alt+← is "back"), in a field, and while
  something is open over the dialog (`globalTop` of the overlay: the subscription dialog, the
  menu of the release selector). The screenshot is not a button for the keyboard or a screen
  reader: the dots and the keys already do the same, and the picture has no text. Every slide
  has the same height (room for three lines of text and the row of actions is kept), so the
  dialog does not jump.
- **The slides are a row the browser scrolls, with no library** (`WhatsNewDialog.vue`; the
  fourth make, 2026-12-01 to 12-02). Before it: the swipe of `v-window`, which knows no mouse;
  our own pointer and wheel handlers, which the owner rejected; Swiper (`swiper/vue`), which
  turned a slide at the first wheel event of a trackpad, and in its free mode ran through
  several slides by one swipe — a limit of ours on top of it the owner found worse still. The
  owner then asked for a make without Swiper and without a Vuetify slider, chose it and had
  the one on Swiper deleted (`swiper` is no longer in `web/package.json`). The slides stand
  in a row in a box with `overflow-x: auto` and CSS scroll snap, so a finger and two fingers on
  a trackpad move them as they scroll any page — under the fingers, with the system's own
  inertia — and the browser brings a slide into place. Nothing listens to a touch or to the
  wheel to move the row. **One swipe, one slide at most** is not left to `scroll-snap-stop:
  always`: Chrome runs past a slide on a hard flick all the same (measured on the stand: a
  finger thrown 600 px at 8000 px/s ended two slides on). Instead only the slide the row
  rests on and its two neighbours stand in the row (`range`); the others take no room
  (`margin-left: -100%`, hidden, still counted for the height), so there is nowhere further
  to scroll. When the scrolling has ended (`scrollend`; a timer of 150 ms without a scroll or
  wheel event where the browser has no such event) on a neighbour, the row is laid out around
  it, and the place of the row is corrected in the same turn of the page (`layOut`). Ours:
  the mouse dragging the row (pointer events of the mouse only; a third of a slide or a flick
  turns it), the dots and the keys — while the row slides to a
  slide, snapping is off (`WhatsNewTrack--free`) and the slides on the way stand in the row.
  `overscroll-behavior-x: contain` keeps a swipe at an end from being "back" of the browser.
- **The row slides to a slide by frames of ours, not by `scrollTo({ behavior: 'smooth' })`**
  (`slide`, 2026-12-02; the owner found the drag of the mouse laggy). Measured on the stand,
  frame by frame, the drag itself lost no frame and kept the row under the mouse in Chrome,
  Firefox and WebKit; the lag was at its two ends and after it. Let go while it moved, the
  row was handed to the smooth scrolling of the browser, which starts from rest: in Chrome
  and Firefox the row stood for two or three frames and set off again, in WebKit it was put
  on the slide at once, and every browser had a pace of its own. Now the row moves as a
  weight on a spring that does not swing (`sprung`, a closed formula of the time, so the
  pace does not depend on the frame rate) and starts at the speed it has — of the mouse that
  let it go, or its own when a dot or a key sends it on while it moves. At the start the row
  stood for the 5 px that make a press a drag and then jumped by them, and Chrome and
  Firefox took the first move back (the row was still held to a slide when it was written):
  now the row moves from where the mouse takes it. And a press while the row slid to a slide
  was ignored until it arrived, 0.3–0.6 s: now the mouse catches the row on its way. A
  flick decides the turn before the distance does: thrown back, the row returns however far
  it was dragged, so it is never thrown one way and sent the other. `scrollend` no longer
  means "arrived": the browser sends it after every frame of ours.
- **A screenshot per feature, one for all languages.** 1440x810 WebP (16:9, twice the width it
  is shown at), 30–70 KB each, in the bundle and so in the binary; the registry finds it by the
  id of the feature and gives its address as `image`. The pictures are of the English interface
  in the light theme: a picture per language and theme would be 34 files per feature. The
  picture has an empty `alt`: the title and the text beside it say what it shows.
- **Not the help compiler, not `src/lang`.** `web/vite/help` ties a document to a form (`form:`,
  field anchors, coverage checks) and a two-sentence text needs no markup. `src/lang` is loaded
  whole at start, and release texts would pile up there forever.
- **Plain text only.** Titles and texts are interpolated, never `v-html`; a test refuses markup,
  links and line breaks in them. Links are structure (`docs`), restricted by a test to
  `https://semaphoreui.com/docs/…`.
- **Learn more ends the text of the slide** (the owner's review, 2026-12-02; it stood in the
  row of the button before): an inline link after the last sentence, a space apart, that does
  not break from its icon. The row under the text holds only the offer — the button or
  "Contact your admin…" — and a slide without an offer has no such row; the slides are as high
  as one another all the same, as they stand in one flex row.
- **The badge is always shown on a paid feature**, also when the license includes it. GitLab's
  Pajamas shows the badge only below the needed plan; the owner asked for paid features to stand
  out, so only the **Upgrade** control depends on the license.
- **Who can upgrade.** The control follows the pages the dialog talks about (`Hosts.vue`,
  `Runners.vue`): a user with `canManageSystem` gets a filled button **Upgrade to Pro** or
  **Upgrade to Enterprise** (`whatsNewUpgrade` with `{edition}`), anyone else the existing
  `contact_admin_to_upgrade` texts. The button emits `i-subscription` and the subscription
  dialog opens over this one, in every build — as every other Upgrade button of the application
  does. The dialog has no link to the site (the owner replaced it, 2026-12-01).
- **A switch for the administrator** (`whats_new.mode`, `SEMAPHORE_WHATS_NEW_MODE`): `all`,
  `current_plan` (features the license lacks are not listed at all, so no badge and no offer),
  `off` (never opens on its own; by hand it does). Not in the owner's first request; added
  because every product in the research has one and the one without (Portainer) drew the loudest
  complaints. An unknown value stops the server at start.
- **A second way in.** **System Information** exists only for `canManageSystem`, so for everyone
  else the version item of the user menu became clickable and says **What's new**. Both entry
  points disappear when the build has nothing to show.
- **Three releases at most** are kept in the tree: each one costs a translation into every
  language of the interface and stays in the bundle.

## Add a release {#add-a-release}

A release gets an entry only when it has something worth a user's half minute. A release with no
entry opens nothing. Do this before the release is tagged:

1. Create `web/src/whats-new/<major>_<minor>/release.js` with one to five items (three is the
   aim). `edition` only for a paid feature, with the `feature` key the subscription dialog
   gets. `docs` only when a page describes exactly this.
2. Check every claim against the tree of the release, not against release notes:
   `git grep <term> <previous-stable-branch> -- web/src api db pro_interfaces` must find nothing,
   the same on the release branch must.
3. Write `en.js`: a title that says what the user gains (60 characters at most), a text of one or
   two plain sentences (240 at most).
4. Translate it into every language of `web/src/lang` — a file per language with the same ids. A
   name of a page or a button is written as that language's interface shows it (most labels are
   not translated; check `web/src/lang/<locale>.js`).
5. Take a screenshot of every feature: add a scenario per id to
   `AGENTS/tools/whats-new-stand/shoot-features.cjs`, run it against a Pro stand, look at each
   picture, then convert: `cwebp -q 82 -resize 1440 810 <id>.png -o
   web/src/whats-new/<major>_<minor>/images/<id>.webp`. A dialog is shot whole in a 1024x576
   window; a page is shot without the navigation. Use made-up data only: no real host names,
   keys or people.
6. Delete the oldest release when there are more than three.
7. `cd web && npx vitest run tests/unit/whats-new-content.spec.js` — it checks all of the above
   per language (`-t "locale=de "` for one), and that every feature has a 1440x810 picture.
8. Update the versions in `AGENTS/tools/whats-new-stand/check.cjs` and `run.sh`, then run
   `AGENTS/tools/whats-new-stand/run.sh`.

## Open, broken or deferred

- ⚠️ 2026-12-01: during a rolling upgrade of an HA cluster the request that stores the release
  can reach a node of the previous version, which answers 400 (it does not know the key). The
  page stays quiet and the dialog may open once more after a reload. Accepted.
- ⚠️ 2026-12-01: two tabs opened at once both show the dialog; each close writes the same value.
- ⚠️ 2026-12-01: in a community build the subscription dialog the button opens has a title and
  no content: `GET /api/subscription` answers 404 there (`pro/api/subscriptions.go`) and
  `SubscriptionForm.vue` renders nothing without the item. Every Upgrade button of a community
  build ends the same way; fixing it belongs to the subscription dialog, not to this one.
- ⚠️ 2026-12-01: the Pro and Enterprise rows of the Upgrade matrix were checked on a stand without
  a license, with `plan_tier` replaced in the browser; the server side of `plan_tier` is covered
  by `api/system_info_test.go` only. Case 9 of `tests/e2e/whats-new.md` is a draft until it is
  run with real keys.
- ⚠️ 2026-12-01: release 2.21 has no Enterprise item (nothing Enterprise-only is new in it), so
  the Enterprise badge is exercised by unit tests only.
- ⚠️ 2026-12-01: `plan_tier` treats every plan not named `enterprise_*` as Pro, an unknown plan
  name included, while `pro_impl` gives such a plan no features. Plan names come from signed
  tokens, so this needs a new plan in the portal to matter; add it to `planTier` then.
- The routes of the license (`/api/subscription`) check no permission on the server; the menu
  item is hidden by the interface only. Outside this work, recorded in the task journal.
- ⚠️ 2026-12-01: the stand the screenshots of 2.21 were taken on has no license. For
  `hosts.webp` and `workflow-schedules.webp` the browser was given the feature flags of
  `GET /api/info` as a license sets them, and for `hosts.webp` also the list of hosts
  (`HOST_ROWS` in `shoot-features.cjs`); the pages themselves are the real ones. Retake both on
  a licensed stand when one is at hand.
- ⚠️ 2026-12-02: the drag of the mouse was measured with a mouse the test browser moved
  (Chrome, Firefox and WebKit of Playwright, 60 frames a second), not with a hand on a real
  mouse or a screen of 120 Hz. `AGENTS/tools/whats-new-stand/check.cjs gestures` holds the
  three checks that failed before the change.
- ⚠️ 2026-12-02: the swipe of a trackpad and of a finger was checked in Chrome only, with
  scroll gestures the browser made itself (`gestures` in `check.cjs`), not with a real
  trackpad or phone. Not checked: Safari and Firefox; a browser without `scrollend`, where
  the row is taken to be at rest by a timer. A sideways swipe of a trackpad over the title or
  the dots scrolls nothing: there the browser may take it for "back".
- The screenshots show the English interface in the light theme, in every language and in the
  dark theme too.
- The item texts name the Hosts page in English in every language but Turkish, because that is
  what the interface shows there.

## Key files and references

- Server: `util/version.go`, `util/config_whats_new.go`, `db/Option.go` (`UserOptionKey`,
  `UserOptionWhatsNewSeen`), `db/sql/user.go` (`markReleaseSeen`), `api/user_options.go`,
  `api/system_info.go` (`planTier`), `pkg/apiclient/info.go`, `api-docs.yml`,
  `config.schema.yaml`, `tools/docsref/groups.json`
- Interface: `web/src/lib/whatsNew.js` (every rule as a pure function),
  `web/src/whats-new/index.js`, `web/src/components/WhatsNewDialog.vue`, `web/src/App.vue`
  (`offerWhatsNew`, `openWhatsNew`, `markWhatsNewSeen`), `web/src/components/SystemInfoDialog.vue`
- Tests: `util/version_test.go`, `util/config_whats_new_test.go`, `api/system_info_test.go`,
  `api/user_options_test.go`, `db/sql/user_test.go`, `web/tests/unit/lib/whatsNew.spec.js`,
  `whats-new-dialog.spec.js`, `whats-new-app.spec.js`, `whats-new-content.spec.js`
- Manual cases: `tests/e2e/whats-new.md`; the stand that runs them: `AGENTS/tools/whats-new-stand/`
- User documentation: `docs/docs/admin-guide/whats-new.md` (docs clone, branch
  `feat/new_features_dialog`)
- Per-user options in general: `user-options-unpinned-menu.md`
