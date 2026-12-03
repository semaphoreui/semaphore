# Persian localization

## Fixture

Use a Community stand built from the branch, with password login, TOTP and TOTP recovery enabled
(`mfa.totp.enabled` and `mfa.totp.allow_recovery`). Use Chromium at 1440 × 960 unless a step
specifies another size. Case 5 uses the stand's local Bash runner.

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
4. For case 5, as **locale-admin**, create a second empty project named **Task log QA**. In a
   directory readable by the local runner, create an executable file named `locale-log.sh`:

   ```sh
   #!/bin/sh
   printf '%s\n' 'Checking /srv/git/qa' '{"@agent":"text","text":"آزمون اجرا شد."}'
   ```

   Add a local repository named **Locale log scripts** using that directory's absolute path and
   the **None** access key. Create the Bash task template **Read localization log** with this
   repository and script. Leave inventory, variable groups and runner tag empty.

Run cases 1–3 in order. Cases 4 and 5 use separate fixtures and can run independently. At each step,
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
   Record the task ID as **T**. Wait up to 60 seconds for success and for both script lines to be
   available in the raw log. If either is missing, record T, its status and the last output line.
2. With the interface set to Persian, open T. The **لاگ اجرا** tab displays `Checking /srv/git/qa`
   left to right and **آزمون اجرا شد.** right to left. The timestamps for both lines start at the
   same horizontal position. The status bar names **Locale Admin** and shows the start time.
3. Open **جزئیات**. In **اطلاعات الگو** the template link reads **Read localization log**.
   In **اطلاعات اجرا** the message still reads **Localization check**.
4. Switch to English and reopen T. The tabs read **Log** and **Details**. The status bar reads
   **Started by Locale Admin at** followed by the time. Both timestamps remain in the same column.
   The structured event's Persian text, template name and task message are unchanged.

All five cases passed in Chromium against the branch frontend and a local Community server with SQLite.
