---
form: src/components/IntegrationMatcherForm.vue
---

# Edit Matcher

Eşleştirici, gelen istek üzerindeki bir koşuldur. Eşleştiriciler, projenin takma adına gelen bir
isteğin hangi entegrasyonu başlatacağına karar verir; böylece tek bir URL birden fazla entegrasyona
hizmet edebilir: bir entegrasyon yalnızca tüm eşleştiricileri sağlandığında çalışır. Eşleştiriciler
yalnızca entegrasyonda **Proje takma adını kullan** açık olduğunda kullanılır; bu seçenek açıkken
entegrasyona yalnızca proje takma adı üzerinden ulaşılır.

Proje takma adıyla bulunan ve hiç eşleştiricisi olmayan bir entegrasyon hiçbir zaman çalışmaz: en
az bir eşleştirici ekleyin.

## Name {#integrationMatcherForm-name}

Eşleştiricinin, entegrasyonun sayfasında listelendiği ad. Eşleştiricinin neyi denetlediğini
değiştirmez. Alan zorunludur.

## Match on {#integrationMatcherForm-matchType}

Eşleştiricinin okuduğu istek bölümü:

- **Header**: bir istek başlığının değeri.
- **Body**: isteğin gövdesi.

## Body Data Format {#integrationMatcherForm-bodyDataType}

**Match on** değeri **Body** olduğunda gösterilir.

Gövdenin nasıl okunacağı:

- **JSON**: gövde JSON olarak ayrıştırılır ve **Key**, içindeki tek bir değerin yoludur.
- **String**: gövdenin tamamı metin olarak karşılaştırılır ve **Key** kullanılmaz.

## Key {#integrationMatcherForm-key}

İstekten neyin okunacağı. Alan zorunludur.

- **Header** için: başlığın adı, örneğin `X-GitHub-Event`. Büyük/küçük harf fark etmez.
- **JSON** biçimindeki **Body** için: değerin yolu, parçaları noktalarla birleştirilmiş olarak; bir
  dizinin öğesi `.[0]` şeklinde yazılır, örneğin `repository.full_name` veya `commits.[0].id`.
- **String** biçimindeki **Body** için: kullanılmaz, ancak form bir değer ister; herhangi bir şey
  yazın.

## Comparison Method {#integrationMatcherForm-method}

İstekten okunan değerin **Value** ile nasıl karşılaştırılacağı:

- **==**: ikisi eşittir.
- **!=**: ikisi farklıdır. İstekte bulunmayan bir başlık veya anahtar farklı sayılır.
- **Contains**: istekten okunan değer **Value** değerini içerir.

## Value {#integrationMatcherForm-value}

Karşılaştırılacak metin, örneğin `push` veya `refs/heads/main`. Karşılaştırma birebirdir ve
büyük/küçük harfe duyarlıdır. JSON gövdesindeki bir sayı veya mantıksal (boolean) değer metin
biçimiyle karşılaştırılır: `42`, `true`. Alan zorunludur.
