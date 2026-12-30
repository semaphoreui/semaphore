---
form: src/components/SecretStorageForm.vue, src/components/SecretSourceToggle.vue
skip: secretStorageSync-syncInterval
---

# Düzenle Secret Storage

Gizli bilgi deposu, Semaphore'un gizli değerleri sakladığı ve okuduğu harici bir gizli bilgi
yöneticisidir: HashiCorp Vault, OpenBao, Devolutions Server, AWS Secrets Manager veya Azure Key
Vault. Bir depoyla oluşturulan değişken grubu gizli değerlerini orada tutar; eşitlemesi açık bir
depo ise gizli değerlerini projenin Anahtar deposuna içe aktarır. Deponun türü **New Storage**
menüsünde seçilir ve bu iletişim kutusunda değiştirilemez; aşağıdaki alanlar türe bağlıdır.

## Ad {#secretStorage-name}

Deponun, Anahtar deposunun **Storages** sekmesinde ve yeni bir değişken grubunun
**Secret storage** seçicisinde listelendiği ad. Alan zorunludur.

## Server URL {#secretStorage-vaultURL}

Depo bir HashiCorp Vault, OpenBao veya Devolutions Server olduğunda gösterilir.

Sunucunun şemasıyla birlikte adresi, örneğin `https://vault.example.com:8200`. Alan zorunludur.

## Mount {#secretStorage-vaultMount}

Depo bir HashiCorp Vault veya OpenBao olduğunda gösterilir. İsteğe bağlıdır.

Gizli değerleri tutan secrets engine'in mount yolu. Varsayılan değer olan `secret` yolunu
kullanmak için alanı boş bırakın.

## Namespace {#secretStorage-vaultNamespace}

Depo bir HashiCorp Vault veya OpenBao olduğunda gösterilir. İsteğe bağlıdır.

Gizli değerlerin bulunduğu ad alanı (namespace). Ad alanları Vault Enterprise ve HCP Vault
Dedicated'da, OpenBao'da ise 2.3 sürümünden itibaren vardır. Ad alanı olmayan bir sunucu için
alanı boş bırakın.

## Gizli değer kaynağı {#secretSource-options}

Her depo türünde, Semaphore'un oturum açarken kullandığı gizli değerin üstünde gösterilir: Vault
veya OpenBao için **Token**, Devolutions Server için uygulama gizli anahtarı (app secret), AWS
için gizli erişim anahtarı (secret key), Azure için istemci gizli anahtarı (client secret).

Semaphore'un bu gizli değeri nereden aldığı:

- **Store in DB**: gizli değeri bu iletişim kutusuna yazarsınız; Semaphore onu şifreler ve kendi
  veritabanında saklar.
- **From ENV**: Semaphore sunucusunun bir ortam değişkeninin adını yazarsınız; gizli değer, depo
  her kullanıldığında bu değişkenden okunur.
- **From File**: Semaphore sunucusundaki bir dosyanın mutlak yolunu yazarsınız; gizli değer her
  seferinde bu dosyadan, sondaki satır sonu olmadan okunur. Dosya, sunucunun gizli bilgi
  dizininde olmalıdır (yapılandırmada `dirs.secrets`, varsayılan olarak `/tmp/semaphore`); `..`
  içeren bir yol reddedilir.

Kaynağı değiştirmek, altındaki alanı temizler.

## Token {#secretStorage-vaultToken}

Depo bir HashiCorp Vault veya OpenBao olduğunda ve gizli değer kaynağı **Store in DB** olduğunda
gösterilir.

Semaphore'un sunucuya kimliğini doğrularken kullandığı token. Bu token'ın gizli değerleri okuma
iznine ve depo **Read only** değilse onları yazma ve silme iznine de sahip olması gerekir.

Alan, yeni bir depo için zorunludur. Var olan bir depoyu açtığınızda alan boştur: kayıtlı
token'ı korumak için boş bırakın, değiştirmek için yenisini yazın.

## Env var name / Path to the file {#secretStorage-vaultTokenSource}

Depo bir HashiCorp Vault veya OpenBao olduğunda ve gizli değer kaynağı **From ENV** veya
**From File** olduğunda gösterilir.

