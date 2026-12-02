---
form: src/components/WorkflowRunDialog.vue
---

# İş akışını çalıştır

Anketini yanıtladığınızda iş akışının bir çalıştırmasını başlatır. İletişim kutusu yalnızca anketi
olan bir iş akışı için açılır: anketi olmayan bir iş akışı hemen başlar. **Çalıştırma** düğmesine
bastıktan sonra yeni çalıştırmanın sayfası açılır; sunucu değerleri reddederse iletişim kutusu
yanıtlarınızla birlikte açık kalır.

## Değişkenler {#workflowRunDialog-survey}

İş akışının anketindeki her değişken için, anketteki sırayla ve varsayılan değeri doldurulmuş bir
alan. `*` ile işaretlenmiş bir alan zorunludur, Integer türündeki bir alan yalnızca rakam kabul
eder, bir liste alanı ise tek bir değer ya da değişken birden fazlasına izin veriyorsa istenilen
sayıda değer alır. Tüm alanlar geçerli olana kadar **Çalıştırma** hiçbir şey başlatmaz.

Değerler çalıştırmayla birlikte saklanır ve çalıştırmanın sayfasında **Değişkenler** altında
gösterilir. İş akışındaki bir görev bu değerleri kendiliğinden almaz: görevin şablonundaki bir
değişken, yalnızca görevin düğümü onu iş akışının bir değişkenine bağladığında bir değer alır.
Yalnızca adın aynı olması hiçbir şey aktarmaz.

Bir iş akışı anketi gizli değer tutmaz, çünkü çalıştırma değerlerini açık metin olarak saklar.
Parolaları ve token'ları bunun yerine bir anahtara veya bir değişken grubuna koyun.
