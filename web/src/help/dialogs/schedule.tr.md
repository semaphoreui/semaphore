---
form: src/components/ScheduleForm.vue, src/components/TaskParamsForm.vue, src/components/TaskParamsAnsibleForm.vue, src/components/TaskParamsTerraformForm.vue
---

# Zamanlamayı düzenle

Zamanlama, kimsenin **Çalıştır** düğmesine basmasına gerek kalmadan bir görev şablonunu veya bir
iş akışını başlatır: bir cron ifadesine göre tekrar tekrar ya da belirlenen bir anda bir kez.
Şablon görevleri, bu iletişim kutusunda kaydedilen parametreleri alır. Tüm saatler, saat
alanlarının yanında gösterilen Semaphore sunucusunun saat dilimindedir: yönetici
`schedule.timezone` veya `SEMAPHORE_SCHEDULE_TIMEZONE` ayarlamadıkça bu saat dilimi `UTC` olur.

## Name {#scheduleForm-name}

Zamanlamanın Zamanlama sayfasında listelendiği ad. Alan zorunludur. Zamanlamanın ne yaptığını
değiştirmez.

## Template {#scheduleForm-templateId}

Çalıştırma hedefi **Şablon** olduğunda gösterilir.

Zamanlamanın başlattığı görev şablonu. Alan zorunludur. Görev, şablondan başlatılmış gibi
çalışır: şablonun kendi envanteri, deposu, değişken grubu ve diğer ayarlarıyla, ayrıca şablonun
bir görevin değiştirmesine izin verdiği yerlerde aşağıdaki parametrelerle.

## Çalıştırılacak iş akışı {#scheduleForm-workflowId}

Çalıştırma hedefi **İş akışı** olduğunda gösterilir. Zamanlamanın başlattığı iş akışı; bu alan
zorunludur. İş akışlarını zamanlamak Semaphore Pro gerektirir. Bu özellik yoksa alan devre
dışıdır ve **Upgrade to PRO** abonelik iletişim kutusunu açar. Görev parametreleri yalnızca
şablon hedefleri için kullanılabilir.

## Görev parametreleri {#scheduleForm-taskParams}

Bir şablon seçildiğinde gösterilir.

Zamanlamanın başlattığı her görevin parametreleri. Hangi alanların görüneceği şablona bağlıdır:
şablonun anket değişkenleri; dal, envanter, **Limit**, **Etiketler**, **Atlanacak etiketler**
veya **CLI args** gibi bir görevin değiştirmesine izin verdiği seçenekler; ayrıca Ansible'ın ya
da Terraform, OpenTofu ve Terragrunt'un seçenekleri.

Sunucu, zamanlama her tetiklendiğinde şablonu denetler: şablon bir görevin bir değeri
değiştirmesine artık izin vermiyorsa burada kaydedilen o değer yok sayılır.

## Mesaj {#taskParams-message}

İsteğe bağlı. Zamanlamanın başlattığı her görevle birlikte saklanan ve görev geçmişinde
gösterilen bir not, örneğin `Nightly deploy`. Görevin nasıl çalıştığını değiştirmez.

## Anket değişkenleri {#taskParams-survey}

Şablonun anket değişkenleri olduğunda gösterilir.

Zamanlanmış görevler için şablonun anket değişkenlerinin değerleri. Bunlar göreve, birisi anketi
elle doldurduğunda olduğu gibi ulaşır. Zorunlu bir değişkene değer verilmeden zamanlama
kaydedilemez.

Şablonun varsayılan değerleri iletişim kutusu açıldığında kopyalanır ve zamanlamayla birlikte
kaydedilir. Şablonda sonradan değiştirilen bir varsayılan değer, daha önce kaydedilmiş bir
zamanlamaya yansımaz.

Secret türündeki bir değişkenin değeri zamanlamayla birlikte kaydedilmez: zamanlanmış görev bu
değer olmadan çalışır.

## Dal / Etiket {#taskParams-gitBranch}

Şablon bir görevin dalı geçersiz kılmasına izin verdiğinde gösterilir.

Zamanlanmış görevin kullandığı, deponun dalı veya etiketi. Alan şablonun dalıyla başlar. Sunucu
bu değeri yalnızca şablon geçersiz kılmaya izin verdiği sürece kullanır.

## Envanter {#taskParams-inventoryId}

Şablon bir görevin envanteri seçmesine izin verdiğinde gösterilir.

