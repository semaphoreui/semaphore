---
form: src/components/EditViewsForm.vue
---

# Görünümleri düzenle

Görünümler, görev şablonları listesinin üstündeki sekmelerdir. Bir görünüm, içine koyduğunuz
şablonları ya da projenin tüm şablonlarını gösterir. İletişim kutusu her değişikliği hemen
kaydeder: iletişim kutusunun tamamı için bir Kaydet düğmesi yoktur. Sekmelerin sırasını
değiştirmek için bir görünümü tutamacından sürükleyin.

## Başlık {#viewsForm-title}

Sekmenin adı. Adı yazın ve alanın yanındaki onay işaretiyle onaylayın; çarpı işareti kayıtlı
başlığı geri getirir. Yeni bir görünüm, bir başlığı olduğunda ve siz başlığı onayladığınızda ya da
ayarlarından birini değiştirdiğinizde kaydedilir. İletişim kutusunu kapatmak, onaylamadığınız bir
başlığı kaydetmez.

Dişli simgesi, görünümün ayarlarını başlığının altında açar.

## Sil {#viewsForm-viewDelete}

Çöp kutusu simgesi görünümü sormadan hemen siler. Görünümün şablonları silinmez: projede kalırlar
ve artık hiçbir görünümde yer almazlar.

## Type {#viewsForm-type}

Sekmenin hangi şablonları gösterdiği:

- **Custom**: şablon iletişim kutusundaki **Görünüm** alanında bu görünüm seçili olan şablonlar.
  Varsayılan budur.
- **All**: görünümü ne olursa olsun projenin tüm şablonları.

Bir üye, hangi görünümde olursa olsun yalnızca görmesine izin verilen şablonları görür.

## Sort by {#viewsForm-sortColumn}

Sekmedeki şablonların sıralandığı sütun; tek seçenek **Name**. Bu alanın ayarlanmadığı bir sekme
de ada göre sıralanır; bu nedenle alan, **Reverse** ile birlikte önem kazanır.

## Reverse {#viewsForm-sortReverse}

Sekmeyi azalan sırada sıralar. Yalnızca **Sort by** ayarlandığında çalışır.

## Hidden {#viewsForm-hidden}

Sekmeyi, projenin kaynaklarını yönetemeyen üyelerden gizler. Yönetebilenler ise sekmeyi üstü
çizili olarak görmeye devam eder. Bir sekmeyi gizlemek şablonlarını gizlemez: **All** türündeki
bir görünüm onları yine listeler.

## Show task counts {#viewsForm-showTemplateStats}

Sekmenin şablonlarından kaçının hangi durumda olduğunu sekmede, renkli bölümlerden oluşan tek bir
çip olarak gösterir: başarılı olan bir son görev için yeşil, başarısız olan için kırmızı,
durdurulan bir görev veya hiç başlatılmamış bir şablon için gri, onay bekleyen bir görev için
turuncu, kuyrukta bekleyen veya çalışan bir görev için mavi. Varsayılan olarak kapalıdır ve sayılar
yalnızca bu seçeneği açık olan görünümler için hesaplanır.

## Görünüm ekle {#viewsForm-add}

Listenin sonuna, başlığını yazabileceğiniz boş başlıklı bir görünüm ekler.
