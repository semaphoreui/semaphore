---
form: src/components/IntegrationForm.vue, src/components/TaskParamsForm.vue
---

# Entegrasyonu düzenle

Bir entegrasyon, başka bir hizmet Semaphore'un bir webhook URL'sini çağırdığında (örneğin
GitHub'ın bir push olayı) bir görev şablonunu veya bir iş akışını başlatır. URL bir takma addır:
`/api/integrations/` ve rastgele bir kod. Projenin takma adları Entegrasyonlar sayfasında, tek
bir entegrasyonun takma adları ise o entegrasyonun kendi sayfasında bulunur. O sayfa ayrıca
eşleştiricileri ve entegrasyonun istekten aldığı değerleri de içerir.

## Name {#integrationForm-name}

Entegrasyonun Entegrasyonlar sayfasında listelendiği ad. Entegrasyonun başlattığı görevler
denetim günlüğünde ona atfedilir. Alan zorunludur.

## Çalıştırılan {#integrationForm-targetToggle}

Sunucu iş akışlarını desteklediğinde gösterilir.

Entegrasyonun neyi başlattığı: **Şablon** bir görev şablonundan bir görev başlatır, **İş akışı**
bir iş akışının bir çalıştırmasını başlatır. **İş akışı** seçeneğine geçmek aşağıdaki görev
parametrelerini kaldırır.

## Çalıştırılacak iş akışı {#integrationForm-workflowId}

**Çalıştırılan** için **İş akışı** seçildiğinde gösterilir.

Bir isteğin başlattığı iş akışı. Entegrasyonun istekten aldığı her değer, iş akışına aynı adlı
anket değişkeninin yanıtı olarak aktarılır. İş akışı entegrasyonları Pro sürümünü gerektirir:
Pro sürümü olmadan alan devre dışıdır ve sunucu değişikliği reddeder.

## Task Template to run {#integrationForm-templateId}

**Çalıştırılan** için **Şablon** seçildiğinde gösterilir.

Bir isteğin görev başlattığı görev şablonu. Alan zorunludur. Bir şablon seçildiğinde, şablonun
görevlerinin parametreleri alanın altında görünür.

## Görev parametreleri {#integrationForm-taskParams}

Bir görev şablonu seçildiğinde gösterilir.

Bu entegrasyonun başlattığı her görevin aldığı parametreler; görevi şablondan kendiniz
başlatmışsınız gibi. Burada yalnızca şablonun bir görevde geçersiz kılınmasına izin verdiği
seçenekler bulunur. İstekten alınan değerler bunları geçersiz kılar: **Variables** türündeki bir
değer aynı adlı yanıtı, **Task Params** türündeki bir değer aynı adlı parametreyi.

Şablon bir görevde CLI argümanlarına izin veriyorsa **CLI args**, görevin komut satırı için ek
argümanları tutar.

## Mesaj {#taskParams-message}

İsteğe bağlıdır. Entegrasyonun başlattığı her görevin, görev geçmişinde gösterilen mesajı.

## Anket değişkenleri {#taskParams-survey}

Şablonun anket değişkenleri olduğunda gösterilir.

Şablonun anketine verilen yanıtlar; her görev için aynıdır. İstekten alınan **Variables**
türündeki bir değer, aynı adlı yanıtın yerini alır.

Türü secret olan değişkenlere verilen yanıtlar entegrasyonla birlikte kaydedilmez: bunun yerine
gizli değeri şablonun değişken grubu aracılığıyla iletin.

## Dal / Etiket {#taskParams-gitBranch}

Şablon bir görevde dalın geçersiz kılınmasına izin verdiğinde gösterilir.

Görevlerin depodan checkout ettiği dal veya etiket. Şablonun dalını kullanmak için olduğu gibi
bırakın. İstekten alınan, **Task Params** türünde ve `git_branch` adlı bir değer bunu
geçersiz kılar; bu değerin başındaki `refs/heads/` kaldırılır.

## Envanter {#taskParams-inventoryId}

Şablon bir görevde envanterin geçersiz kılınmasına izin verdiğinde gösterilir.

Görevlerin, şablonunki yerine üzerinde çalıştığı envanter ya da Terraform için çalışma alanı.

## Ansible seçenekleri {#taskParams-ansible}

Şablon bir Ansible playbook'u çalıştırdığında gösterilir.

Her görev için `ansible-playbook` seçenekleri; her biri şablon izin verdiğinde gösterilir:
**Limit**, **Etiketler**, **Atlanacak etiketler**, **Hata ayıklama**, **Deneme çalıştırması**
(`--check`), **Diff** ve **Galaxy kurulumunu atla**.

## Terraform seçenekleri {#taskParams-terraform}

Şablon Terraform, OpenTofu veya Terragrunt çalıştırdığında gösterilir.

- **Plan**: görev planı çalıştırır ve durur; hiçbir şey uygulanmaz.
- **Destroy**: plan ve apply kaynakları yok eder.
- **Auto Approve**: şablon otomatik onaya izin veriyorsa plan onay beklemeden uygulanır. Bu
  seçenek olmadan görev, biri onu Semaphore'da onaylayana kadar bekler.
- **Upgrade** ve **Reconfigure**: `init`, `-upgrade` ve `-reconfigure` ile çalışır.

## Auth method {#integrationForm-authMethod}

Semaphore'un bir isteğin beklediğiniz hizmetten geldiğini nasıl denetlediği. Denetimden geçemeyen
bir istek hiçbir şey başlatmaz ve webhook bu isteği diğer tüm isteklerle aynı şekilde yanıtlar.

- **None**: denetim yok. URL'yi bilen herkes görevi başlatabilir.
- **GitHub Webhooks**: `X-Hub-Signature-256` başlığı, gövdenin gizli değerle oluşturulan
  HMAC-SHA256 imzasını GitHub'ın gönderdiği biçimde içermelidir.
- **Bitbucket Webhooks**: Bitbucket'ın gönderdiği biçimde, `X-Hub-Signature` başlığında aynı
  denetim.
- **Token**: **Auth header** alanında belirtilen başlık, gizli değerin kendisini içermelidir.
- **HMAC** ve **HMAC (SHA-512)**: **Auth header** alanında belirtilen başlık, gövdenin gizli
  değerle oluşturulan HMAC-SHA256 veya HMAC-SHA512 değerini küçük harfli onaltılık biçimde ve
  `sha256=` gibi bir önek olmadan içermelidir.
- **BasicAuth**: istek, `Authorization` başlığında **Kimlik doğrulama gizli anahtarı** alanındaki
  anahtarın kullanıcı adını ve parolasını taşımalıdır.

## Auth header {#integrationForm-authHeader}

**Auth method** için **Token**, **HMAC** veya **HMAC (SHA-512)** seçildiğinde gösterilir.

Token'ı veya imzayı taşıyan istek başlığının adı, örneğin `X-Webhook-Token`. Adda büyük/küçük
harf ayrımı yapılmaz. Bu başlığı içermeyen bir istek reddedilir.

## Kimlik doğrulama gizli anahtarı {#integrationForm-authSecretId}

**Auth method** için **None** dışında bir yöntem seçildiğinde gösterilir.

İsteğin karşılaştırılarak denetlendiği, Anahtar deposundaki anahtar. **BasicAuth** için yalnızca
**Kullanıcı adı ve parola** türündeki bir anahtar uygundur. Diğer yöntemler için **Metin**
türündeki bir anahtar da uygundur: denetim bu anahtarın değerini veya bir
**Kullanıcı adı ve parola** anahtarının parolasını kullanır.

Alan, **None** dışındaki her yöntem için gereklidir: anahtar yoksa veya gizli değer boşsa her
istek reddedilir.
