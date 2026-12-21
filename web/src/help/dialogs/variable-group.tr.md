---
form: src/components/EnvironmentForm.vue
skip: varGroupSync-syncInterval
---

# Değişken grubunu düzenle

Değişken grubu, Semaphore'un grubu kullanan bir görev şablonunun her görevine aktardığı ek
değişkenleri, ortam değişkenlerini ve gizli değerleri tutar. Ansible ek değişkenleri
`--extra-vars` olarak, Terraform ve OpenTofu ise `-var` olarak alır; ortam değişkenleri görevin
işlemi için ayarlanır. Bir şablon birden fazla grup kullanabilir: iki grup aynı adı tanımlarsa
şablonda sonra gelen grup geçerli olur.

## Grup adı {#varGroup-name}

Grubun Değişken grupları sayfasında ve bir görev şablonunun değişken grubu seçicisinde listelendiği
ad. Alan zorunludur.

## Secret storage {#varGroup-secretStorageId}

Grup yeniyse ve sunucu gizli bilgi depolarını destekliyorsa gösterilir. İsteğe bağlı.

Bu grubun gizli değerlerinin tutulduğu gizli bilgi deposu, örneğin bir HashiCorp Vault. Gizli
değerleri Semaphore'un veritabanında şifrelenmiş olarak tutmak için alanı boş bırakın.

Depo yalnızca bir kez, grup oluşturulurken seçilir: mevcut bir grup deposunu korur ve alan artık
gösterilmez. **Read only** olarak işaretlenmiş bir depo yeni gizli değer kabul etmez: içine gizli
değer kaydetmek başarısız olur.

## Secret key prefix {#varGroup-secretStorageKeyPrefix}

Grup yeniyse ve sunucu gizli bilgi depolarını destekliyorsa gösterilir. Bir **Secret storage**
seçildiğinde kullanılabilir.

Bu grubun her gizli değerinin depoda aldığı yolun başlangıcı. Semaphore buna 10 rastgele karakter
ekler: `semaphore/prod/` önekiyle bir gizli değer, `semaphore/prod/` ve ardından bu karakterler
olarak saklanır. Önek olduğu gibi alınır; bu nedenle gizli değerlerin bir klasör gibi onun altında
durmasını istiyorsanız öneki `/` ile bitirin.

Önek yalnızca bir kez, grup oluşturulurken belirlenir. **Secrets** sekmesi bunu kaynak yol kalıbı
olarak gösterir.

## Table, JSON veya YAML {#varGroup-extraVarsMode}

Ek değişkenleri nasıl düzenleyeceğiniz:

- **Table**: her değişken için bir satır, her birinin bir türü vardır. Mod düğmelerinin yanındaki
  **+** düğmesiyle bir satır ekleyin.
- **JSON**: tüm değişkenler tek bir JSON nesnesi olarak.
- **YAML**: tüm değişkenler tek bir YAML eşlemesi (mapping) olarak.

İletişim kutusu **Table** modunda açılır. Mod değiştirdiğinizde yazdıklarınız dönüştürülür;
yazdıklarınız okunamazsa iletişim kutusu bulunduğunuz modda kalır ve hatayı gösterir. Mod ne
olursa olsun değişkenler, adlardan ve değerlerden oluşan tek bir nesne olarak kaydedilir.

## JSON biçiminde ek değişkenler {#varGroup-extraVarsJson}

Ek değişkenler **JSON** olarak düzenlendiğinde gösterilir.

Tek bir JSON nesnesi olarak ek değişkenler. Ad boş olamaz; değer bir metin, sayı, liste veya nesne
olabilir:

```json
{
  "app_version": "1.4.2",
  "replicas": 3,
  "regions": ["eu-west-1", "us-east-1"]
}
```

## YAML biçiminde ek değişkenler {#varGroup-extraVarsYaml}

Ek değişkenler **YAML** olarak düzenlendiğinde gösterilir.

Tek bir YAML eşlemesi olarak ek değişkenler. Metin, JSON'un bildiği türlerle okunur: `2024-01-01`
gibi tırnaksız bir tarih metin olarak kalır, `.inf` veya `.nan` ise reddedilir. En üst düzeyde bir
liste veya skaler değer de reddedilir.

```yaml
app_version: 1.4.2
replicas: 3
regions:
  - eu-west-1
  - us-east-1
```

## Değişken adı {#varGroup-varName}

Ek değişkenler **Table** olarak düzenlendiğinde her satırda gösterilir.

Değişkenin, playbook'un veya Terraform kodunun gördüğü adı, örneğin `app_version`.

## Değişken türü {#varGroup-varType}

Ek değişkenler **Table** olarak düzenlendiğinde her satırda gösterilir.

Satırdaki değerin nasıl okunacağı:

