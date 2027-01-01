---
form: src/components/ProjectForm.vue
skip: newProject-defaultExecutionEnvironment
---

# Yeni proje

Bir proje, tek bir işin görev şablonlarını, envanterlerini, depolarını, değişken gruplarını ve
anahtarlarını, ayrıca bu iş üzerinde çalışan kişileri bir arada tutar. Oluşturduğunuz projenin
sahibi siz olursunuz. Sunucunun yöneticisi tüm kullanıcılara izin vermedikçe yalnızca bir yönetici
proje oluşturabilir. Aşağıdaki tüm ayarlar daha sonra projenin Ayarlar sayfasında değiştirilebilir.

## Proje adı {#newProject-name}

Projenin, kenar çubuğunun üst kısmındaki proje menüsünde listelendiği ad. Alan zorunludur.

## En fazla paralel görev sayısı {#newProject-maxParallelTasks}

Bu projenin kaç görevinin aynı anda çalışabileceği. Sınırın üzerinde başlatılan bir görev,
çalışan görevlerden biri bitene kadar kuyrukta bekler.

Projeye özel bir sınır koymamak için alanı boş bırakın veya `0` girin. Sunucunun yöneticisi
tarafından belirlenen, sunucunun tamamına ait sınır her iki durumda da geçerlidir.

## Telegram sohbet kimliği {#newProject-tg}

İsteğe bağlı. Bu projenin uyarılarını alan Telegram sohbeti. Alan boşsa uyarılar, sunucunun tamamı
için ayarlanmış sohbete gider.

Alan yalnızca yönetici sunucu için Telegram uyarılarını açtıysa ve bu proje için uyarılara izin
veriliyorsa etkili olur.

## Bu proje için uyarılara izin ver {#newProject-alert}

Bu projenin görevleri için uyarıları açar. Uyarıların nereye gideceğini sunucunun tamamı için
yöneticisi belirler: e-posta, Telegram, Slack, Rocket.Chat, Microsoft Teams, DingTalk veya Gotify.

- Bir görev başarısız olduğunda, projenin görevi görebilen ve hesabında uyarıları açmış olan
  üyelerine bir e-posta gönderilir.
- Bir görev başarılı olduğunda, başarısız olduğunda veya onay beklediğinde mesajlaşma
  uygulamalarına bir mesaj gönderilir.

## Demo {#newProject-demo}

Yeni projeyi, Semaphore'u denemek için örneklerle doldurur: herkese açık
`https://github.com/semaphoreui/semaphore-demo.git` deposu, envanterler, bir vault parolası
anahtarı ve **Build**, **Deploy** ve **Tools** görünümlerine ayrılmış Ansible, OpenTofu,
Terragrunt, Bash ve PowerShell görev şablonları.

Örneksiz bir proje için açma/kapatma düğmesini kapalı bırakın: proje yalnızca **None** anahtarını
ve **All** görünümünü alır. Örnekler projenin sıradan öğeleridir: dilediğiniz gibi düzenleyin veya
silin.
