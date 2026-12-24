---
form: src/components/TaskForm.vue, src/components/TaskParamsAnsibleForm.vue, src/components/TaskParamsTerraformForm.vue
---

# Yeni görev

Şablonun bir görevini başlatır: playbook'unun, Terraform kodunun veya betiğinin bir çalıştırması.
Bu iletişim kutusunda hangi alanların gösterileceğini şablon belirler; aşağıdaki her bölüm, ilgili
alanın ne zaman bulunduğunu belirtir. Alttaki düğme, şablonun türüne göre **Çalıştır**,
**Derleme** veya **Dağıtım** olur.

Şablonun bir anketi varsa, anketin soruları **Mesaj** alanından sonra gelen alanlardır. `*` ile
işaretlenmiş bir alan zorunludur, Integer türündeki bir alan yalnızca rakam kabul eder ve varsayılan
yanıtlar önceden doldurulur. Semaphore yanıtları göreve değişken olarak aktarır: Ansible için ek
değişkenler, Terraform için `-var`, bir betik için `name=value` argümanları ya da bu şekilde
ayarlanmış bir soru için ortam değişkenleri olarak. Bir yanıt, şablonun değişken gruplarındaki aynı
adlı değişkenin yerini alır. Gizli bir yanıt siz yazarken gizlenir ve görevle birlikte saklanmaz.

## Commit {#newTask-commit}

Önceki bir görevi yeniden çalıştırdığınızda ve o görev bilinen bir commit üzerinde çalışmışsa
gösterilir.

Görev, dalın en yeni commit'i yerine deponun bu commit'ini checkout eder. En yeni commit'i
çalıştırmak için kutuyu kapatın.

Commit yalnızca şablon dalın geçersiz kılınmasına izin verdiğinde kullanılır; monorepo olarak
işaretlenmiş bir depo için ise hiçbir zaman kullanılmaz. Aksi halde görev en yeni commit'i
çalıştırır.

## Derleme sürümü {#newTask-buildTaskId}

Şablonun türü **Dağıtım** olduğunda gösterilir.

Dağıtılacak derleme: derleme şablonunun son 20 başarılı görevinden biri; görevler sürümleri ve
mesajlarıyla listelenir. En yenisi seçili gelir. Alan zorunludur.

Derlemenin sürümü göreve ulaşır: Ansible'da `semaphore_vars.task_details.incoming_version`
olarak, bir betikte ise `SEMAPHORE_TASK_DETAILS_INCOMING_VERSION` ortam değişkeni olarak. Derleme
şablonunu görme izniniz yoksa liste boştur.

## Mesaj {#newTask-message}

İsteğe bağlı. Görevin neden çalıştığına dair bir not, örneğin `Hotfix for the login page`. Görev
geçmişinde görevle birlikte gösterilir ve çalıştırmada hiçbir şeyi değiştirmez.

Playbook bunu `semaphore_vars.task_details.message` olarak, bir betik ise
`SEMAPHORE_TASK_DETAILS_MESSAGE` ortam değişkeni olarak okuyabilir.

## Dal / Etiket {#newTask-gitBranch}

Şablon dalın geçersiz kılınmasına izin verdiğinde gösterilir; depo bir monorepo ise gösterilmez.

Görevin checkout edeceği depo dalı veya etiketi. Alan başlangıçta şablonun dalını içerir. Alan
boşsa görev şablonun dalını, şablonun dalı yoksa deponun dalını kullanır. Geçerli bir Git dal adı
olmayan bir ad reddedilir.

## Envanter {#newTask-inventoryId}

Şablon envanterin görevde seçilmesine izin verdiğinde ve projeyi görme izniniz olduğunda
gösterilir. Terraform, OpenTofu veya Terragrunt şablonlarında alan **Workspace** adıyla
gösterilir; ancak sunucu bu seçimi yalnızca Ansible şablonları için kullanır: bir Terraform,
OpenTofu veya Terragrunt görevi, burada ne seçerseniz seçin şablonun çalışma alanında çalışır.