- **String**: metin olduğu gibi.
- **Number**: bir sayı, örneğin `42`.
- **List**: bir JSON dizisi, örneğin `["a", "b"]`.
- **Dict**: bir JSON nesnesi, örneğin `{"key": "value"}`.

Türüne uymayan bir değer kaydetmeyi durdurur ve hata, değişkenin adını gösterir.

## Değişken değeri {#varGroup-varValue}

Ek değişkenler **Table** olarak düzenlendiğinde her satırda gösterilir.

Değişkenin değeri, türünün biçiminde. **List** veya **Dict** için alanın sonundaki düğme daha büyük
bir düzenleyici açar.

Semaphore değerleri Ansible'a veri olarak aktarır: bir değerin içindeki `{{ … }}` ifadesi
değerlendirilmez, playbook metni olduğu gibi alır.

## Ortam değişkeni adı {#varGroup-envName}

**Variables** sekmesinde, **Ortam değişkenleri** altında, her satırda. Bölümün **+** düğmesiyle
bir satır ekleyin.

Görevi çalıştıran işlemin ortamında ayarlanan bir değişkenin adı, örneğin `AWS_REGION`.

## Ortam değişkeni değeri {#varGroup-envValue}

**Variables** sekmesinde, **Ortam değişkenleri** altında, her satırda.

Değişkenin metin olarak değeri. Düz metin olarak saklanır ve grubu açan herkese gösterilir:
parolaları ve token'ları bunun yerine **Secrets** sekmesine koyun.

## Sync keys enabled {#varGroup-syncEnabled}

Gizli bilgi deposu olan bir grubun **Secrets** sekmesinde gösterilir.

Depodaki gizli değerleri, **Sync paths** altında belirlenen yollardan bu gruba içe aktarmak için
açın. İçe aktarma, Değişken grupları sayfasında grubun eşitleme düğmesine bastığınızda ve
**Sync paths** içinde belirlenen aralıkta kendiliğinden çalışır. Kapalıyken hiçbir şey içe
aktarılmaz.

## Sync paths {#varGroup-syncPaths}

**Sync keys enabled** açık olduğunda gösterilir.

Gizli değerlerin içe aktarılacağı depo yollarını ve otomatik içe aktarmanın aralığını içeren
iletişim kutusunu açar. Düğmenin üzerindeki sayı, yolların sayısıdır. Değişken grupları
sayfasındaki grubun eşitleme düğmesi, grubun en az bir yolu olana kadar devre dışı kalır.

O iletişim kutusunda yalnızca **Kapat** düğmesi vardır: içinde değiştirdikleriniz grupla birlikte,
bu iletişim kutusunun **Kaydet** düğmesiyle kaydedilir.

## Gizli değişken adı {#varGroup-secretVarName}

**Secrets** sekmesinde, **Ek değişkenler** altında, her satırda. Bölümün **+** düğmesiyle bir
satır ekleyin.

Değeri gizli olan bir ek değişkenin adı. Görev bunu **Variables** sekmesindeki ek değişkenleri
aldığı gibi alır; gizli değer, aynı adlı bir ek değişkene göre önceliklidir. Ansible gizli
değerleri Ansible Vault ile şifrelenmiş bir dosyada, Terraform ve OpenTofu ise `-var` olarak alır.
İletişim kutusunun da uyardığı gibi, bu şekilde aktarılan bir gizli değer yine de Ansible'ın
günlüğünde düz metin olarak görünebilir.

## Gizli değişken değeri {#varGroup-secretVarValue}

**Secrets** sekmesinde, **Ek değişkenler** altında, her satırda.

Gizli değerin kendisi. Semaphore bunu şifreler ya da grubun gizli bilgi deposuna yazar ve bir daha
asla göstermez: grubu daha sonra açtığınızda alan boştur. Kayıtlı değeri korumak için boş bırakın,
değiştirmek için yenisini yazın. Satırı silmek, grubu kaydettiğinizde gizli değeri siler.

## Gizli ortam değişkeni adı {#varGroup-secretEnvName}

**Secrets** sekmesinde, **Ortam değişkenleri** altında, her satırda. Bölümün **+** düğmesiyle bir
satır ekleyin.

Değeri gizli olan bir ortam değişkeninin adı, örneğin `DB_PASSWORD`. **Variables** sekmesindeki
ortam değişkenleri gibi, görevi çalıştıran işlemin ortamında ayarlanır.

## Gizli ortam değişkeni değeri {#varGroup-secretEnvValue}

**Secrets** sekmesinde, **Ortam değişkenleri** altında, her satırda.

Gizli değerin kendisi. Gizli bir ek değişkende olduğu gibi bir daha asla gösterilmez: kayıtlı
değeri korumak için alanı boş bırakın, değiştirmek için yenisini yazın.
