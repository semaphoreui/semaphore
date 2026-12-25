# Persian localization

## Fixture

Use a Community stand built from the branch, with password login, TOTP and TOTP recovery enabled
(`mfa.totp.enabled` and `mfa.totp.allow_recovery`). Use Chromium at 1440 × 960 unless a step
specifies another size. Cases 5–9 use a local Bash runner. Case 10 needs a Workflows-enabled
server and the PR frontend. Case 11 names the required Secret Storage feature for each step.

1. On a fresh stand create a password account named **locale-admin** (display name **Locale Admin**,
   password `FaOwner-Test-2741`) with permission to create projects. As that user, create
   **Persian UI QA** with demo content off. Record its ID as **P**. The project has no repositories.
   Leave the owner's language at **System**.
2. Create a separate password account named **locale-mfa** with the test password `FaMfa-Test-6182`.
   As that user, enable TOTP and sign out. Leave the language at **System**.
   Use `Wrong-For-Either-9357` as the incorrect password for either account.
3. Use a fresh browser profile for each indicated browser language, with no cookies or saved
   language. Set the preferred browser language before opening Semaphore. Keep developer tools
   available to inspect document attributes, rendered fonts and network responses.
4. As **locale-admin**, create a second empty project named **Task log QA**. In a
   directory readable by the local runner, create an executable file named `locale-log.sh`:

   ```sh
   #!/bin/sh
   printf '%s\n' 'Checking /srv/git/qa' \
     '{"@agent":"text","text":"آزمون اجرا شد."}' \
     '{"@agent":"text","text":"Checked 12 files."}' \
     '{"@agent":"tool","id":"qa","name":"Read","input":{"path":"/srv/git/qa"}}' \
     '{"@agent":"result","id":"qa","text":"پرونده بررسی شد."}' \
     '{"@agent":"result","id":"other","text":"نتیجه ثبت شد."}'
   ```

   Add a local repository named **Locale log scripts** using that directory's absolute path and
   the **None** access key. Create the Bash task template **Read localization log** with this
   repository and script. Leave inventory, variable groups and runner tag empty.

5. For cases 6–9, start with the one successful task from case 5. In **Task log QA** create an
   integration named **Localization webhook** targeting **Read localization log**. On the local
   test stand choose **None** for authentication and create a single-integration alias. POST
   `{"fixture":"locale-check"}` once as JSON to its displayed loopback URL. Expect 204 and one
   integration history entry. Run the same template nine more times to give the project exactly
   11 tasks. Wait up to 60 seconds for the tasks to finish. Record the newest and oldest IDs.
6. For case 10, start a separate local Workflows stand with an empty SQLite database. On Linux
   amd64, these commands copy the server binary from the exact published image used for the test
   (source revision `91702c71f07344fcb055d8f6c02da83a09957abd`). All test traffic stays on
   loopback. Run the following in a terminal with Docker and OpenSSL:

   ```sh
   stand=$(mktemp -d)
   image=docker.io/semaphoreui/semaphore@sha256:de3cccc50145d1529ee6df72a1fe3b6b482973d18dca4499c8bee13942a65515
   container=$(docker create --platform linux/amd64 "$image")
   docker cp "$container:/usr/local/bin/semaphore" "$stand/semaphore"
   docker rm "$container"
   cat > "$stand/config.json" <<EOF
   {
     "interface": "127.0.0.1", "port": ":19352", "dialect": "sqlite",
     "sqlite": {"host": "$stand/test.sqlite"}, "tmp_path": "$stand/work",
     "cookie_hash": "$(openssl rand -base64 32)",
     "cookie_encryption": "$(openssl rand -base64 32)",
     "access_key_encryption": "$(openssl rand -base64 32)"
   }
   EOF
   "$stand/semaphore" migrate --config "$stand/config.json"
   "$stand/semaphore" user add --admin --login locale-admin --name "Locale Admin" \
     --email locale-admin@example.test --password FaOwner-Test-2741 --config "$stand/config.json"
   "$stand/semaphore" server --config "$stand/config.json"
   ```

   From the PR checkout in a second terminal, serve its frontend against this local backend:

   ```sh
   cd web
   npm ci
   VUE_APP_BUILD_TYPE=pro_selfhosted SEMAPHORE_DEV_API_URL=http://127.0.0.1:19352 \
     ./node_modules/.bin/vite --host 127.0.0.1 --port 19353 --strictPort
   ```

   Open `http://127.0.0.1:19353` and sign in as **locale-admin**. Create **Task log QA**,
   **Locale log scripts** and **Read localization log** as in step 4, using a local absolute path
   readable by this server process. Create **Localization workflow** with one task node using
   that template. Save and run it once. Record the project, workflow and run IDs. Wait up to
   60 seconds for success. If it times out, record the run ID, status and last task output.
   Stop both local processes after case 10.

