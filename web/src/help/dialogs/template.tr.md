---
form: src/components/TemplateForm.vue, src/components/SurveyVars.vue, src/components/TemplateVaults.vue
skip: surveyVarDialog-name, surveyVarDialog-title, surveyVarDialog-description, surveyVarDialog-type, surveyVarDialog-target, surveyVarDialog-valueName, surveyVarDialog-valueValue, surveyVarDialog-defaultValue, surveyVarDialog-required, templateVaultDialog-name, templateVaultDialog-type, templateVaultDialog-vaultKeyId, templateVaultDialog-script
---

# Şablonu düzenle 'Ansible Playbook'

Görev şablonu, Semaphore'un neyi ve nasıl çalıştıracağını belirler: depo ve içindeki dosya,
envanter ve değişkenler, ayrıca bir görev başlarken kullanıcının hangi seçenekleri
değiştirebileceği. Her görev bir şablondan başlatılır. İletişim kutusunun alanları şablonun
uygulamasına (Ansible, Terraform, OpenTofu, Terragrunt, Bash, Python, PowerShell ve diğerleri)
bağlıdır: yalnızca bazı uygulamalarda bulunan bir alanın açıklaması bunu belirtir. Değişiklikler,
**Kaydet** düğmesinden sonra başlatılan görevlerde geçerli olur.

## Şablon türü {#templateForm-typeTabs}

Üstteki sekmeler şablonun türünü belirler:

- **Görev**: kodu çalıştırır. Şablonların çoğu bu türdendir.
- **Derleme**: bir yapıt üretir. Her derleme görevi, **Başlangıç sürümü** değerinden başlayarak
  sayılan bir sürüm alır.
- **Dağıtım**: bir derlemenin ürettiği yapıtı dağıtır. Bunu başlatırken, sürümünü dağıtacağı
  derleme görevini seçersiniz.

Bir derleme veya dağıtım görevi, ortamında `SEMAPHORE_TASK_TYPE`,
`SEMAPHORE_TASK_TARGET_VERSION` (derleme) ve `SEMAPHORE_TASK_INCOMING_VERSION` (dağıtım)
değişkenlerini alır. Ansible aynı değerleri `semaphore_vars.task_details` ek değişkeninde alır.

## Başlangıç sürümü {#templateForm-startVersion}

Tür **Derleme** olduğunda gösterilir. Zorunludur.

İlk derleme görevinin sürümü, örneğin `1.0.0` veya `v0.1`. Sonraki her derleme, önceki sürümün
son sayısını bir artırır; çevresindeki metni ve baştaki sıfırları korur: `1.0.0`, `1.0.1`,
`1.0.2`. İleri atlamak için buradaki sayıyı son derlemenin sürümünün üzerine çıkarın, örneğin
`2.0.0` yapın; içinde sayı olmayan bir sürüm hiç değişmez.

## Derleme şablonu {#templateForm-buildTemplateId}

Tür **Dağıtım** olduğunda gösterilir. Zorunludur.

Görevleri, bu şablonun dağıttığı yapıtları üreten şablon. Listede projenin derleme şablonları ve
onların altında dağıtım şablonları yer alır: bir dağıtım başka bir dağıtımın ardından gelebilir
ve o zaman o dağıtımın kendi derlemesinden aldığı sürümü alır.

## Otomatik çalıştır {#templateForm-autorun}

Tür **Dağıtım** olduğunda gösterilir.

**Derleme şablonu** alanındaki şablonun bir görevi her başarılı olduğunda, o görevin ürettiği
sürümle bu şablonun bir görevini kendiliğinden başlatır. Başarısız bir derleme hiçbir şey
başlatmaz.

## Ad {#templateForm-name}

Şablonun Görev şablonları sayfasında listelendiği ad. Alan zorunludur.

## Depo {#templateForm-repositoryId}

Çalıştırılacak kodu barındıran, projeye ait depo. Alan zorunludur. Semaphore her görevden önce
deponun kendi kopyasını günceller ve kodu oradan çalıştırır.

Alanın sağında, görevlerin kullandığı dalın adı görünür. **Dal / Etiket** alanını açmak için bu
ada tıklayın.

## Dal / Etiket {#templateForm-gitBranch}

**Depo** alanının sağındaki dal adına tıklandığında gösterilir.

