---
form: src/components/EnvironmentForm.vue, src/components/SecretStorageForm.vue, src/components/SecretStorageSyncOptionsForm.vue
skip: varGroup-name, varGroup-secretStorageId, varGroup-secretStorageKeyPrefix, varGroup-extraVarsJson, varGroup-extraVarsYaml, varGroup-varName, varGroup-varType, varGroup-varValue, varGroup-envName, varGroup-envValue, varGroup-syncEnabled, varGroup-secretVarName, varGroup-secretVarValue, varGroup-secretEnvName, varGroup-secretEnvValue, secretStorage-name, secretStorage-vaultURL, secretStorage-vaultMount, secretStorage-vaultNamespace, secretStorage-vaultToken, secretStorage-vaultTokenSource, secretStorage-dvlsInsecureTls, secretStorage-dvlsKey, secretStorage-dvlsAppKey, secretStorage-dvlsSecret, secretStorage-dvlsEnv, secretStorage-awsRegion, secretStorage-awsEndpointURL, secretStorage-awsUseIamRole, secretStorage-awsAccessKeyId, secretStorage-awsSecretKey, secretStorage-awsSecretKeySource, secretStorage-azureVaultURL, secretStorage-azureTenantId, secretStorage-azureClientId, secretStorage-azureClientSecret, secretStorage-azureClientSecretSource, secretStorage-readonly, secretStorage-syncEnabled
---

# مسیرهای همگام‌سازی

مسیرهای وارد کردن اسرار و فاصلهٔ زمانی همگام‌سازی خودکار. اگر از مخزن اسرار وارد شوید، مقصد مخزن
کلیدهای پروژه است. اگر از گروه متغیر وارد شوید، مقصد همان گروه است. **بستن** تغییرات را در فرم نگه
می‌دارد. ثبت نهایی با **ذخیره** مخزن یا گروه انجام می‌شود.

## Auto-sync interval {#varGroupSync-syncInterval}

وقتی پنجره را از یک گروه متغیر باز کنید نمایش داده می‌شود.

فاصلهٔ وارد کردن خودکار گروه، بر حسب دقیقه. مقدار پیش‌فرض `0` است و همگام‌سازی خودکار را غیرفعال
می‌کند. در این حالت باید دکمهٔ همگام‌سازی گروه را در صفحهٔ گروه‌های متغیر بزنید.

سرور هر دقیقه بررسی می‌کند. اگر فاصلهٔ تعیین‌شده از آخرین تلاش، چه موفق و چه ناموفق، گذشته باشد
وارد کردن آغاز می‌شود. اولین بررسی پس از تعیین فاصله، بلافاصله اجرا می‌شود. تلاش ناموفق در دورهٔ
بعد تکرار خواهد شد.

## Auto-sync interval {#secretStorageSync-syncInterval}

وقتی پنجره را از یک مخزن اسرار باز کنید نمایش داده می‌شود.

فاصلهٔ وارد کردن خودکار از مخزن، بر حسب دقیقه. مقدار پیش‌فرض `0` این کار را غیرفعال می‌کند. در این
حالت، وارد کردن فقط با دکمهٔ همگام‌سازی در زبانهٔ **Storages** مخزن کلیدها انجام می‌شود.

سرور هر دقیقه بررسی می‌کند. اگر فاصلهٔ تعیین‌شده از آخرین تلاش، چه موفق و چه ناموفق، گذشته باشد
وارد کردن آغاز می‌شود. اولین بررسی پس از تعیین فاصله، بلافاصله اجرا می‌شود. تلاش ناموفق در دورهٔ
بعد تکرار خواهد شد.

## مسیر {#secretStorageSync-path}

در هر ردیف نمایش داده می‌شود. برای ایجاد ردیف، **Add path** را بزنید.

مسیر را مطابق نام‌گذاری مخزن وارد کنید. هر ردیف یک مسیر است و هنگام همگام‌سازی همهٔ مسیرها خوانده
می‌شوند.

## separator {#secretStorageSync-separator}

در هر ردیف نمایش داده می‌شود و اختیاری است.

جداکنندهٔ نام‌ها برای وارد کردن از این مسیر. اگر ساختار نام‌های مخزن به جداکننده نیاز ندارد، خالی
بگذارید.

## prefix {#secretStorageSync-prefix}

در هر ردیف نمایش داده می‌شود و اختیاری است.

پیشوند مورد استفاده هنگام وارد کردن از این مسیر. اگر اسرار واردشده به پیشوند نیاز ندارند، فیلد را
خالی بگذارید.

## حذف مسیر {#secretStorageSync-removePath}

در هر ردیف فهرست نمایش داده می‌شود.

مسیر را از فهرست برمی‌دارد. تغییر پس از ذخیرهٔ مخزن یا گروه اعمال می‌شود.

## Add path {#secretStorageSync-addPath}

یک ردیف خالی اضافه می‌کند. تا وقتی مسیری تعریف نشده باشد، پنجره این وضعیت را نشان می‌دهد و دکمهٔ
همگام‌سازی مخزن یا گروه غیرفعال می‌ماند.
