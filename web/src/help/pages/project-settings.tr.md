---
form: src/views/project/Settings.vue, src/components/ProjectForm.vue
skip: newProject-demo
---

# Proje ayarları

Projenin bütününe ait ayarlar: adı, aynı anda kaç görevinin çalışabileceği ve uyarı gönderip
göndermediği. Formun altındaki Tehlikeli bölge, projenin tamamını etkileyen işlemleri içerir:
yedeği, önbelleği ve silinmesi. Formdaki değişiklikler **Kaydet** düğmesinden sonra geçerli olur.

## Proje adı {#newProject-name}

Projenin, kenar çubuğunun üst kısmındaki proje menüsünde listelendiği ad. Alan zorunludur.

## En fazla paralel görev sayısı {#newProject-maxParallelTasks}

Bu projenin aynı anda kaç görevinin çalışabileceği. Sınırın üzerinde başlatılan bir görev, çalışan
görevlerden biri bitene kadar kuyrukta bekler.

Projeye özel bir sınır olmaması için alanı boş bırakın veya `0` girin. Sunucunun yöneticisi
tarafından belirlenen, sunucunun tamamına ait sınır her iki durumda da geçerlidir.

## Default execution environment {#newProject-defaultExecutionEnvironment}

Seçimi **Default** olarak bırakılan şablonların görevleri için kullanılan ortam. **Not set**
seçiliyse bu görevler ortam olmadan çalışır.

Alan, **Execution Environments** sayfasında yönetilen bu projenin ortamlarını listeler. Yalnızca
sunucunun planı ortamları içeriyorsa görünür.

## Telegram sohbet kimliği {#newProject-tg}

İsteğe bağlı. Bu projenin uyarılarını alan Telegram sohbeti. Alan boşsa uyarılar, sunucunun tamamı
için ayarlanmış sohbete gider.

Alan yalnızca yönetici sunucuda Telegram uyarılarını açmışsa ve bu proje için uyarılara izin
verilmişse etkilidir.

## Bu proje için uyarılara izin ver {#newProject-alert}

Bu projenin görevleri için uyarıları açar. Uyarıların nereye gideceğini sunucunun yöneticisi,
sunucunun tamamı için belirler: e-posta, Telegram, Slack, Rocket.Chat, Microsoft Teams, DingTalk
veya Gotify.

- Bir görev başarısız olduğunda, projenin görevi görebilen ve hesabında uyarıları açmış üyelerine
  bir e-posta gönderilir.
- Bir görev başarılı olduğunda, başarısız olduğunda veya onay beklediğinde mesajlaşma
  uygulamalarına bir mesaj gönderilir.

Bir görev şablonu, başarılı veya başarısız görevlerinin uyarı göndermesini engelleyebilir.

## Test Alerts {#settings-testAlerts}

Sunucuda açık olan her kanal üzerinden bir test uyarısı gönderir; böylece bu projenin uyarılarının
ulaştığını kontrol edebilirsiniz.

Düğme yalnızca **Bu proje için uyarılara izin ver** işaretlenip kaydedildiğinde çalışır. Önce bunu
işaretleyin ve **Kaydet** düğmesine basın.

## Projeyi yedekle {#settings-exportProject}

Projenin yapılandırmasını içeren bir JSON dosyası indirir: görev şablonları, envanterler, depolar,
değişken grupları, anahtarlar, zamanlamalar, entegrasyonlar ve projede ayarlanmış diğer her şey.
Dosya, kenar çubuğunun üst kısmındaki proje menüsünde bulunan **Projeyi geri yükle** ile yeniden
bir projeye dönüştürülebilir.

Dosyaya anahtarların gizli değerleri ve değişken gruplarının **Secrets** sekmesindeki gizli
değerler dahil edilmez: bunların geri yüklemeden sonra yeniden girilmesi gerekir. Diğer her şey
olduğu gibi kopyalanır; doğrudan başka bir alana yazılmış bir parola da: içinde parola bulunan bir
depo adresi, statik bir envanterin metni, sıradan değişkenlerin ve ortam değişkenlerinin
değerleri. Dosyayı paylaşmadan önce bu tür değerler içerip içermediğini kontrol edin. Görev geçmişi
yedeğe dahil değildir.

## Önbelleği temizle {#settings-clearCache}

Semaphore'un bu proje için sunucuda tuttuğu dosyaları, örneğin depoların kopyalarını siler. Bu
dosyalar bir sonraki görev başladığında yeniden indirilir.

Bir görev, bir deponun eskimiş veya bozuk bir kopyası yüzünden başarısız olduğunda kullanın. İşlem
geri alınamaz ve projenin ayarlarına dokunmaz.

## Projeyi sil {#settings-deleteProject}

Projeyi içindeki her şeyle birlikte siler: görev şablonları, görev geçmişi, envanterler, depolar,
değişken grupları, anahtarlar ve zamanlamalar. Semaphore önce onay ister.

Silinen bir proje geri getirilemez. Yeniden ihtiyaç duyabileceğiniz bir projeyi silmeden önce bir
yedeğini indirin.
