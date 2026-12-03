# Persian localization

## Fixture

Use a Community stand built from the branch, with password login, TOTP and TOTP recovery enabled
(`mfa.totp.enabled` and `mfa.totp.allow_recovery`). Use Chromium at 1440 × 960 unless a step
specifies another size. No runner or remote Git repository is needed.

1. On a fresh stand create a password account named **locale-admin** with permission to create
   projects. As that user, create **Persian UI QA** with demo content off. Record the new project ID
   as **P**. It has no repositories, and this user is its owner. Leave the user's language at **System**.
2. Create a separate password account named **locale-mfa**. As that user, enable TOTP for the
   account and sign out. Leave its language at **System**. Use passwords chosen for this fixture.
3. Use a fresh browser profile for each indicated browser language, with no cookies or saved
   language. Set the preferred browser language before opening Semaphore. Keep developer tools
   available to inspect document attributes, rendered fonts and network responses.

Run cases 1–3 in order. Case 4 uses a separate account and can run independently. At each step,
wait for the named heading, panel or response, allowing up to 12 seconds on a local stand.
If it does not appear, record the route, the document's `lang` and `dir`, and the missing result.

## 1. Detect Persian before login

1. In a **fa-IR** profile open `/project/<P>/repositories` while signed out. The login heading
   reads **ورود به حساب کاربری**. Inspect the document element for `lang="fa"` and `dir="rtl"`.
2. Submit **locale-admin** with an incorrect password. The login POST returns 401, the form shows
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

1. In a fresh **fa-IR** profile open the repositories URL. Submit the correct password for
   **locale-mfa**. The next heading is **تأیید دومرحله‌ای**. The page shows six code positions
   and the instruction **برای دریافت کد تأیید، برنامهٔ احراز هویت را روی تلفن همراه خود باز کنید.**
2. Select **استفاده از کد بازیابی**. The new heading is **بازیابی حساب کاربری**, the code field
   is labeled **کد بازیابی** and accepts left-to-right text, and the submit button reads **ارسال**.
3. Select **بازگشت به تأیید دومرحله‌ای** without submitting a code. The verification heading
   returns. In that session `GET /api/user` still returns 401 with `error` set to `TOTP_REQUIRED`.
4. Select **بازگشت به صفحهٔ ورود**. The Persian password login heading returns.

All four cases passed in Chromium against the branch frontend and a local Community server with SQLite.