Zamanlanmış görevin, şablonun envanteri yerine üzerinde çalıştığı envanter. Bir Terraform veya
OpenTofu şablonunda alanın adı **Workspace** olur; ancak sunucu bu seçimi yalnızca Ansible
şablonlarına uygular, diğerlerinde şablonun çalışma alanını korur.

## Hata ayıklama {#taskParams-debug}

Hata ayıklamaya izin veren bir Ansible şablonunda gösterilir.

`ansible-playbook` komutunu daha fazla çıktıyla çalıştırır: `-v`, **Hata ayıklama düzeyi** ne
kadar belirtiyorsa o kadar kez tekrarlanır.

## Hata ayıklama düzeyi {#taskParams-debugLevel}

Hata ayıklamaya izin veren bir Ansible şablonunda gösterilir; **Hata ayıklama** işaretlendiğinde
etkindir.

Çıktının ne kadar ayrıntılı olduğu: `1` (`-v`) ile `6` (`-vvvvvv`) arasında. Varsayılan değer
`4`.

## Deneme çalıştırması {#taskParams-dryRun}

Şablon gizlemedikçe bir Ansible şablonunda gösterilir.

Playbook'u `--check` ile çalıştırır: Ansible neyi değiştireceğini bildirir ve hiçbir şeyi
değiştirmez.

## Diff {#taskParams-diff}

Şablon gizlemedikçe bir Ansible şablonunda gösterilir.

Playbook'u `--diff` ile çalıştırır: Ansible dosyalarda ve şablonlarda yaptığı değişiklikleri
gösterir.

## Galaxy kurulumunu atla {#taskParams-skipGalaxyInstall}

Bir görevin bunu değiştirmesine izin veren bir Ansible şablonunda gösterilir.

Playbook çalışmadan önce `requirements.yml` dosyalarındaki rollerin ve koleksiyonların kurulumunu
atlar. Gereksinimler zaten kuruluysa ve görev Ansible Galaxy'ye erişmemeliyse işaretleyin.

## Plan {#taskParams-plan}

Bir Terraform, OpenTofu veya Terragrunt şablonunda gösterilir.

Yalnızca `plan` çalıştırır. Görev plandan sonra sona erer ve hiçbir şey uygulamaz.

## Destroy {#taskParams-destroy}

Bir Terraform, OpenTofu veya Terragrunt şablonunda gösterilir.

Plana ve uygulamaya (apply) `-destroy` ekler: görev, çalışma alanının kaynaklarını oluşturmak
veya güncellemek yerine yok eder.

## Auto Approve {#taskParams-autoApprove}

Bir Terraform, OpenTofu veya Terragrunt şablonunda gösterilir.

Planı bir onay beklemeden uygular. Yalnızca şablon otomatik onaya izin veriyorsa çalışır; her
görevi otomatik olarak onaylamak üzere ayarlanmış bir şablon planı her durumda uygular.

Otomatik onay olmadan zamanlanmış bir görev plandan sonra durur ve birisi görev sayfasında planı
onaylayana ya da reddedene kadar bekler.

## Upgrade {#taskParams-upgrade}

Bir Terraform, OpenTofu veya Terragrunt şablonunda gösterilir.

`init` komutunu `-upgrade` ile çalıştırır: sağlayıcılar ve modüller, yapılandırmanın izin verdiği
en yeni sürümlere güncellenir.

## Reconfigure {#taskParams-reconfigure}

Bir Terraform, OpenTofu veya Terragrunt şablonunda gösterilir.

`init` komutunu `-migrate-state` yerine `-reconfigure` ile çalıştırır: backend yeniden kurulur ve
mevcut durum (state) taşınmaz.

## Run at {#scheduleForm-runAt}

Bir kez çalışan bir zamanlamada gösterilir.

Görevin başlayacağı tarih ve saat; alanın sonunda gösterilen sunucu saat diliminde. Yeni bir
zamanlamada alan bir sonraki tam saatle başlar. Seçilen zaman gelecekte olmalıdır: sunucu geçmiş
bir zamanı reddeder.

Görev başladıktan sonra zamanlama kapatılır ya da **Delete after run** işaretliyse silinir.
Semaphore o anda çalışmıyorsa görev daha sonra başlatılmaz: Semaphore bir sonraki açılışında
zamanlamayı çalıştırmadan kapatır ya da siler.

## Delete after run {#scheduleForm-deleteAfterRun}

Bir kez çalışan bir zamanlamada gösterilir.

Görev başladıktan sonra zamanlamayı siler. Zamanlamayı kapalı olarak saklamak için işaretlemeyin;
böylece yeni bir zaman belirleyip zamanlamayı yeniden açabilirsiniz.