7. For case 12, use the same test accounts on a local stand with password login and TOTP recovery.
   Configure an LDAP provider with ID `qa-ldap` and display name **QA Directory**, and an OIDC
   provider with ID `qa-oidc` and display name **QA SSO**. The case only displays the provider
   choices. Local test endpoints suffice. Leave the owner's two-factor authentication off.

Run cases 1–3 in order. Case 4 is independent. Cases 5–9 share **Task log QA**. Cases 10 and 11
specify their own edition requirements. At each step,
wait for the named heading, panel or response, allowing up to 12 seconds on a local stand.
If it does not appear, record the route, the document's `lang` and `dir`, and the missing result.

## 1. Detect Persian before login

1. In a **fa-IR** profile open `/project/<P>/repositories` while signed out. The login heading
   reads **ورود به حساب کاربری**. Inspect the document element for `lang="fa"` and `dir="rtl"`.
2. Submit **locale-admin** with `Wrong-For-Either-9357`. The login POST returns 401, the form shows
   **نام کاربری یا گذرواژه اشتباه است**, and a GET of `/api/user` in the same session still returns 401.
3. Sign in with the fixture password. The original repositories page opens with the heading
   **مخازن**, the sidebar at the right edge, and `GET /api/user` returns 200. Inspect the heading:
   its font family includes **Vazirmatn**. Verify that the Vazirmatn font face is loaded and that
   the network request for its WOFF2 file uses the stand's own origin.

## 2. Read a Persian dialog and switch to English

1. Open a new repository. The title is **مخزن جدید**. Enter `/srv/git/qa` in **URL یا مسیر**.
   The input has a computed direction of `ltr` inside the RTL page.
2. Open the dialog's help. At desktop width the panel sits to the left of the dialog, is titled
   **ویرایش مخزن**, and displays the example `git@github.com:org/repo.git` left to right.
3. Close the help and cancel the dialog. The project's repository list is still empty.
4. Choose **English** in the sidebar's language menu. Reload the page. The heading is
   **Repositories**, the document is `en` and `ltr`, and the sidebar is at the left edge.
5. Open **New Repository** and its help. **Edit Repository** opens to the right of the dialog.
   The Git example is still left to right. Close the help and cancel. The list is still empty.

## 3. Override an English browser and restore its default

1. In a fresh **en-US** profile open the same repositories URL. The login heading reads
   **Enter to your account**. Sign in as **locale-admin**. The project heading is **Repositories**.
2. Choose **فارسی** in the language menu and reload. The same project now shows **مخازن** with
   `lang="fa"` and `dir="rtl"` even though the browser's preferred language is English.
3. Resize the viewport to 390 × 844 and open `/project/<P>/settings`. Open the page's help.
   Its title reads **تنظیمات پروژه** and both horizontal edges of the panel are within the viewport.
   Close it. The project name field still contains **Persian UI QA**.
4. Restore the desktop viewport and open the repositories page. Choose **System** in the language
   menu and reload. **Repositories** is back, with an English, left-to-right document.

## 4. Read the two-step verification and recovery screens

1. In a fresh **fa-IR** profile open the repositories URL. Submit **locale-mfa** with `Wrong-For-Either-9357`: the login POST returns 401
   and the password form shows **نام کاربری یا گذرواژه اشتباه است**. Retry with `FaMfa-Test-6182`.
   The next heading is **تأیید دومرحله‌ای**. The page shows six code positions
   and the instruction **برای دریافت کد تأیید، برنامهٔ احراز هویت را روی تلفن همراه خود باز کنید.**
2. Select **استفاده از کد بازیابی**. The new heading is **بازیابی حساب کاربری**, the code field
   is labeled **کد بازیابی** and accepts left-to-right text, and the submit button reads **ارسال**.