Token'ı tutan ortam değişkeninin adı veya dosyanın yolu. Alan, yeni bir depo için zorunludur.

## Skip TLS certificate verification {#secretStorage-dvlsInsecureTls}

Depo bir Devolutions Server olduğunda gösterilir.

Semaphore sunucuya, TLS sertifikasını denetlemeden bağlanır. Bu durumda Semaphore ile sunucu
arasındaki herkes gizli değerleri okuyabilir. Bunu kapalı bırakın ve bunun yerine sunucuya
Semaphore'un güvendiği bir sertifika verin.

## Vault ID {#secretStorage-dvlsKey}

Depo bir Devolutions Server olduğunda gösterilir.

Gizli değerleri tutan Devolutions Server kasasının (vault) ID'si. Alan, yeni bir depo için
zorunludur.

## App Key {#secretStorage-dvlsAppKey}

Depo bir Devolutions Server olduğunda gösterilir.

Semaphore'un oturum açarken kullandığı uygulama kimliğinin (application identity) uygulama
anahtarı; bu kimliğin gizli değeri **Secret** alanına girilir. Alan, yeni bir depo için
zorunludur.

## Secret {#secretStorage-dvlsSecret}

Depo bir Devolutions Server olduğunda ve gizli değer kaynağı **Store in DB** olduğunda gösterilir.

**App Key** alanındaki uygulama kimliğinin uygulama gizli anahtarı (app secret). Alan, yeni bir
depo için zorunludur. Var olan bir depoyu açtığınızda alan boştur: kayıtlı gizli değeri korumak
için boş bırakın, değiştirmek için yenisini yazın.

## Env var name / Path to the file {#secretStorage-dvlsEnv}

Depo bir Devolutions Server olduğunda ve gizli değer kaynağı **From ENV** veya **From File**
olduğunda gösterilir.

Uygulama gizli anahtarını tutan ortam değişkeninin adı veya dosyanın yolu. Alan, yeni bir depo
için zorunludur.

## Region {#secretStorage-awsRegion}

Depo bir AWS Secrets Manager olduğunda gösterilir.

Gizli değerlerin bulunduğu AWS bölgesi, örneğin `us-east-1`. Alan zorunludur.

## Endpoint URL {#secretStorage-awsEndpointURL}

Depo bir AWS Secrets Manager olduğunda gösterilir. İsteğe bağlıdır.

Bölgenin varsayılan uç noktası yerine çağrılacak Secrets Manager API'sinin adresi, örneğin bir
VPC uç noktası (endpoint). Varsayılan AWS uç noktasını kullanmak için alanı boş bırakın.

## Use IAM Role / Instance Profile {#secretStorage-awsUseIamRole}

Depo bir AWS Secrets Manager olduğunda gösterilir.

Açık olduğunda Semaphore hiçbir erişim anahtarı saklamaz ve AWS kimlik bilgilerini sunucunun
çalıştığı ortamdan, örneğin instance'ının IAM rolünden alır. Bu durumda aşağıdaki erişim
anahtarı alanları devre dışı kalır.

Bunu açmak, kaydettiğinizde saklanan erişim anahtarını kaldırır. Yeniden kapatmak için yeni bir
**Secret Access Key** gerekir.

## Access Key ID {#secretStorage-awsAccessKeyId}

Depo bir AWS Secrets Manager olduğunda gösterilir. **Use IAM Role / Instance Profile** açıkken
devre dışıdır.

Semaphore'un oturum açarken kullandığı erişim anahtarının ID'si, örneğin `AKIAIOSFODNN7EXAMPLE`.
IAM rolü kapalıyken alan zorunludur. ID gizli bir değer değildir: olduğu gibi saklanır ve
gösterilir.

## Secret Access Key {#secretStorage-awsSecretKey}

Depo bir AWS Secrets Manager olduğunda ve gizli değer kaynağı **Store in DB** olduğunda gösterilir.
**Use IAM Role / Instance Profile** açıkken devre dışıdır.