## Show cron format {#scheduleForm-rawCron}

Bir cron zamanlamasında gösterilir.

Cron ifadesini yazmak (açık) ile ifadeyi **Timing** ve zaman onay kutularıyla oluşturmak (kapalı)
arasında geçiş yapar. İkisi de aynı ifadeyi düzenler. Tarayıcı bu seçimi hatırlar.

İfade onay kutularıyla gösterilemediğinde, yani geçersiz olduğunda ya da `@daily` veya
`CRON_TZ=` gibi bir biçim kullandığında açma/kapatma düğmesi açık konumda kilitli kalır.

## Cron {#scheduleForm-cronFormat}

**Show cron format** açık olduğunda bir cron zamanlamasında gösterilir.

Beş alandan oluşan cron ifadesi: dakika, saat, ayın günü, ay, haftanın günü (`0` pazar günüdür).
Alan zorunludur ve sunucu ifadeyi siz yazarken denetler. Yeni bir zamanlama `* * * * *` ile, yani
her dakika olarak başlar.

```
0 3 * * *       every day at 03:00
*/15 * * * *    every 15 minutes
30 8 * * 1-5    at 08:30 from Monday to Friday
0 0 1 * *       at midnight on the first day of every month
```

Sunucu ayrıca `@hourly`, `@daily`, `@weekly`, `@monthly`, `@yearly` ve `@every 1h30m`
biçimlerini ve başka bir saat dilimi için `CRON_TZ=Europe/Berlin` gibi bir öneki kabul eder.
Aşağıdaki önizleme bunların bir sonraki çalıştırma zamanını gösteremez.

## Timing {#scheduleForm-timing}

**Show cron format** kapalı olduğunda bir cron zamanlamasında gösterilir.

Görevin ne sıklıkla çalıştığı. Aşağıdaki onay kutuları buna göre değişir:

- **Hourly**: **Minutes**.
- **Daily**: **Hours** ve **Minutes**.
- **Weekly**: **Weekdays**, **Hours** ve **Minutes**.
- **Monthly**: **Days**, **Hours** ve **Minutes**.
- **Yearly**: **Months**, **Days**, **Hours** ve **Minutes**.

## Months {#scheduleForm-months}

**Timing** değeri **Yearly** olduğunda gösterilir.

Görevin çalıştığı aylar. Birden fazlasını işaretlerseniz görev her birinde çalışır. Hiçbiri
işaretli değilse görev her ay çalışır.

## Weekdays {#scheduleForm-weekdays}

**Timing** değeri **Weekly** olduğunda gösterilir.

Görevin çalıştığı haftanın günleri. Hiçbiri işaretli değilse görev her gün çalışır.

## Days {#scheduleForm-days}

**Timing** değeri **Monthly** veya **Yearly** olduğunda gösterilir.

Görevin çalıştığı ayın günleri. O günü olmayan bir ay atlanır: ayın 31'ine ayarlanmış bir görev
nisanda çalışmaz. Hiçbiri işaretli değilse görev her gün çalışır.

## Hours {#scheduleForm-hours}

**Timing** değeri **Daily**, **Weekly**, **Monthly** veya **Yearly** olduğunda gösterilir.

Görevin çalıştığı saatler; sağda gösterilen saat diliminde. Hiçbiri işaretli değilse görev her
saat çalışır.

## Minutes {#scheduleForm-minutes}

**Show cron format** kapalı olduğunda bir cron zamanlamasında gösterilir.

Görevin çalıştığı, saatin dakikaları; beşer dakikalık adımlarla. Hiçbiri işaretli değilse görev
her dakika çalışır: saatte bir veya günde bir çalışması gereken bir görev için en az birini,
örneğin `:00` değerini işaretleyin.

## Next run time {#scheduleForm-nextRun}

Formdaki haliyle zamanlamaya göre bir sonraki görevin ne zaman başlayacağı: sunucunun saat
diliminde ve tarayıcınızın yerel saatinde. Tire, ifadenin geçersiz olduğu ya da `@daily` gibi
önizlemenin okuyamadığı bir ifade olduğu anlamına gelir.

## Etkin {#scheduleForm-active}

Zamanlamanın görev başlatıp başlatmadığı. Bir zamanlamayı çalıştırmadan saklamak için işareti
kaldırın. Zamanlama listesindeki açma/kapatma düğmesi de aynı işi yapar. Yeni bir zamanlama
etkindir.
