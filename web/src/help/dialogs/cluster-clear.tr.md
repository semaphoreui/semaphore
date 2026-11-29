---
form: src/views/Cluster.vue
---

# Görevleri Redis'ten temizle

Bir kümenin düğümleri görev havuzunun durumunu Redis'te paylaşır: hangi görevlerin beklediği,
hangilerinin çalıştığı ve her birinin hangi düğüme ait olduğu. Bu iletişim kutusu, takılı kalmış bir
kümeyi kurtarmak için işaretlediğiniz kayıt gruplarını Redis'ten siler; örneğin bitmiş olduğu hâlde
hâlâ çalışıyor görünen bir görev olduğunda. Veritabanından hiçbir şey silinmez: görevler
durumlarını, günlüklerini ve geçmişlerini korur.

Ne işaretlerseniz işaretleyin, her düğüm ayrıca bellekte tuttuğu görevleri bırakır ve onları
Redis'ten ve veritabanından yeniden okur. İletişim kutusu açıldığında yalnızca **Kuyruk**
işaretlidir; yalnızca takılı kalan grupları işaretleyin. Sonuç, kaç kaydın kaldırıldığını gösterir.

## Kuyruk {#clusterClearDialog-queue}

Bir düğümün kendilerini başlatmasını bekleyen görevler. Temizlenen görevler başlatılmaz:
veritabanında Waiting durumuyla kalırlar. Onları durdurun ya da şablonlarını yeniden çalıştırın.

## Çalışıyor {#clusterClearDialog-running}

Kümenin çalışıyor saydığı görevler. Temizlemek onları durdurmaz: görev runner'ında çalışmaya devam
eder. Ancak küme onu izlemeyi bırakır: görev artık sunucunun ve runner'ının paralel görev
sınırlarında hesaba katılmaz; bu yüzden sınırların izin verdiğinden fazla görev başlayabilir ve bir
runner'ın henüz almadığı bir görev artık ona teslim edilmez.

## Projeye göre etkin {#clusterClearDialog-active}

Her projenin bitmemiş görevleri. Bunlar bir projenin paralel görev sınırını uygular ve şablon
paralel görevlere izin vermiyorsa, şablonun bir görevi çalışırken ikinci bir görevinin başlamasını
engeller. Bir projenin görevleri, bitmiş görevlerin arkasında sonsuza kadar bekliyorsa bu grubu
temizleyin. O anda çalışan görevler artık sayılmaz; bu yüzden projenin yeni görevleri onların
yanında başlayabilir.

## Takma adlar {#clusterClearDialog-aliases}

Terraform, OpenTofu ve Terragrunt görevlerinin ömürleri boyunca aldıkları, göreve eşlenen rastgele
adlar. Çalışan bir görev, sunucudaki Terraform state'ine bu adla ulaşır: temizlendikten sonra bu
uygulamaların çalışan bir görevi artık bu adla bulunamaz.

## Sahiplenmeler {#clusterClearDialog-claims}

Her görevin hangi düğüme ait olduğu. Bir düğüm, görevlerinin sahiplenmelerini her dakika yeniler;
yenilenmeyen bir sahiplenme beş dakika sonra sona erer. Sahiplenmesi olmayan bir görev sahipsiz
sayılır: henüz bir runner'a ulaşmamış bir görev başka bir düğüm için kuyruğa geri konur, bir
runner'ın zaten çalıştırdığı bir görev ise orada bitmeye bırakılır.

## Çalışma zamanı alanları {#clusterClearDialog-runtimeFields}

Her görevin veritabanında tutulmayan ayrıntıları: görevi başlatan kullanıcı, görevin başlatıldığı
sürüm, takma adı, runner'ı ve durumu ile her görevin projesi. Bunlar olmadan, bir görevi başlatmamış
bir düğüm o görev hakkında daha az bilgi gösterir ve sahipsiz görev temizleyicisi çalışan bir
görevi atlar; bu yüzden takılı kalmış bir kayıt artık kendiliğinden kaldırılmaz.