Erişim anahtarının gizli değeri. Alan, yeni bir depo için ve IAM rolü kapatıldıktan sonra
zorunludur. Diğer durumlarda depoyu açtığınızda alan boştur: kayıtlı anahtarı korumak için boş
bırakın, değiştirmek için yenisini yazın.

## Env var name / Path to the file {#secretStorage-awsSecretKeySource}

Depo bir AWS Secrets Manager olduğunda ve gizli değer kaynağı **From ENV** veya **From File**
olduğunda gösterilir. **Use IAM Role / Instance Profile** açıkken devre dışıdır.

Gizli erişim anahtarını tutan ortam değişkeninin adı veya dosyanın yolu. Alan,
**Secret Access Key** ile aynı durumlarda zorunludur.

## Vault URL {#secretStorage-azureVaultURL}

Depo bir Azure Key Vault olduğunda gösterilir.

Anahtar kasasının (key vault) adresi, örneğin `https://my-vault.vault.azure.net`. Alan zorunludur.

## Tenant ID {#secretStorage-azureTenantId}

Depo bir Azure Key Vault olduğunda gösterilir.

Semaphore'un kimliğiyle oturum açtığı uygulamanın Microsoft Entra kiracısının (tenant) ID'si.
Alan zorunludur.

## Client ID {#secretStorage-azureClientId}

Depo bir Azure Key Vault olduğunda gösterilir.

Bu uygulamanın uygulama (istemci) ID'si. Uygulamanın anahtar kasasındaki gizli değerlere erişimi
olmalıdır. Alan zorunludur.

## Client Secret {#secretStorage-azureClientSecret}

Depo bir Azure Key Vault olduğunda ve gizli değer kaynağı **Store in DB** olduğunda gösterilir.

Uygulamanın istemci gizli anahtarı (client secret). Alan, yeni bir depo için zorunludur. Var olan
bir depoyu açtığınızda alan boştur: kayıtlı gizli değeri korumak için boş bırakın, değiştirmek
için yenisini yazın.

## Env var name / Path to the file {#secretStorage-azureClientSecretSource}

Depo bir Azure Key Vault olduğunda ve gizli değer kaynağı **From ENV** veya **From File**
olduğunda gösterilir.

İstemci gizli anahtarını tutan ortam değişkeninin adı veya dosyanın yolu. Alan, yeni bir depo
için zorunludur.

## Read only {#secretStorage-readonly}

Açık olduğunda Semaphore depodan yalnızca okuma yapar. Bir değişken grubunun gizli değeri depoda
oluşturulamaz veya değiştirilemez: kaydetme başarısız olur. Semaphore'da bir gizli değeri, bir
anahtarı veya bir değişken grubunu silmek, ona ait gizli değeri depoda bırakır.

Kapalı olduğunda Semaphore, depoyu kullanan değişken gruplarının gizli değerlerini depoya yazar
ve gruplar silinirken onları depodan da siler.

## Sync keys enabled {#secretStorage-syncEnabled}

Depodaki gizli değerleri, **Sync paths** altında ayarlanan yollardan projenin Anahtar deposuna
içe aktarmak için bunu açın. İçe aktarma, **Storages** sekmesinde deponun eşitleme düğmesine
bastığınızda ve **Sync paths** içinde ayarlanan aralıkla kendiliğinden çalışır.

İçe aktarılan bir anahtar eşitlenmiş olarak işaretlenir: adı ve türü değiştirilemez; Semaphore'da
silinmesi gizli değeri depoda bırakır. Eşitleme açıkken depoyu silmek, deponun içe aktardığı
anahtarları da siler.

## Sync paths {#secretStorage-syncPaths}

**Sync keys enabled** açıkken gösterilir.

İçe aktarma yapılacak depo yollarını ve otomatik içe aktarmanın aralığını içeren iletişim
kutusunu açar. Düğmenin üzerindeki sayı, yolların sayısıdır. Deponun en az bir yolu olana kadar
eşitleme düğmesi devre dışı kalır.

İletişim kutusunda yalnızca **Kapat** düğmesi vardır: orada yaptığınız değişiklikler depoyla
birlikte, bu iletişim kutusunun **Kaydet** düğmesiyle (yeni bir depo için **Oluştur**) kaydedilir.
