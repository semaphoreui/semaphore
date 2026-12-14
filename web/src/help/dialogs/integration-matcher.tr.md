---
form: src/components/IntegrationMatcherForm.vue
---

# Edit Matcher

Eşleştirici, gelen istek üzerindeki bir koşuldur. Entegrasyonun yetkilendirmesini geçen bir istek,
bir çalıştırmayı yalnızca o çalıştırmanın tüm eşleştiricileri sağlandığında başlatır; böylece tek
bir endpoint URL'si birden fazla çalıştırmaya hizmet edebilir.

Eşleştiricisi olmayan bir çalıştırma hiçbir zaman başlamaz. Entegrasyonunun geçirdiği her istekte
başlaması için **Match on** değeri **Always** olan bir eşleştirici ekleyin.

## Name {#integrationMatcherForm-name}

Eşleştiricinin, entegrasyonun sayfasında listelendiği ad. Eşleştiricinin neyi denetlediğini
değiştirmez. Alan zorunludur.

## Match on {#integrationMatcherForm-matchType}

Eşleştiricinin okuduğu istek bölümü:

- **Header**: bir istek başlığının değeri.
- **Body**: isteğin gövdesi.
- **Always**: herhangi bir istek. Eşleştirici hiçbir şey okumaz; entegrasyonunun geçirdiği her
  istekte başlayan bir çalıştırma için kullanın.

## Body Data Format {#integrationMatcherForm-bodyDataType}

**Match on** değeri **Body** olduğunda gösterilir.

Gövdenin nasıl okunacağı:

- **JSON**: gövde JSON olarak ayrıştırılır ve **Key**, içindeki tek bir değerin yoludur.
- **String**: gövdenin tamamı metin olarak karşılaştırılır ve **Key** kullanılmaz.

## Key {#integrationMatcherForm-key}

**Match on** değeri **Always** olduğunda gösterilmez.

İstekten neyin okunacağı. Alan zorunludur.

- **Header** için: başlığın adı, örneğin `X-GitHub-Event`. Büyük/küçük harf fark etmez.
- **JSON** biçimindeki **Body** için: değerin yolu, parçaları noktalarla birleştirilmiş olarak; bir
  dizinin öğesi `.[0]` şeklinde yazılır, örneğin `repository.full_name` veya `commits.[0].id`.
- **String** biçimindeki **Body** için: kullanılmaz, ancak form bir değer ister; herhangi bir şey
  yazın.

## Comparison Method {#integrationMatcherForm-method}

**Match on** değeri **Always** olduğunda gösterilmez.

İstekten okunan değerin **Value** ile nasıl karşılaştırılacağı:

- **==**: ikisi eşittir.
- **!=**: ikisi farklıdır. İstekte bulunmayan bir başlık veya anahtar farklı sayılır.
- **Contains**: istekten okunan değer **Value** değerini içerir.

## Value {#integrationMatcherForm-value}

**Match on** değeri **Always** olduğunda gösterilmez.

Karşılaştırılacak metin, örneğin `push` veya `refs/heads/main`. Karşılaştırma birebirdir ve
büyük/küçük harfe duyarlıdır. JSON gövdesindeki bir sayı veya mantıksal (boolean) değer metin
biçimiyle karşılaştırılır: `42`, `true`. Alan zorunludur.