3. Select **بازگشت به تأیید دومرحله‌ای** without submitting a code. The verification heading
   returns. In that session `GET /api/user` still returns 401 with `error` set to `TOTP_REQUIRED`.
4. Select **بازگشت به صفحهٔ ورود**. The Persian password login heading returns.

## 5. Read a task log with ordinary output and a structured event

1. As **locale-admin**, run **Read localization log** with the message **Localization check**.
   Record the task ID as **T**. Wait up to 60 seconds for success and for all six script lines to be
   available in the raw log. If a line is missing, record T, its status and the last output line.
2. With the interface set to Persian, open T. The **لاگ اجرا** tab displays `Checking /srv/git/qa`
   and **Checked 12 files.** left to right, and **آزمون اجرا شد.** right to left. Their
   timestamps start at the same horizontal position. For a run just completed, the status bar
   names **Locale Admin**, gives the start time with **پیش**, and gives the duration in Persian.
   Expand **Read**. Its argument `path: /srv/git/qa` is left to right. The tool result
   **پرونده بررسی شد.** and the separate result **نتیجه ثبت شد.** both start at the right edge.
3. Open **جزئیات**. In **اطلاعات الگو** the template link reads **Read localization log**.
   In **اطلاعات اجرا** the message still reads **Localization check**.
4. Switch to English and reopen T. The tabs read **Log** and **Details**. The status bar reads
   **Started by Locale Admin at** followed by the time. The relative time and duration now use English.
   The timestamps remain in the same column. Expand **Read** again. The English message starts on
   the left, and the Persian message and both Persian results start on the right.

## 6. Inspect schedules and integration authentication

1. In Persian open **Task log QA** and start a new cron schedule. Open **دورهٔ تکرار** and select
   **هفتگی**. The weekdays include **یکشنبه** and **شنبه**. Select **شنبه**.
2. Change the frequency to **سالانه**. The month selector includes **ژانویه**. Cancel. The
   project's schedule list is still empty.
3. Reopen cron scheduling and turn on **نمایش عبارت cron**. Enter `15 3 * * *`. The value
   reads left to right. Under **زمان اجرای بعدی** the columns read **منطقهٔ زمانی**, **تاریخ**
   and **زمان**. The first row shows the configured server zone and the second is labeled **محلی**.
   Cancel without saving.
4. Choose **اجرای یک‌باره** in the new-schedule menu. The field reads **زمان اجرا**, with the
   suffix **به وقت** followed by the server zone, and the checkbox reads **حذف پس از اجرا**.
   The timezone hint preserves `SEMAPHORE_SCHEDULE_TIMEZONE` and `schedule.timezone` as code.
   Cancel. The schedule list is still empty.
5. Start a new integration. The target field reads **الگوی وظیفه برای اجرا**. Select **توکن**
   for authentication. The header field reads **سرآیند احراز هویت**. Cancel. **Localization
   webhook** is still the only integration and keeps its original authentication method.

## 7. Check variable editors, secret warnings and dialog actions

1. In Persian open a new variable group. In **متغیرها**, switch between JSON and YAML. In
   each editor the expand button is on the physical right and the start of the first code
   line remains reachable on the left.
2. Open **اسرار** and add a secret variable. The warning mentions **متن آشکار در لاگ‌های Ansible**.
   Cancel without adding a value.
3. Open these dialogs from the project or administrator menu. In Persian each listed control is
   to the right of both footer buttons. In English it is to their left. Verify the centers of the
   cancel and save buttons are unobstructed. Close each dialog without saving.

   | Dialog | Control |
   | --- | --- |
   | New project | Demo data checkbox, also at 390 × 900 |
   | New global runner | Active checkbox |
   | New cron schedule | Active checkbox |

## 8. Open an integration call's detail drawer

1. From **Task log QA**, open the integration history and click the timestamp of the call for
   **Localization webhook**. In Persian the drawer opens against the left edge, opposite the
   project navigation. It identifies **Localization webhook**.
2. In English open the same call. The drawer now meets the right edge, opposite the navigation.
   The integration name is unchanged.

## 9. Navigate two pages of task history

1. In Persian open project settings at 2100 × 1000. The horizontal center of the settings form
   is at the viewport midpoint. At 1600 × 960 the desktop centering transform is removed.
2. Open task history and choose **10** rows per page. The newest recorded task is visible,
   Previous is disabled and Next is enabled. In Persian the Next arrow is on the left and points
   left. The arrow between the template name and the task number points right, toward the task.
   Click Next. Only the oldest recorded task is on page two and Next is disabled.
