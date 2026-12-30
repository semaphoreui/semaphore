---
form: src/components/RunnerForm.vue
---

# Runner'ı düzenle

Runner, görevleri Semaphore sunucusu yerine kendi makinesinde çalıştıran ayrı bir `semaphore runner`
işlemidir. Sunucu görevleri runner'larda çalıştıracak şekilde ayarlandığında ya da görev şablonunun
veya envanterinin bir runner etiketi olduğunda görev bir runner'a gider. Sunucu bu durumda etkin,
kayıtlı, çevrimiçi ve paralel görev sınırına ulaşmamış bir runner seçer: önce projenin runner'ları,
sonra genel runner'lar; her grup içinde rastgele sırayla. Eşleşen her runner çevrimdışı veya
meşgulse görev kuyrukta bekler; hiçbir runner eşleşmezse görev başarısız olur.

## Ad {#runner-name}

Zorunlu. Runner'ın Runner'lar sayfasında listelendiği ad, örneğin üzerinde çalıştığı sunucu.
Runner'ın hangi görevleri alacağını değiştirmez.

## Tags {#runner-tags}

Semaphore Pro'da kullanılabilir; diğer sürümlerde alan kilitlidir.

Bu runner'ın görevlerini belirleyen etiketler. Runner etiketi olan bir görev yalnızca o etiketi
taşıyan runner'lara gider; görev şablonunun etiketi, envanterin etiketine göre önceliklidir. Bir
etiket yazıp Enter tuşuna basın ya da diğer runner'ların kullandığı bir etiketi seçin. Boş ve
tekrarlanan etiketler kaydetme sırasında atılır.

**Is default** işaretli değilse bir proje runner'ının en az bir etiketi olmalıdır.

## Is default {#runner-isDefault}

Runner etiketi olmayan bir görev yalnızca varsayılan olarak işaretlenmiş runner'lara gider.
Yalnızca kendi etiketlerinden birini taşıyan görevleri alması gereken bir runner için kutunun
işaretini kaldırın.

Kutu, yeni bir genel runner için işaretli, yeni bir proje runner'ı için işaretsiz gelir.

## Kayıt {#runner-registered}

Bir runner oluşturduğunuzda gösterilir.

- İşaretli (varsayılan): sunucu runner'ı token'ıyla birlikte oluşturur. **Oluştur** düğmesinden
  sonra iletişim kutusu token'ı ve runner'ı bu token'la başlatan komutları gösterir.
- İşaretsiz: runner hiçbir token olmadan oluşturulur. Daha sonra, bir saat geçerli, tek
  kullanımlık bir kayıt token'ı almak için runner'ın satırındaki
  **Kayıt token'ını yeniden oluştur** düğmesine (iki oklu simge) tıklayın ve runner'ı
  `semaphore runner register` ile kaydedin.

Kayıtlı olmayan bir runner görev almaz.

## Webhook {#runner-webhook}

İsteğe bağlı. Sunucunun bu runner'a bir görev verdiğinde çağırdığı URL; örneğin runner'ı ihtiyaç
anında başlatmak için. Sunucu, JSON gövdeli bir `POST` isteği gönderir:

```json
{"action": "start", "project_id": 1, "task_id": 42, "template_id": 7, "runner_id": 3}
```

URL 30 saniye içinde 200 veya 204 durum koduyla yanıt vermelidir; aksi halde görev başarısız olur.
Webhook'u olan bir runner, sunucuyu son zamanlarda yoklamamış olsa bile her zaman çevrimiçi
sayılır. Sürekli çalışan bir runner için alanı boş bırakın.

## En fazla paralel görev sayısı {#runner-maxParallelTasks}

Runner'ın aynı anda çalıştırabileceği görev sayısı. Sınıra ulaşıldığında sonraki görev eşleşen
başka bir runner'a gider ya da kuyrukta bekler. Sınır olmaması için alanı boş bırakın veya `0`
girin.

## Etkin {#runner-active}

Yalnızca etkin bir runner yeni görev alır. Runner'ı silmeden hizmet dışı bırakmak için kutunun
işaretini kaldırın; runner listesindeki açma/kapatma düğmesi de aynı işi yapar.

Yeni bir runner için kutu işaretsiz gelir: kutuyu işaretleyin ya da runner'ı daha sonra listeden
etkinleştirin.