Bu şablonun görevlerinin, depoda ayarlanan dal yerine kullandığı dal veya etiket. Deponun dalını
kullanmak için alanı boş bırakın. Semaphore deponun dallarını okuyabildiğinde alan bunları
listeler.

Depo bir monorepo olduğunda alan devre dışıdır: tüm şablonlar, deponun dalındaki tek bir çalışma
kopyasını paylaşır.

## Playbook dosyasının yolu {#templateForm-playbook}

Neyin çalıştırılacağı; deponun kökünden başlayan bir yol olarak, örneğin `deploy/site.yml`. Yol
mutlak olamaz ve deponun dışına çıkamaz. Liste deponun dosyalarını önerir; listede olmayan bir
yolu da yazabilirsiniz. Alanın sağındaki düğme listeyi yeniden okur.

Alanın adı ve anlamı uygulamaya göre değişir:

- **Ansible**: playbook. Zorunludur; liste `.yml` ve `.yaml` dosyalarını önerir.
- **Terraform**, **OpenTofu**, **Terragrunt**: **Subdirectory path**, kodun bulunduğu dizin.
  Kodu deponun kökünde çalıştırmak için boş bırakın. Bir dizinin içindekileri listelemek için `/`
  yazın.
- **Bash**, **Python**, **PowerShell** ve diğer uygulamalar: **Script Filename**, çalıştırılacak
  betik. Zorunludur. Betik deponun kökünde çalışır.

## Farklı çalışma dizini {#templateForm-workingDirectoryToggle}

Ansible şablonlarında gösterilir.

`ansible-playbook` komutunu deponun kökünden farklı bir dizinde çalıştırır. **Çalışma dizini**
alanını göstermek için kutuyu işaretleyin. Yeniden kökte çalıştırmak için işareti kaldırın.

## Çalışma dizini {#templateForm-workingDirectory}

**Farklı çalışma dizini** işaretlendiğinde gösterilir. Zorunludur.

`ansible-playbook` ve `ansible-galaxy` komutlarının çalıştığı dizin; deponun kökünden başlayan
bir yol olarak, örneğin `ansible`. Projenin `ansible.cfg` dosyası bir alt dizindeyse bunu
kullanın, çünkü Ansible bu dosyayı geçerli dizinden okur. Playbook yolu yine deponun köküne
göredir. Yol mutlak olamaz ve deponun dışına çıkamaz.

## Envanter {#templateForm-inventoryId}

Ansible, Terraform, OpenTofu ve Terragrunt şablonlarında gösterilir.

- **Ansible**: sunuculara ait kimlik bilgileriyle birlikte, playbook'un üzerinde çalıştığı
  envanter. Alan zorunludur.
- **Terraform**, **OpenTofu**, **Terragrunt**: **Workspace**, kodun çalıştığı çalışma alanı.
  Semaphore plandan önce onu seçer ve yoksa oluşturur. Çalışma alanı olmadan kaydedilen yeni bir
  şablon, `default` adında bir çalışma alanı alır.

Listede, projenin bu şablonun uygulaması için oluşturulmuş envanterleri bulunur.

## Değişken grupları {#templateForm-environmentIds}

İsteğe bağlı. Bu şablonun her görevinin değişkenlerini, ortam değişkenlerini ve gizli değerlerini
aldığı değişken grupları. Birden fazla grup seçebilirsiniz: gruplar alandaki sırayla birleştirilir
ve ikisi de aynı adı ayarladığında sonraki grup öncekine üstün gelir.

Değişkenlerin koda nasıl ulaştığı uygulamaya bağlıdır: Ansible için ek değişkenler, Terraform ve
OpenTofu için `-var`, bir betik için `name=value` argümanları. Ortam değişkenleri her uygulama
için ayarlanır.

## Görünüm {#templateForm-viewId}

İsteğe bağlı. Şablonun listelendiği görünüm: görünümler, Görev şablonları sayfasında bir
projenin şablonlarını gruplayan sekmelerdir. Şablonu hiçbir görünüme koymamak için alanı boş
bırakın.

## Runner etiketi {#templateForm-runnerTag}

Proje runner'ları kullanılabilir olduğunda gösterilir.

Bu şablonun görevleri, sunucu onları kendisi çalıştırabilecek olsa bile yalnızca bu etiketi
taşıyan bir runner'da çalışır. Bu etiket, envanterin runner etiketini geçersiz kılar. Alanı boş
bırakırsanız envanterin etiketi kullanılır; envanterin de etiketi yoksa hiçbir etiket
kullanılmaz.

