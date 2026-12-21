---
form: src/components/IntegrationForm.vue, src/components/TaskParamsForm.vue
---

# Çalıştırmayı düzenle

Çalıştırma, başka bir hizmet Semaphore'un bir webhook URL'sini çağırdığında (örneğin GitHub'ın
bir push olayı) bir entegrasyonun başlattığı şeydir: bir görev şablonunun bir görevi veya bir iş
akışı. URL ve isteğin denetimi çalıştırmaya değil, entegrasyonun uç noktasına aittir. Bir
çalıştırmanın sayfası, eşleştiricilerini ve istekten aldığı değerleri içerir.

## Ad {#integrationForm-name}

Entegrasyonun Entegrasyonlar sayfasında listelendiği ad. Entegrasyonun başlattığı görevler
denetim günlüğünde ona atfedilir. Alan zorunludur.

## Integration {#integrationForm-groupId}

Çalıştırmanın ait olduğu entegrasyon. Çalıştırma, o entegrasyonun uç noktasına ulaşan ve
yetkilendirmesinden geçen isteklerde başlar. Alan zorunludur.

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