Görevin üzerinde çalışacağı envanter. Alanda başlangıçta şablonun envanteri seçilidir; alan,
projenin şablonun uygulaması için oluşturulmuş envanterlerini listeler. Seçilen envanter görev
başladığında artık yoksa görev şablonun envanteri üzerinde çalışır.

## Yalnızca başarısız sunucularda {#newTask-retryFailed}

Önceki bir Ansible görevini yeniden çalıştırdığınızda ve bu görev bazı sunucularda başarısız
olduğunda ya da onlara ulaşamadığında gösterilir. Parantez içindeki sayı, görevin bu tür kaç
sunucusu olduğunu gösterir.

Görev, şablonun tüm sunucuları yerine yalnızca bu sunucularda çalışır; şablonun limiti geçersiz
kılmaya izin verip vermemesi fark etmez. Kutu işaretliyken **Limit** gizlenir. Görevin CLI
argümanlarındaki `--limit` de yok sayılır. Yalnızca önceki görevin ulaşamadığı play'lerde yer alan
sunucular bunlara dahil değildir.

## Limit {#taskParams-limit}

Limitin geçersiz kılınmasına izin veren bir Ansible şablonunda gösterilir.

Playbook'un üzerinde çalışacağı, envanterdeki sunucular veya gruplar; her çipte bir kalıp, örneğin
`web` veya `10.0.0.11`. Semaphore bunları virgülle birleştirerek `--limit` olarak aktarır. Liste
başlangıçta şablonun limitini içerir. Envanterdeki tüm sunucularda çalıştırmak için bütün çipleri
kaldırın.

## Etiketler {#taskParams-tags}

Etiketlerin geçersiz kılınmasına izin veren bir Ansible şablonunda gösterilir.

Yalnızca playbook'un bu etiketlerden birini taşıyan görevleri ve rolleri çalışır: Semaphore
bunları `--tags` olarak aktarır, her çipte bir etiket. Liste başlangıçta şablonun etiketlerini
içerir. Playbook'un tamamını çalıştırmak için bütün çipleri kaldırın.

## Atlanacak etiketler {#taskParams-skipTags}

Atlanacak etiketlerin geçersiz kılınmasına izin veren bir Ansible şablonunda gösterilir.

Playbook'un bu etiketlerden birini taşıyan görevleri ve rolleri çalışmaz: Semaphore bunları
`--skip-tags` olarak aktarır, her çipte bir etiket. Liste başlangıçta şablonun atlanacak
etiketlerini içerir.

## Hata ayıklama {#taskParams-debug}

Hata ayıklamaya izin veren bir Ansible şablonunda gösterilir.

`ansible-playbook` komutunu bir ayrıntı düzeyi bayrağıyla çalıştırır; böylece görevin günlüğü daha
fazla ayrıntı gösterir. Onay kutusunun yanındaki yazı bayrağı gösterir: **Hata ayıklama düzeyi**
kaç ise o sayıda `-v`.

## Hata ayıklama düzeyi {#taskParams-debugLevel}

**Hata ayıklama** ile birlikte gösterilir ve **Hata ayıklama** işaretliyken etkinleşir.

Günlüğün ne kadar ayrıntılı olacağı; 1 (`-v`) ile 6 (`-vvvvvv`) arasında. Varsayılan değer 4'tür
(`-vvvv`); bu düzey, sunuculara yapılan bağlantıların ayrıntılarını da gösterir.

## Deneme çalıştırması {#taskParams-dryRun}

Ansible şablonlarında gösterilir; şablon bunu gizlemişse gösterilmez.

Playbook'u `--check` ile çalıştırır: Ansible sunucularda neyi değiştireceğini bildirir ve hiçbir
şeyi değiştirmez.

## Diff {#taskParams-diff}

