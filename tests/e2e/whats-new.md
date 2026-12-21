# What's new dialog

The dialog shows the new features of a minor release as slides, one feature at a time with its screenshot. It opens once for a user who has not seen that release, and the server remembers that the user closed it.

The features of release 2.21, in the order of their slides:

| Slide | Title | Badge |
| --- | --- | --- |
| 1 | **Run AI coding agents as tasks** | none |
| 2 | **Edit inventory hosts in the interface** | none |
| 3 | **Help next to every form** | none |
| 4 | **See every host your tasks reach** | **Pro** |
| 5 | **Start workflows on a schedule** | **Pro** |

Under the slides there is one dot per feature, and nothing else: no arrows. The slides can also be dragged (case 14); a click on a slide turns nothing. "Turn to slide N" below means: click dot N. The number of dots is the number of features.

Run cases 1–3 in order: they share the database and replace the binary twice. Every other case stands alone and starts from the state its first step sets. The letters **A** and **B** stand for the IDs of the users `admin` and `user1`, **P** for the project ID and **T** for the task ID, all recorded in the fixture.

The value the server keeps for a user is the row `user<ID>.whatsNew.seenVersion` of the `option` table. Read it with a database client:

```sql
select value from option where key = 'user<ID>.whatsNew.seenVersion';
```

"No row" below means the query returns nothing. "Mark user X as not having seen 2.21" means: signed in as X, send `POST /api/user/options` with the body `{"key":"whatsNew.seenVersion","value":"\"2.20\""}` and expect status `200`.

## Fixture

Use the English UI and a desktop browser window at least 1024 px wide. The stand keeps one database for the whole suite. Do not set `whats_new.mode` or `SEMAPHORE_WHATS_NEW_MODE` unless a case says so.

Prepare four binaries:

| Name | What it is |
| --- | --- |
| **old** | The released `v2.20.24` community binary. It has no What's new dialog. |
| **new** | The community build of the PR branch, built with `-ldflags "-X github.com/semaphoreui/semaphore/util.Ver=2.21.0"`. |
| **patch** | The same sources, built with `util.Ver=2.21.1`. |
| **pro** | The Pro build of the PR branch (`VUE_APP_BUILD_TYPE=pro_selfhosted`, the Pro module), built with `util.Ver=2.21.0`. Needed for case 9 only. |

1. Start **old** on an empty database. Create the administrator `admin` with the CLI (`semaphore user add --admin --login admin …`).
2. Signed in as `admin`, create the user `user1` (not an administrator), the project **Whats New QA** and add `user1` to it with the role **Manager**. Record the IDs as **A**, **B** and **P**.
3. In the project, register a local repository with the Bash script `ok.sh` (`echo ok`), create a Bash template **ok** that runs it, and run it once. Wait for the status `success`. Record the task ID as **T**.
4. Check the baseline: neither **A** nor **B** has a row in `option`.
5. Stop **old**.

Wait for a state, not for a time. After a page is loaded, the dialog is the element with `data-testid="whatsNewDialog"`. Where a step says the dialog opens, it must be visible within 10 seconds of the page load; if it is not, record the URL, the `release` and `whats_new_mode` fields of `GET /api/info`, and the user's row, and count the step as failed. Where a step says the dialog does not open, wait until the page shows its content, then 2 more seconds.

## 1. A user who existed before the upgrade sees the dialog once

1. Start **new** on the same database. `GET /api/info` as `admin` returns `"release": "2.21"`, `"plan_tier": ""` and `"whats_new_mode": "all"`.
2. Sign in as `admin` and open `/project/<P>/history`. The dialog opens. Its title is **What's new in Semaphore 2.21**. It shows slide 1 only, and has five dots. The keyboard focus is on the title.
3. With the dialog still open, **A** has no row.
4. The dialog has no button to confirm: its only buttons are the cross and the **Upgrade to Pro** buttons. Click the cross in the upper right corner of the dialog. The dialog closes. The row of **A** holds `"2.21"`.
5. Reload the page. The dialog does not open.
6. Sign in as `admin` in a second browser profile and open the same page. The dialog does not open.

## 2. Every way of closing the dialog is remembered

Repeat steps 1–3 for each row of the table, signed in as `user1`.

1. Mark `user1` as not having seen 2.21. The row of **B** holds `"2.20"`.
2. Open `/project/<P>/history`. The dialog opens.
3. Close it the way the row says. The dialog closes and the row of **B** holds `"2.21"`.

| Way of closing |
| --- |
| Press Esc |
| Click the dimmed page outside the dialog |

