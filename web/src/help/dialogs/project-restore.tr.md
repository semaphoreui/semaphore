---
form: src/components/RestoreProjectForm.vue
---

# Projeyi geri yükle...

Bir projenin Ayarlar sayfasındaki **Projeyi yedekle** ile oluşturulmuş bir yedek dosyasından yeni
bir proje oluşturur. Yeni proje; yedekte tanımlı görev şablonlarını, envanterleri, depoları,
değişken gruplarını, anahtarları, zamanlamaları, entegrasyonları ve diğer öğeleri alır ve siz
projenin sahibi olursunuz. Sunucunun yöneticisi tüm kullanıcıların proje oluşturmasına izin
vermedikçe yalnızca bir yönetici proje geri yükleyebilir.

## Proje adı {#restoreProject-name}

Yeni projenin adı. Alan zorunludur ve yedek dosyasında yazılı adın yerine geçer.

Ad, sunucudaki tüm projelerin adlarından farklı olmalıdır: sunucu, zaten kullanılan bir adla proje
geri yüklemeyi reddeder.

## Yedek dosyası {#restoreProject-file}

Yedeğin JSON dosyası. **Restore** düğmesine basmadan önce dosyayı seçin.

Bir yedek, anahtarların gizli değerlerini ve değişken gruplarının **Secrets** sekmesindeki gizli
değerleri içermez: geri yüklemeden sonra Semaphore size kaç anahtarın boş olduğunu ve gizli
değerlerinin yeniden girilmesi gerektiğini bildirir; değişken gruplarının gizli değerleri de
yeniden girilmelidir. Doğrudan başka bir alana (örneğin bir deponun adresine) yazılmış bir parola,
dosyada olduğu gibi geri gelir. Projenin üyeleri ve görev geçmişi yedeğe dahil değildir.
Semaphore'un daha yeni bir sürümünün yazdığı bir yedek reddedilir.