3. Click Previous. The newest task is back. Repeat in English: Next is on the right and points
   right, and navigation reaches the same two task IDs. The arrow from the template to the task
   now points left.

## 10. Mirror the workflow editor and run panel

Repeat in clean **fa-IR** and **en-US** profiles at 1440 × 960. Leave the account language at
**System**. Use **Localization workflow** and its successful run from the fixture.

1. Open a new workflow. The palette starts at 280 px. Its toggle lies on the canvas-facing
   edge. Click it: the palette shrinks to 60 px. Click it again: the palette returns to 280 px.
   The chevron points towards the palette when expanded and towards the canvas when collapsed.
   Leave the draft without saving.
2. Open the recorded run from the workflow list, or open
   `/project/<project ID>/repositories?w=<workflow ID>/<run ID>`. The panel is 720 px wide.
   In Persian it meets the left edge of the viewport, with its drag handle on the right. In
   English it meets the right edge, with the handle on the left.
3. Drag the handle 125 px towards the center of the underlying page. The panel grows to 845 px.
   Drag it back until the panel is 640 px wide. The resize changes the panel width in both languages.
4. At 600 × 850 the panel fills the width and its resize handle disappears. Return to desktop
   width. The success indicator is to the left of the node tile in Persian and to its right in
   English. The tile and indicator do not overlap.
5. Open **Permissions** on the workflow, then on its **Read localization log** template. On each
   page the action sits above the table, at the end opposite the project drawer. In Persian the
   tab reads **مجوزها** and the action **افزودن نقش** is on the left. In English **Add Role** is
   on the right. At 390 px the action still fits above the table. On a stand without custom role
   management the action is disabled.

## 11. Check secret storage availability and AWS labels

1. On Community, open Secret Storages in Persian. The page shows **مخازن اسرار فقط در نسخهٔ PRO
   در دسترس‌اند.** Open the new-storage menu. AWS Secrets Manager is disabled and the form stays closed.
2. **Draft for a licensed Enterprise stand.** With Enterprise secret storage management enabled, open
   a new **AWS Secrets Manager** storage. Check **ناحیهٔ AWS** and **شناسهٔ کلید دسترسی**.
   The source choices read **ذخیره در پایگاه داده**, **از متغیر محیطی** and **از فایل**. Select the
   environment and file choices in turn. The field below reads **نام متغیر محیطی** and **مسیر فایل**
   respectively. Select **استفاده از نقش IAM یا پروفایل نمونه**. The access key ID field becomes disabled.
   Cancel without entering credentials or saving.

## 12. Read the account security controls and enroll an authenticator

Repeat in clean **fa-IR** and **en-US** profiles on the local stand. Sign in with the fixture
password as **locale-admin**. Use **System** for the account language.

1. In the account menu open **Edit account**. In Persian, the tabs read **تنظیمات** and **امنیت**,
   the email badge reads **خصوصی**, and the save action reads **ذخیره**.
2. Select **امنیت** and **تغییر گذرواژه**. The password dialog also offers **ذخیره**. Cancel
   without entering a password. The security tab stays open.
3. Under **پیوند حساب**, the LDAP fields read **نام کاربری LDAP** and **گذرواژهٔ LDAP**.
   **پیوند** is disabled while both fields are empty. The choices retain the configured provider
   names **QA Directory** and **QA SSO**. The OIDC button reads **پیوند با QA SSO**.
4. Under **احراز هویت دومرحله‌ای**, enable **رمز یک‌بارمصرف مبتنی بر زمان**. A QR image loads
   and **کد بازیابی** appears above a nonempty left-to-right code. Turn the switch off again:
   the QR image and recovery code disappear, and the account remains signed in.
5. In English the corresponding tabs read **Settings** and **Security**. Check **Change password**,
   **Link QA SSO**, **Time-based one-time password**, and **Recovery code** in the same flow.

## Execution

Cases 1–9, case 12 and the Community edition check in case 11 passed in Chromium against the PR
frontend with SQLite. Case 10 passed with the PR frontend and the local Workflows server pinned
in fixture step 6. The AWS form labels, credential source choices and IAM-role toggle passed in Chromium
with fixture API responses. The Enterprise stand step is pending because no licensed test instance
was available.