## Yürütücü imajı {#templateForm-executorImage}

Runner'ın bu şablonun görevleri için başlattığı konteyner imajı, örneğin
`semaphoreui/job:latest`. Runner yapılandırmasındaki imajı kullanmak için alanı boş bırakın.

Görevleri bir konteynerde yalnızca Docker ve Kubernetes yürütücüleri çalıştırır; bu nedenle alan
yalnızca bunlardan biri kullanılabilir olduğunda etkindir. Konteyner olmadan çalışan bir görev
bu alanı yok sayar.

## Anket değişkenleri {#surveyVars}

Bu şablonun bir görevi başlarken kullanıcıdan istenen değerler. Bir değişken eklemek için **+**
simgesine, birini değiştirmek için çipine, kaldırmak için çipin üzerindeki çarpıya tıklayın;
soruların sorulma sırasını belirlemek için çipleri sürükleyin.

Yanıtlar koda, her değişkenin ayarına göre bir değişken grubunun değişkenleri gibi ya da ortam
değişkenleri olarak ulaşır. Aynı adı ayarlayan bir değişken grubuna üstün gelirler.

## Paralel görevlere izin ver {#templateForm-allowParallelTasks}

Bu şablonun görevlerinin aynı anda çalışmasına izin verir. İşaretli değilse şablonun bir görevi,
çalışan görev bitene kadar kuyrukta bekler. Projenin ve sunucunun paralel görev sınırları her iki
durumda da geçerlidir.

## Görev runner'ına JWT ver {#templateForm-jwtEnabled}

Yönetici sunucuda JWT verilmesini açtığında gösterilir.

Bu şablonun her görevine, `SEMAPHORE_JWT` ortam değişkeninde Semaphore tarafından imzalanmış bir
JSON Web Token verir. Kod, hangi görev olduğunu kanıtlamak için token'ı başka bir hizmete
gösterebilir: token görevi, projeyi, şablonu ve görevi başlatan kullanıcıyı belirtir. Hizmet,
imzayı Semaphore sunucusunun `/.well-known/jwks.json` adresindeki açık anahtarlarla doğrular.

## JWT hedef kitlesi {#templateForm-jwtAudience}

**Görev runner'ına JWT ver** işaretlendiğinde gösterilir. İsteğe bağlı.

Token'ın hedeflendiği hizmetler; token'ın `aud` claim'ine yazılır, örneğin
`https://vault.example.com`. Her değerden sonra Enter tuşuna basın. En fazla 32 değer
girilebilir; hedef kitlesi olmayan bir token için alanı boş bırakın.

## JWT TTL {#templateForm-jwtTtl}

**Görev runner'ına JWT ver** işaretlendiğinde gösterilir. İsteğe bağlı.

Token'ın görevin başlangıcından itibaren ne kadar süre geçerli kalacağı; `30s`, `15m` veya `1h`
gibi bir süre olarak. Sunucunun varsayılanını kullanmak için alanı boş bırakın; yönetici başka bir
değer ayarlamadıysa bu süre bir saattir. Değer sunucunun üst sınırını aşamaz; bu sınır aksi
ayarlanmadıysa 24 saattir.

## Yeni bir git commit bulunursa görevi otomatik çalıştır {#templateForm-cronVisible}

Bir depoda yeni bir commit göründüğünde bu şablonun bir görevini başlatır. Semaphore, seçilen
aralıkla depoya son commit'ini sorar ve yalnızca commit son kontrolden bu yana değiştiyse bir
görev başlatır.

Kutuyu işaretleyip kaydetmek, kontrolün zamanlamasını oluşturur; işareti kaldırıp kaydetmek bu
zamanlamayı siler. Şablonun diğer zamanlamaları korunur.

## Depo {#templateForm-cronRepositoryId}

**Yeni bir git commit bulunursa görevi otomatik çalıştır** işaretlendiğinde gösterilir.
Zorunludur.

Yeni commit'ler için izlenecek depo. Semaphore, şablonun **Dal / Etiket** değerini değil, o
depoda ayarlanan dalı izler.

## Kontrol aralığı {#templateForm-cronFormat}

**Yeni bir git commit bulunursa görevi otomatik çalıştır** işaretlendiğinde gösterilir.

