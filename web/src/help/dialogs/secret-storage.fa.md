---
form: src/components/SecretStorageForm.vue, src/components/SecretSourceToggle.vue
skip: secretStorageSync-syncInterval
---

# ویرایش مخزن اسرار

مخزن اسرار، سرویس خارجی نگهداری و بازیابی مقادیر محرمانه است. Semaphore از HashiCorp Vault،
OpenBao، Devolutions Server، AWS Secrets Manager و Azure Key Vault پشتیبانی می‌کند. گروه متغیری
که با این مخزن ساخته شود، اسرار خود را در آن نگه می‌دارد. با فعال کردن همگام‌سازی می‌توانید اسرار
مخزن را به مخزن کلیدهای پروژه وارد کنید. نوع مخزن هنگام انتخاب **New Storage** تعیین می‌شود و در این پنجره
قابل تغییر نیست. فیلدها به نوع انتخابی بستگی دارند.

## نام {#secretStorage-name}

نام الزامی مخزن در زبانهٔ **Storages** مخزن کلیدها و انتخابگر **مخزن اسرار** هنگام ساخت گروه متغیر جدید نمایش داده
می‌شود.

## Server URL {#secretStorage-vaultURL}

برای HashiCorp Vault، OpenBao یا Devolutions Server نمایش داده می‌شود.

نشانی سرور را همراه با طرح اتصال وارد کنید، مانند `https://vault.example.com:8200`. این فیلد الزامی است.

## Mount {#secretStorage-vaultMount}

برای HashiCorp Vault یا OpenBao نمایش داده می‌شود و اختیاری است.

مسیر نصب موتور اسرار که داده‌ها را نگه می‌دارد. اگر خالی باشد، مقدار پیش‌فرض `secret` استفاده می‌شود.

## Namespace {#secretStorage-vaultNamespace}

برای HashiCorp Vault یا OpenBao نمایش داده می‌شود و اختیاری است.

فضای نام محل نگهداری اسرار. Vault Enterprise و HCP Vault Dedicated این قابلیت را دارند. OpenBao
نیز از نسخهٔ ۲٫۳ از آن پشتیبانی می‌کند. برای سرور فاقد فضای نام، فیلد را خالی بگذارید.

## منبع مقدار محرمانه {#secretSource-options}

برای همهٔ انواع مخزن، بالای فیلد رمز ورود Semaphore نمایش داده می‌شود: **Token** برای Vault و OpenBao،
رمز برنامه برای Devolutions Server، کلید محرمانهٔ AWS یا رمز کلاینت Azure.

منبعی که Semaphore مقدار محرمانه را از آن می‌خواند:

- **Store in DB**: مقدار را در همین پنجره وارد کنید. Semaphore آن را رمزنگاری و در پایگاه داده ذخیره می‌کند.
- **From ENV**: نام متغیر محیطی سرور Semaphore را وارد کنید. هر بار که مخزن استفاده شود، مقدار از آن متغیر
  خوانده می‌شود.
- **From File**: مسیر مطلق فایل روی سرور را وارد کنید. در هر بار استفاده، مقدار بدون شکست خط پایانی خوانده
  می‌شود. فایل باید در پوشهٔ اسرار سرور باشد (تنظیم `dirs.secrets`، پیش‌فرض `/tmp/semaphore`). مسیر دارای `..` رد می‌شود.

با تغییر منبع، فیلد زیر آن پاک می‌شود.

## Token {#secretStorage-vaultToken}

برای HashiCorp Vault یا OpenBao با منبع **Store in DB** نمایش داده می‌شود.

توکن احراز هویت Semaphore نزد سرور. توکن به مجوز خواندن اسرار نیاز دارد. مگر اینکه **Read only** فعال باشد،
مجوز نوشتن و حذف نیز لازم است.

برای مخزن جدید الزامی است. هنگام ویرایش مخزن موجود، فیلد خالی نمایش داده می‌شود. برای حفظ توکن
قبلی خالی بگذارید و برای تعویض، توکن جدید را وارد کنید.

## Env var name / Path to the file {#secretStorage-vaultTokenSource}

