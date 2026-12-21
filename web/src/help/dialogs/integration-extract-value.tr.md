---
form: src/components/IntegrationExtractValueForm.vue
---

# Edit Extract Value

Çıkarılan bir değer, gelen isteğin bir parçasını (örneğin bir push olayının dalını) alır ve
entegrasyonun başlattığı göreve aktarır. Entegrasyonun tüm değerleri, görev başlatan her istekten
alınır.

## Name {#integrationValueForm-name}

Değerin entegrasyon sayfasında listelendiği ad. Neyin alındığını veya nereye gittiğini değiştirmez.
Alan zorunludur.

## Source of the Value {#integrationValueForm-valueSource}

Değerin isteğin hangi bölümünden alındığı:

- **Header**: bir istek başlığının değeri.
- **Body**: isteğin gövdesi.

## Data Type of Body {#integrationValueForm-bodyDataType}

**Source of the Value** alanı **Body** olduğunda gösterilir.

Gövdenin nasıl okunduğu:

- **JSON**: gövde JSON olarak ayrıştırılır ve **Key**, içindeki tek bir değerin yoludur. Değer
  JSON türünü korur: bir sayı, bir liste veya bir nesne göreve olduğu gibi ulaşır.
- **String**: gövdenin tamamı metin olarak alınır ve **Key** kullanılmaz.

## Key {#integrationValueForm-key}

İstekten ne alınacağı. Alan zorunludur.

- **Header** için: başlığın adı, örneğin `X-GitHub-Event`. Büyük/küçük harf fark etmez. İstekte
  bulunmayan bir başlık boş bir değer verir.
- **JSON** biçimindeki **Body** için: değerin yolu; parçaları noktalarla birleştirilir, bir dizinin
  öğesi `.[0]` biçiminde yazılır, örneğin `repository.full_name` veya `commits.[0].id`. Gövdede
  bulunmayan bir yol değer vermez ve görev, entegrasyonda ayarlanmış değeri korur.
- **String** biçimindeki **Body** için: kullanılmaz, ancak form bir değer ister; herhangi bir şey
  yazın.

## Variable Usage {#integrationValueForm-variableType}

Değerin bir şablonun görevinde nereye gittiği:

- **Variables**: görevin bir ek değişkeni; bir anket değişkeninin yanıtı nasıl aktarılıyorsa öyle
  aktarılır. Aynı adı taşıyan bir yanıtın veya değişken grubundaki bir değişkenin yerini alır.
- **Task Params**: görevin bir parametresi; görev iletişim kutusundaki seçenekler nasıl
  saklanıyorsa öyle saklanır. Şablon dalın geçersiz kılınmasına izin veriyorsa `git_branch` adı
  görevin dalını belirler; baştaki `refs/heads/` kaldırılır.

İş akışı çalıştıran bir entegrasyon bu kullanımı yok sayar: her değer, iş akışının **Variable**
alanında adı verilen anket değişkeninin yanıtı olur.

## Variable {#integrationValueForm-variable}

Değerin aktarıldığı ad; örneğin playbook'un `{{ branch }}` olarak okuduğu bir ek değişken için
`branch`. Alan zorunludur.