Ansible şablonlarında gösterilir; şablon bunu gizlemişse gösterilmez.

Playbook'u `--diff` ile çalıştırır: günlük, sunuculardaki dosyalarda ve şablonlarda yapılan
değişiklikleri gösterir. Değişiklikleri yapmadan görmek için **Deneme çalıştırması** kutusunu da
işaretleyin.

## Galaxy kurulumunu atla {#taskParams-skipGalaxyInstall}

Galaxy kurulumunun geçersiz kılınmasına izin veren bir Ansible şablonunda gösterilir.

Playbook çalışmadan önce Semaphore, son kurulumdan bu yana bir dosya değiştiyse deponun
`requirements.yml` dosyalarında listelenen rolleri ve koleksiyonları kurar. Bu görev için bu adımı
atlamak üzere kutuyu işaretleyin.

Kutu, şablonun ayarı ne olursa olsun işaretsiz başlar; kutu işaretsizken gereksinimler kurulur.

## Plan {#taskParams-plan}

Terraform, OpenTofu veya Terragrunt şablonlarında gösterilir.

`plan` komutunu çalıştırır ve görevi orada bitirir: hiçbir şey uygulanmaz. Değişiklikleri önce
gözden geçirmek için kullanın. Bu seçenek olmadan görev, planda değişiklik varsa planı uygulamaya
geçer.

## Destroy {#taskParams-destroy}

Terraform, OpenTofu veya Terragrunt şablonlarında gösterilir.

`plan` ve `apply` komutlarına `-destroy` ekler: görev, çalışma alanının state'indeki her kaynağın
kaldırılmasını önce planlar, sonra uygular. Neyin yok edileceğini yok etmeden görmek için **Plan**
kutusunu da işaretleyin.

## Auto Approve {#taskParams-autoApprove}

Terraform, OpenTofu veya Terragrunt şablonlarında gösterilir.

Planı, oluşturulur oluşturulmaz uygular. Bu seçenek olmadan görev plandan sonra durur ve birinin
görev sayfasında planı onaylamasını veya reddetmesini bekler.

Kutu yalnızca şablon otomatik onaya izin verdiğinde etkilidir. Otomatik onaylayacak şekilde
ayarlanmış bir şablon, kutunun durumu ne olursa olsun sormadan her zaman uygular.

## Upgrade {#taskParams-upgrade}

Terraform, OpenTofu veya Terragrunt şablonlarında gösterilir.

`init` komutunu `-upgrade` ile çalıştırır: sağlayıcılar ve modüller, sürüm kısıtlamalarının izin
verdiği en yeni sürümlere yükseltilir.

## Reconfigure {#taskParams-reconfigure}

Terraform, OpenTofu veya Terragrunt şablonlarında gösterilir.

`init` komutunu `-reconfigure` ile çalıştırır: backend sıfırdan yapılandırılır ve backend'in
kayıtlı yapılandırması yok sayılır. Bu seçenek olmadan Semaphore `init -migrate-state`
komutunu çalıştırır; bu komut mevcut state'i değişmiş bir backend'e taşır.

## CLI args {#newTask-args}

Şablon CLI argümanlarının geçersiz kılınmasına izin verdiğinde gösterilir.

Görevin komut satırı için ek argümanlar, her çipte bir tane: `--forks=10` tek bir çiptir,
`--forks` ve `10` ise iki çiptir. Bir çipi düzenlemek için ona tıklayın, sırasını değiştirmek için
sürükleyin; yeni bir argüman eklemek için son çipi kullanın.

Liste başlangıçta şablonun argümanlarını içerir. Semaphore şablonun argümanlarını her zaman
aktarır ve bu listeyi onlardan sonra ekler; bu yüzden listeyi değiştirdiğiniz anda listede kalan
şablon argümanları iki kez aktarılır. Bunları kaldırın ve yalnızca kendi eklediğiniz argümanları
tutun.