برای HashiCorp Vault یا OpenBao با منبع **From ENV** یا **From File** نمایش داده می‌شود.

نام متغیر محیطی یا مسیر فایل حاوی توکن. برای مخزن جدید الزامی است.

## Skip TLS certificate verification {#secretStorage-dvlsInsecureTls}

برای Devolutions Server نمایش داده می‌شود.

با این گزینه، Semaphore گواهی TLS سرور را بررسی نمی‌کند و واسطهٔ شبکه می‌تواند اسرار را بخواند.
گزینه را خاموش بگذارید و گواهی مورد اعتماد Semaphore را روی سرور نصب کنید.

## Vault ID {#secretStorage-dvlsKey}

برای Devolutions Server نمایش داده می‌شود.

شناسهٔ Vault حاوی اسرار در Devolutions Server. برای مخزن جدید الزامی است.

## App Key {#secretStorage-dvlsAppKey}

برای Devolutions Server نمایش داده می‌شود.

کلید هویت برنامه‌ای که Semaphore با آن وارد می‌شود. رمز همین هویت در **Secret** وارد می‌شود. برای مخزن
جدید الزامی است.

## Secret {#secretStorage-dvlsSecret}

برای Devolutions Server با منبع **Store in DB** نمایش داده می‌شود.

رمز برنامهٔ متناظر با **App Key**. برای مخزن جدید الزامی است. در مخزن موجود فیلد خالی نمایش داده می‌شود.
خالی بگذارید تا رمز قبلی بماند، یا رمز جدید را وارد کنید.

## Env var name / Path to the file {#secretStorage-dvlsEnv}

برای Devolutions Server با منبع **From ENV** یا **From File** نمایش داده می‌شود.

نام متغیر محیطی یا مسیر فایل حاوی رمز برنامه. برای مخزن جدید الزامی است.

## Region {#secretStorage-awsRegion}

برای AWS Secrets Manager نمایش داده می‌شود.

منطقهٔ AWS که اسرار در آن قرار دارند، مانند `us-east-1`. این فیلد الزامی است.

## Endpoint URL {#secretStorage-awsEndpointURL}

برای AWS Secrets Manager نمایش داده می‌شود و اختیاری است.

نشانی جایگزین API سرویس Secrets Manager، مانند نقطهٔ پایانی VPC. برای استفاده از نشانی پیش‌فرض
AWS در همان منطقه، فیلد را خالی بگذارید.

## Use IAM Role / Instance Profile {#secretStorage-awsUseIamRole}

برای AWS Secrets Manager نمایش داده می‌شود.

اگر فعال باشد، Semaphore کلید دسترسی ذخیره نمی‌کند و اعتبارنامهٔ AWS را از محیط اجرای سرور، مثلاً
نقش IAM ماشین، دریافت می‌کند. در این حالت فیلدهای کلید دسترسی غیرفعال می‌شوند.

با فعال کردن گزینه و ذخیرهٔ تنظیمات، کلید دسترسی قبلی حذف می‌شود. اگر گزینه را دوباره خاموش کنید،
باید **Secret Access Key** جدید وارد کنید.

## Access Key ID {#secretStorage-awsAccessKeyId}

برای AWS Secrets Manager نمایش داده می‌شود. با فعال بودن **Use IAM Role / Instance Profile** غیرفعال است.

شناسهٔ کلید دسترسی Semaphore، مانند `AKIAIOSFODNN7EXAMPLE`. وقتی نقش IAM غیرفعال است وارد کردن آن الزامی است. شناسه
محرمانه نیست و عیناً ذخیره و نمایش داده می‌شود.

## Secret Access Key {#secretStorage-awsSecretKey}

برای AWS Secrets Manager با منبع **Store in DB** نمایش داده می‌شود. با فعال بودن **Use IAM Role / Instance Profile** غیرفعال است.

بخش محرمانهٔ کلید دسترسی. برای مخزن جدید یا پس از غیرفعال کردن نقش IAM الزامی است. در سایر موارد،
هنگام ویرایش می‌توانید فیلد را برای حفظ کلید قبلی خالی بگذارید یا برای تعویض، مقدار جدید را وارد
کنید.

