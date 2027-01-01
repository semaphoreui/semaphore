---
form: src/components/ExecutionEnvironmentForm.vue
---

# Yürütme ortamı

Görevlerin ihtiyaç duyduğu araçları içeren, bir adla kaydedilmiş konteyner imajı. Bir şablon bir
ortam seçer ya da projenin veya sistemin varsayılanını alır. Görevler yalnızca Docker veya
Kubernetes yürütücüsü olan runner'larda konteynerde çalışır.

## Ad {#executionEnvironment-name}

Ortamın listedeki adı, projede benzersizdir. Alan zorunludur.

## Açıklama {#executionEnvironment-description}

Ortamın ne için olduğu; listede adın altında gösterilir.

## Image {#executionEnvironment-image}

Görev konteynerinin başlatıldığı imaj, örneğin `quay.io/ansible/awx-ee:24.6.1`. Alan zorunludur.

Etiket ve özet (digest) yoksa imaj `latest` olur ve iki görev arasında değişebilir; bu yüzden bir sürüm belirtin.
Değişiklik yalnızca yeni görevler için geçerlidir: bir görev, oluşturulduğu imajı korur.

## Pull policy {#executionEnvironment-pullPolicy}

Runner'ın imajı ne zaman çektiği: her görevden önce **Always**, runner'da yoksa **If not present**
veya **Never**. **As set on the runner** seçimi runner yapılandırmasına bırakır. Paylaşılan bir
runner'daki özel imaj için **Always** seçin: aksi halde başka bir proje oradaki kopyayı
kullanabilir.

## Registry credential {#executionEnvironment-registryKeyId}

Runner'ın kayıt defterine giriş yaptığı, bu projeye ait kullanıcı adı ve parola anahtarı. Herkese
açık bir imaj için alanı boş bırakın.

İmaj başka bir kayıt defterine geçtiğinde, parola başka bir ana makineye gitmesin diye anahtar
temizlenir. Genel bir ortamın anahtarı yoktur: kayıt defterine erişimi runner'larda yapılandırın.