## 3. A patch of the same release does not open the dialog

1. Stop **new** and start **patch** on the same database. `GET /api/info` returns a `version` that starts with `2.21.1` and `"release": "2.21"`.
2. Sign in as `admin` and open `/project/<P>/history`. The dialog does not open.
3. The row of **A** still holds `"2.21"`.

## 4. A user created after the upgrade does not get the dialog

1. On **new** or **patch**, signed in as `admin`, create a user with a name not used before (**Users → New User**), not an administrator. Record its ID as **C**.
2. Before that user signs in, the row of **C** holds `"2.21"`.
3. Add the user to the project **Whats New QA**. Sign in as that user and open `/project/<P>/history`. The dialog does not open.

## 5. The first administrator of a new installation does not get the dialog

1. Start **new** on a second, empty database. Create the administrator with `semaphore user add --admin --login admin …`.
2. Before the first sign-in, the row of that administrator holds `"2.21"`.
3. Sign in and open any page. The dialog does not open. The row is unchanged.

## 6. The dialog can be opened again, and that changes nothing

1. Signed in as `admin`, with the row of **A** holding `"2.21"`, open `/project/<P>/history`. The dialog does not open.
2. Click the account name in the lower left corner, then **System Information**. Next to the version there is a **What's new** button. Click it. System Information closes and the dialog opens.
3. Click the cross in the upper right corner of the dialog. The row of **A** still holds `"2.21"`.
4. Signed in as `user1`, with the row of **B** holding `"2.21"`, click the account name in the lower left corner. The menu has no **System Information** item. The item with the version shows **What's new** under the version.
5. Click that item. The dialog opens. Press Esc. The row of **B** still holds `"2.21"`.

## 7. The dialog does not open over a task opened by a link

1. Mark `user1` as not having seen 2.21.
2. Signed in as `user1`, open `/project/<P>/history?t=<T>` in a new tab. The task log opens. The dialog does not open, and the row of **B** still holds `"2.20"`.
3. Close the task log with the cross in its header. The address no longer contains `t=`. The dialog opens.
4. Press Esc. The row of **B** holds `"2.21"`.

## 8. A paid feature has a badge, and only who manages the license gets the Upgrade button

Run on **new** with both rows holding `"2.21"`. Open the dialog as in case 6.

1. As `admin`: slides 1, 2 and 3 have no badge and no button.
2. As `admin`: slides 4 and 5 have the badge **Pro** and a filled button **UPGRADE TO PRO** (the label is `Upgrade to Pro`, shown in capitals). The button is a `<button>` without an address: the dialog has no link that leads to a page where a license is sold.
3. As `admin`: on slide 4, **Learn more** ends the text of the slide, after its last sentence; the **UPGRADE TO PRO** button is alone under the text. **Learn more** leads to `https://semaphoreui.com/docs/user-guide/hosts` in a new tab. Slide 3 has no **Learn more**.
4. As `admin`: on slide 4, click **UPGRADE TO PRO**. The dialog **Upgrade to Semaphore PRO** opens over the What's new dialog, which stays visible underneath. Press the ← key: the What's new dialog underneath still shows slide 4. Press Esc: only **Upgrade to Semaphore PRO** closes. Press the ← key: slide 3 is shown.
5. As `user1`: slides 4 and 5 have the badge **Pro**, no button, and the text **Contact your admin to activate PRO features.**

⚠️ In a community build the dialog **Upgrade to Semaphore PRO** of step 4 has a title and no content: `GET /api/subscription` answers `404` there. The same happens for every other **Upgrade to PRO** button of a community build; it is not part of this feature. Its content is checked in case 9, on a Pro build.

## 9. The Upgrade button is offered only above the current plan, and opens the subscription dialog

⚠️ Draft for the rows with a license. The stand the suite was written on has no license key, so the rows **Pro** and **Enterprise** were checked with the `plan_tier` field of `GET /api/info` replaced in the browser, not with an activated license. Run them with real keys before relying on them.

Run on **pro**. For each row, activate the license the row names (**Upgrade to PRO or EE** in the account menu), reload, open the dialog as in case 6 and turn to slide 4. A Pro feature here is **See every host your tasks reach** (slide 4); the release has no Enterprise feature, so the last column is checked by the unit test `whats-new-dialog.spec.js` only.