## Env var name / Path to the file {#secretStorage-awsSecretKeySource}

برای AWS Secrets Manager با منبع **From ENV** یا **From File** نمایش داده می‌شود. با فعال بودن **Use IAM Role / Instance Profile** غیرفعال است.

نام متغیر محیطی یا مسیر فایلی که بخش محرمانهٔ کلید دسترسی را نگه می‌دارد. شرایط الزامی بودن آن
مانند **Secret Access Key** است.

## Vault URL {#secretStorage-azureVaultURL}

برای Azure Key Vault نمایش داده می‌شود.

نشانی خزانه در Azure، مانند `https://my-vault.vault.azure.net`. این فیلد الزامی است.

## Tenant ID {#secretStorage-azureTenantId}

برای Azure Key Vault نمایش داده می‌شود.

شناسهٔ مستأجر Microsoft Entra مربوط به برنامه‌ای که Semaphore با هویت آن وارد می‌شود. این فیلد
الزامی است.

## Client ID {#secretStorage-azureClientId}

برای Azure Key Vault نمایش داده می‌شود.

شناسهٔ برنامه (کلاینت). این برنامه باید به اسرار خزانه دسترسی داشته باشد. وارد کردن شناسه الزامی
است.

## Client Secret {#secretStorage-azureClientSecret}

برای Azure Key Vault با منبع **Store in DB** نمایش داده می‌شود.

رمز کلاینت برنامه. برای مخزن جدید الزامی است. هنگام ویرایش مخزن موجود فیلد خالی است؛ برای حفظ رمز
قبلی خالی بگذارید و برای تعویض، رمز جدید را وارد کنید.

## Env var name / Path to the file {#secretStorage-azureClientSecretSource}

برای Azure Key Vault با منبع **From ENV** یا **From File** نمایش داده می‌شود.

نام متغیر محیطی یا مسیر فایل حاوی رمز کلاینت. برای مخزن جدید الزامی است.

## Read only {#secretStorage-readonly}

با فعال بودن این گزینه، Semaphore فقط از مخزن می‌خواند. ایجاد یا تغییر مقدار محرمانهٔ گروه متغیر
در آن هنگام ذخیره شکست می‌خورد. حذف مقدار، کلید یا گروه متغیر در Semaphore، مقدار اصلی را از مخزن
حذف نمی‌کند.

در حالت خاموش، Semaphore اسرار گروه‌های وابسته را در مخزن می‌نویسد و با حذف گروه‌ها، اسرار آن‌ها
را هم از مخزن حذف می‌کند.

## Sync keys enabled {#secretStorage-syncEnabled}

برای وارد کردن اسرار از مسیرهای **Sync paths** به مخزن کلیدهای پروژه، این گزینه را روشن کنید. وارد کردن با
زدن دکمهٔ همگام‌سازی مخزن در زبانهٔ **Storages** یا به‌طور خودکار با فاصلهٔ زمانی تعیین‌شده در **Sync paths** انجام
می‌شود.

کلید واردشده با نشان «همگام‌شده» مشخص می‌شود و نام و نوع آن قابل تغییر نیست. حذف آن در Semaphore
مقدار اصلی را از مخزن حذف نمی‌کند. اگر مخزن را در حالتی که همگام‌سازی روشن است حذف کنید، کلیدهای
واردشده از آن نیز حذف می‌شوند.

## Sync paths {#secretStorage-syncPaths}

با فعال بودن **Sync keys enabled** نمایش داده می‌شود.

پنجرهٔ تعیین مسیرها و فاصلهٔ زمانی وارد کردن خودکار را باز می‌کند. عدد روی دکمه، تعداد مسیرهاست.
تا وقتی دست‌کم یک مسیر تعریف نکنید، دکمهٔ همگام‌سازی غیرفعال است.

پنجرهٔ مسیرها فقط دکمهٔ **بستن** دارد. تغییرات همراه خود مخزن، با **ذخیره** یا برای مخزن جدید با **ایجاد** ثبت
می‌شوند.