Semaphore'un depoda yeni bir commit olup olmadığını ne sıklıkla kontrol ettiği: her dakikadan
günde bire kadar. Varsayılan değer her dakikadır.

## Başarı bildirimlerini gönderme {#templateForm-suppressSuccessAlerts}

Bu şablonun başarılı olan görevlerinin uyarı göndermesini engeller. Başarısız görevlerin
uyarıları yine gönderilir. Yalnızca proje için uyarılar açıksa etkisi vardır.

## Hata bildirimlerini gönderme {#templateForm-suppressErrorAlerts}

Bu şablonun başarısız olan görevlerinin uyarı göndermesini engeller. Başarılı görevlerin
uyarıları yine gönderilir. Yalnızca proje için uyarılar açıksa etkisi vardır.

## CLI args {#templateForm-args}

Her görevin komutuna eklenen argümanlar. Her çip bir argümandır ve kabuk kullanılmadan olduğu
gibi aktarılır: `--forks=10` değerini tek bir çipe ya da `--forks` ve `10` değerlerini iki ayrı
çipe yazın. Sıralarını değiştirmek için çipleri sürükleyin. Listenin sağındaki düğme argümanları
bir JSON dizisi olarak açar:

```json
["--forks=10", "-e", "env=staging"]
```

- **Ansible**: `ansible-playbook` komutuna, playbook'tan önce eklenir.
- **Terraform**, **OpenTofu**, **Terragrunt**: `init` komutuna değil, `plan` ve `apply`
  komutlarına eklenir.
- Bir betik: betik adından sonra eklenir.

## CLI argümanları {#templateForm-allowOverrideArgsInTask}

**İstemler** altında. Kullanıcının bir görev başlarken kendi argümanlarını eklemesine izin verir.
Bunlar şablonun argümanlarından sonra eklenir.

## Dal {#templateForm-allowOverrideBranchInTask}

**İstemler** altında. Kullanıcının bir görev başlarken şablonun dalı yerine başka bir dal, etiket
veya commit seçmesine izin verir. Kutu işaretli değilse görev her zaman şablonun dalını kullanır.

Depo bir monorepo olduğunda kutu devre dışıdır.

## Envanter {#templateForm-allowOverrideInventory}

**İstemler** altında. Ansible, Terraform, OpenTofu ve Terragrunt şablonlarında gösterilir.

Kullanıcının bir görev başlarken başka bir envanter seçmesine izin verir. Orada seçilen envanteri
yalnızca Ansible şablonları kullanır: bir Terraform, OpenTofu veya Terragrunt görevi, kutu
işaretli olsa bile şablonun çalışma alanında çalışır.

## Limit {#templateForm-limit}

Ansible şablonlarında gösterilir.

Playbook'un envanterdeki hangi sunucularda veya gruplarda çalışacağı; `--limit` olarak aktarılır.
Her çip bir desendir, örneğin `web` veya `db01`; her sunucuda çalıştırmak için listeyi boş
bırakın.

## Etiketler {#templateForm-tags}

Ansible şablonlarında gösterilir.

Yalnızca bu etiketlere sahip görevleri ve rolleri çalıştırır; `--tags` olarak aktarılır. Her
şeyi çalıştırmak için listeyi boş bırakın.

## Atlanacak etiketler {#templateForm-skipTags}

Ansible şablonlarında gösterilir.

Bu etiketlere sahip görevleri ve rolleri atlar; `--skip-tags` olarak aktarılır.

## Vault'lar {#templateVaults}

Ansible şablonlarında gösterilir.

Playbook'un dosyalarının şifresini çözmek için ihtiyaç duyduğu Ansible Vault parolaları. Bir
parola eklemek için **+** simgesine, değiştirmek için bir çipe, kaldırmak için çipin üzerindeki
çarpıya tıklayın. Her vault'un, vault kimliği olan bir adı vardır; vault parolayı Anahtar
deposundaki bir anahtardan ya da depodaki bir istemci betiğinden alır.

## Otomatik onayla {#templateForm-autoApprove}

Terraform, OpenTofu ve Terragrunt şablonlarında gösterilir.

Planı sormadan uygular. Kutu işaretli değilse görev plandan sonra durur ve bir kullanıcı planı
onaylayana ya da reddedene kadar bekler; değişiklik içermeyen bir plan, uygulanacak bir şey
olmadığından görevi sonlandırır.