| License | User | Next to a Pro feature | Next to an Enterprise feature |
| --- | --- | --- | --- |
| none | `admin` | badge **Pro**, button **UPGRADE TO PRO** | badge **Enterprise**, button **UPGRADE TO ENTERPRISE** |
| none | `user1` | badge **Pro**, text **Contact your admin to activate PRO features.** | badge **Enterprise**, text **Contact your admin to activate Enterprise features.** |
| Pro | `admin` | badge **Pro**, nothing else | badge **Enterprise**, button **UPGRADE TO ENTERPRISE** |
| Pro | `user1` | badge **Pro**, nothing else | badge **Enterprise**, text **Contact your admin to activate Enterprise features.** |
| Enterprise | any | badge **Pro**, nothing else | badge **Enterprise**, nothing else |

Then, without a license, as `admin`:

1. On slide 4, click **UPGRADE TO PRO**. The dialog **Upgrade to Semaphore PRO** opens over the What's new dialog, which stays visible underneath. It has the field **Enter your PRO or EE key** and the buttons **Activate New Key**, **Buy Pro** and **Get 30-day free trial**.
2. Press Esc. Only **Upgrade to Semaphore PRO** closes.
3. Press Esc again. The What's new dialog closes.

## 10. The API refuses a value that is not a release, and never touches another user

Signed in as `user1`, with the row of **B** holding `"2.21"` and the row of **A** holding `"2.21"`, send each request below to `POST /api/user/options` with content type `application/json`.

| Body | Expected status | Expected JSON `error` |
| --- | --- | --- |
| `{"key":"whatsNew.seenVersion","value":"\"abc\""}` | `400` | `whatsNew.seenVersion must be a release as a JSON string, for example "2.21"` |
| `{"key":"whatsNew.seenVersion","value":"2.22"}` | `400` | the same |
| `{"key":"whatsNew.seenVersion","value":"\"2.22.1\""}` | `400` | the same |
| `{"key":"whatsNew.seenVersion","value":"\"\""}` | `400` | the same |
| `{"key":"whatsNew.seenVersion","value":"2.22.1"}` | `400` | `user option value must be valid JSON` |
| `{"key":"user<A>.whatsNew.seenVersion","value":"\"2.19\""}` | `400` | `unknown user option key` |

After all six requests the rows of **A** and **B** still hold `"2.21"`. The same request without a session cookie returns `401`.

## 11. Deleting a user removes the value

1. Create a user as in case 4 and record its ID as **D**. The row of **D** holds `"2.21"`.
2. As `admin`, delete that user (**Users**, the delete button of its row, confirm). The request returns `204`.
3. **D** has no row.

## 12. The administrator can stop the dialog opening, or hide what the license lacks

1. Stop the server and start **new** with the environment variable `SEMAPHORE_WHATS_NEW_MODE=off`. `GET /api/info` returns `"whats_new_mode": "off"`.
2. Mark `user1` as not having seen 2.21 and open `/project/<P>/history` as `user1`. The dialog does not open. The row of **B** still holds `"2.20"`.
3. Open the dialog from the version item of the account menu. It opens and has five dots. Press Esc. The row of **B** holds `"2.21"`.
4. Stop the server and start **new** with `SEMAPHORE_WHATS_NEW_MODE=current_plan`. `GET /api/info` returns `"whats_new_mode": "current_plan"`.
5. Mark `user1` as not having seen 2.21 and open `/project/<P>/history` as `user1`. The dialog opens and has three dots. Turn through the slides: they are **Run AI coding agents as tasks**, **Edit inventory hosts in the interface** and **Help next to every form**. No slide has a badge, an **Upgrade to Pro** button or a **Contact your admin** text.
6. Press Esc. The row of **B** holds `"2.21"`.
7. Stop the server and start it with `SEMAPHORE_WHATS_NEW_MODE=sometimes`. The server does not start and prints `whats_new.mode must be all, current_plan or off`.

## 13. The features are slides with a screenshot each, turned by hand only

Run on **new**, signed in as `admin`, with the row of **A** holding `"2.21"`. Open the dialog as in case 6.