## Backend ayarlarını geçersiz kıl {#templateForm-overrideBackend}

Terraform ve OpenTofu şablonlarında gösterilir. **PRO** etiketi varsa kayıtlı ayarı
görebilirsiniz ancak değiştirmek için Pro kullanıcı hakkı veya Enterprise lisansı gerekir.

Kodun durumunu Semaphore'da tutar. Semaphore, `init` öncesinde kodun dizinine `http` backend'ini
ayarlayan bir dosya yazar ve görevden sonra bu dosyayı siler:

```hcl
terraform {
  backend "http" {
  }
}
```

## Backend dosya adı {#templateForm-backendFilename}

Bu isteğe bağlı alan, arka uca erişiminiz varsa görünür. Düzenlemek için **Backend ayarlarını
geçersiz kıl** kutusunu işaretleyin.

Semaphore'un backend'i yazdığı dosyanın adı, örneğin `semaphore_backend.tf`. Varsayılan ad
`backend.tf` şeklindedir. Ad `.tf` ile bitmeli ve yalnızca harf, rakam, `_`, `-` ve `.`
içermelidir. Kodunuzdaki hiçbir dosyanın kullanmadığı bir ad seçin: Semaphore o dosyanın üzerine
yazar ve görevden sonra onu siler.

## Galaxy kurulumunu atla {#templateForm-skipGalaxyInstall}

**Ansible seçenekleri** altında. Galaxy kurulumunu atlar: playbook daha önce kurulmuş
rollerle ve koleksiyonlarla çalışır. Gereksinimler başka bir yolla kuruluyorsa ya da kurulum
yavaş ve gereksizse bunu kullanın.

Playbook çalışmadan önce Semaphore, deponun istediği rolleri ve koleksiyonları `ansible-galaxy`
ile kurar. `requirements.yml`, `roles/requirements.yml` ve `collections/requirements.yml`
dosyalarını playbook'un yanında ve deponun kökünde arar; kurulumu yalnızca son görevden bu yana
bir dosya değiştiyse çalıştırır.

## Semaphore Galaxy sunucusunu kullan {#templateForm-useGalaxyServer}

Koleksiyonları yalnızca Semaphore'da yerleşik Galaxy sunucusundan kurmak için **Ansible seçenekleri** altında bunu seçin. Sunucu, yöneticinin yüklediği koleksiyonları sunar ve indirdiği her herkese açık koleksiyonun bir kopyasını saklar. Böylece daha önce kullanılan bir koleksiyon, herkese açık sunucu çalışmasa bile kurulur.

Bu seçenek `ansible.cfg` dosyanızdaki Galaxy sunucularının yerini alır. Roller her zamanki sunucularından kurulmaya devam eder. Seçenek, planınız Galaxy sunucusunu içeriyorsa görünür. Sunucu, Semaphore yapılandırmasında açık olmalıdır.

Kendi `source` değeri veya Git adresi olan bir gereksinim yine oradan gelir. Yüklenen bir koleksiyon, aynı addaki tüm herkese açık sürümleri gizler. Önce uzak runner'ları güncelleyin: eski sürümler bu seçeneği yok sayar.

## Rol kurulum argümanları {#templateForm-galaxyRoleArgs}

**Ansible seçenekleri** altında. `ansible-galaxy role install` komutuna eklenen
argümanlar, her çipe bir tane; örneğin `--ignore-certs` veya
`--server=https://galaxy.example.com`. Semaphore, kurulumun yalnızca aktarılması güvenli olan
bayraklarını kabul eder: bilinmeyen bir bayrak, `--token`, `--api-key`, `-p` veya `--roles-path`
şablonun kaydedilmesini engeller.

## Koleksiyon kurulum argümanları {#templateForm-galaxyCollectionArgs}

**Ansible seçenekleri** altında. `ansible-galaxy collection install` komutuna eklenen
argümanlar, her çipe bir tane; örneğin `--pre` veya `--upgrade`. **Rol kurulum argümanları**
için geçerli olan kural burada da geçerlidir: `--token`, `--api-key`, `-p` ve
`--collections-path` kabul edilmez.

## İstem {#templateForm-agentPrompt}

Claude Code ve Codex şablonlarında gösterilir.

Ajandan yapması istenen iş. Ajanın istemleri altındaki **İstem** kutusu işaretli değilse
zorunludur.

İstem, şablonun değişken gruplarındaki değerlere ve görevin anket değişkenlerine başvurabilir.
Bunlar bir görev başladığında isteme yerleştirilir:

- `${{ vars.extra.NAME }}`: bir ek değişken ya da bir anket değişkeni.
- `${{ vars.env.NAME }}`: bir ortam değişkeni.
- `${{ secrets.extra.NAME }}`: gizli bir ek değişken ya da gizli bir anket değişkeni.
- `${{ secrets.env.NAME }}`: gizli bir ortam değişkeni.

İstem var olmayan bir değişkene başvurursa görev başarısız olur. `${{ vars.NAME }}` gibi hatalı
biçimlendirilmiş bir ifade içeren şablon kaydedilmez. `${{ github.sha }}` gibi diğer tüm
`${{ … }}` ifadeleri yazıldığı gibi kalır; `$${{ … }}` ise düz metin olarak `${{ … }}` verir.

İsteme yerleştirilen bir gizli değer görev günlüğünde maskelenir, ancak istemle birlikte modele
gönderilir.

## Limit {#templateForm-allowOverrideLimit}

**Ansible istemleri** altında. Kullanıcının bir görev başlarken, şablonun **Limit** değeri
yerine üzerinde çalışılacak sunucuları belirlemesine izin verir.

## Etiketler {#templateForm-allowOverrideTags}

**Ansible istemleri** altında. Kullanıcının bir görev başlarken, şablonun **Etiketler** değeri
yerine etiketleri belirlemesine izin verir.

## Atlanacak etiketler {#templateForm-allowOverrideSkipTags}

**Ansible istemleri** altında. Kullanıcının bir görev başlarken, şablonun
**Atlanacak etiketler** değeri yerine atlanacak etiketleri belirlemesine izin verir.

## Hata ayıklama {#templateForm-allowDebug}

**Ansible istemleri** altında. Kullanıcının bir görev başlarken `-v` ile `-vvvvvv` arasında
ayrıntılı çıktıyı açmasına izin verir.

## Deneme çalıştırması {#templateForm-showDryRun}

**Ansible istemleri** altında. Varsayılan olarak işaretlidir. Bir görev başlarken
**Deneme çalıştırması** seçeneğini sunar; bu seçenek playbook'u `--check` ile çalıştırır: Ansible
neyi değiştireceğini bildirir ve hiçbir şeyi değiştirmez. Seçeneği kaldırmak için kutunun
işaretini kaldırın.

## Diff {#templateForm-showDiff}

**Ansible istemleri** altında. Varsayılan olarak işaretlidir. Bir görev başlarken **Diff**
seçeneğini sunar; bu seçenek, dosyalarda yapılan değişiklikleri göstermek için playbook'u
`--diff` ile çalıştırır. Seçeneği kaldırmak için kutunun işaretini kaldırın.

## Otomatik onayla {#templateForm-allowAutoApprove}

Terraform, OpenTofu ve Terragrunt istemleri altında. Kullanıcının bir görev başlarken, planı onay
beklemeden uygulamak için **Auto Approve** seçeneğini işaretlemesine izin verir. Görev iletişim
kutusu bu seçeneği her durumda sunar, ancak bu kutu işaretli değilse Semaphore onu yok sayar:
şablonun **Otomatik onayla** kutusu işaretli değilse görev plandan sonra onay bekler.

## İstem {#templateForm-allowOverridePrompt}

Claude Code ve Codex istemleri altında. Kullanıcının bir görev başlarken şablonun istemi yerine
başka bir istem vermesine izin verir. Görev iletişim kutusu şablonun istemiyle açılır.

Bir görevin verdiği istem ajana yazıldığı gibi gider: içindeki `${{ … }}` ifadeleri değerlerle
değiştirilmez.

Kutu işaretliyken şablonun istemi boş bırakılabilir; bu durumda kendi istemi olmayan bir görev
reddedilir. Kutu işaretli değilse kendi istemini getiren bir görev reddedilir.

## Galaxy kurulumunu atla {#templateForm-allowOverrideSkipGalaxyInstall}

**Ansible istemleri** altında. Kullanıcının bir görev başlarken
Galaxy kurulumunun atlanıp atlanmayacağını seçmesine izin verir. Görevin seçimi, şablonun
**Galaxy kurulumunu atla** ayarına üstün gelir.