1. The dialog shows slide 1: a screenshot, the title **Run AI coding agents as tasks** and its text. No other feature is visible. Dot 1 is highlighted. Press the ← key: slide 1 is still shown.
2. Wait 10 seconds without touching anything. Slide 1 is still shown. (The duration is the thing under test: the slides must not turn on their own.)
3. Click dot 2. Slide 2 is shown: **Edit inventory hosts in the interface**, with its own screenshot; dot 2 is highlighted.
4. Press the → key twice. Slide 4 is shown: **See every host your tasks reach**. Press the ← key. Slide 3 is shown.
5. Click the screenshot of the slide. Slide 3 is still shown: a click on the screenshot turns nothing. Press the → key. Slide 4 is shown. (A click on a slide takes the keyboard focus out of the dialog; the keys must turn the slides after it too.)
6. Click the text under the screenshot. Slide 4 is still shown. Press the ← key. Slide 3 is shown.
7. Click dot 5. Slide 5 is shown: **Start workflows on a schedule**. Press the → key: nothing changes.
8. For each of the five slides, the screenshot is loaded (not a broken image) and its address starts with the address of the stand: in the network panel of the browser no request of the dialog goes to another host.
9. Close the dialog with the cross and open it again as in case 6. Slide 1 is shown.
10. Narrow the browser window to 320 px and open the dialog. The slide and the five dots fit the width of the window without a horizontal scroll bar.

## 14. The slides are dragged with the mouse and swiped with a finger or on a trackpad, one slide per swipe

Run on **new**, signed in as `admin`, with the row of **A** holding `"2.21"`. Open the dialog as in case 6. Steps 1–9 use the mouse; steps 10–14 a touch screen, or the touch emulation of the browser's developer tools (turn it on, reload the page, open the dialog again); steps 15–19 a trackpad.

1. Move the pointer over the text of slide 1. The cursor is an open hand. Press the mouse button on the screenshot and move the pointer slowly about 300 px to the left without letting go. The slide sets off with the pointer without a jump, moves with it, and slide 2 comes in beside it. Let go. Slide 2 is shown, not slide 3.
2. Drag the screenshot about 300 px to the right. Slide 1 is shown.
3. Drag the screenshot of slide 1 about 200 px to the right. The slide does not move. Slide 1 is still shown.
4. Press the mouse button on the screenshot, move the pointer about 60 px to the left, hold it still for a second, then let go. The slide returns to its place. Slide 1 is still shown.
5. Press the mouse button on the screenshot, move the pointer about 60 px to the left fast and let go while it still moves: a flick. The slide goes on to the left at the speed it had, without standing first, and slide 2 comes into place. Click dot 1.
6. Press the mouse button on the screenshot, move the pointer slowly about 400 px to the left, more than half of the slide, then move it fast to the right and let go while it still moves. Slide 1 returns: a flick goes the way it was thrown, however far the slide was dragged.
7. Put the pointer over the screenshot of slide 1, press the → key and at once, before slide 2 is in place, press the mouse button and move the pointer to the right. The slides stop going to slide 2 and follow the pointer from where they were. Let go when slide 1 is back in place. Slide 1 is shown. (Too late, slide 2 is in place already and the drag is that of step 2: it also ends on slide 1.)
8. Press the mouse button on the text of the slide and move the pointer 300 px to the left. Slide 2 is shown. No text is selected. Click dot 1.
9. Press the mouse button on the screenshot of slide 1 and move the pointer to the left edge of the window and beyond, further than the dialog is wide. The slides stop when slide 2 is in place: slide 3 never comes into view. Let go. Slide 2 is shown. Click dot 1.
10. With a finger, swipe the text of slide 1 to the left. The slide moves with the finger; slide 2 is shown.
11. Swipe the screenshot to the right. Slide 1 is shown.
12. Move the finger down over the slide. No slide is turned.
13. Tap the screenshot. Slide 1 is still shown: a tap turns nothing.
14. Flick slide 1 to the left as hard as you can. Slide 2 is shown, not slide 3.
15. On a computer with a trackpad, without touch emulation: put the pointer over the screenshot of slide 1 and move two fingers slowly to the left on the trackpad, about a third of its width. The slide moves with the fingers while they move: it is not turned at once. Lift the fingers. Slide 2 comes into place. The browser does not go back or forward in its history.
16. Put the pointer over the text of the slide and move two fingers to the right. Slide 1 is shown. Move two fingers a little to the left and lift them. The slide moves and returns; slide 1 is still shown.
17. Move two fingers up and down. No slide is turned.
18. Move two fingers to the left as far and as fast as the trackpad allows, in one move. The slides stop when slide 2 is in place: slide 3 never comes into view.
19. Swipe to the left again, twice, lifting the fingers between the swipes. Slide 3 is shown after the first swipe and slide 4 after the second.

⚠️ Steps 15–19 are a draft: they were run with scroll gestures the test browser made (as it takes them from a trackpad), not with a real trackpad. Step 19 in particular depends on when the system stops the inertia of a swipe. Steps 1 and 5–7 were run with a mouse the test browser moved, where the position of the slide was read frame by frame; by hand they are judged by eye.
