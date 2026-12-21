---
form: src/components/InventoryHostForm.vue
---

# Sunucuyu düzenle

Yönetilen bir envanterin bir sunucusu. Envanteri kullanan bir görev, envanterin sunucu listesinde
açık olan sunucularında çalışır.

Bir envanter kaynağından içe aktarılan bir sunucu o kaynak tarafından yönetilir. Adı ve
değişkenleri salt okunurdur ve her eşitlemede güncellenir. Açıklama, içe aktarılmamış gruplar ve
Etkin açma/kapatma düğmesi düzenlenebilir kalır.

## Ad {#inventoryHostForm-name}

Ansible'ın sunucuyu tanıdığı ad; değişkenler `ansible_host` ayarlamadıkça Ansible'ın bağlandığı
adres de budur. Alan zorunludur. Bir ad kendi envanterinde benzersizdir ve büyük/küçük harf fark
eder: `web1` ve `Web1` iki ayrı sunucudur. Ad boşluk, virgül, köşeli parantez veya iki nokta
içeremez ve en fazla 250 karakter uzunluğunda olabilir.

## Açıklama {#inventoryHostForm-description}

İsteğe bağlı. Sunucu listesinde gösterilen, insanlar için bir not. Ansible'a aktarılmaz.

## Gruplar {#inventoryHostForm-groups}

İsteğe bağlı. Bu sunucunun bulunduğu gruplar. Bir sunucu birden fazla grupta olabilir. Gruplar,
Gruplar sekmesinde oluşturulur.

## Değişkenler {#inventoryHostForm-variables}

İsteğe bağlı. Bu sunucunun değişkenleri; bir YAML veya JSON eşlemesi (mapping) olarak yazılır:

```yaml
ansible_host: 10.0.0.11
ansible_port: 2222
```

Sunucunun bir değişkeni, envanterin aynı adlı değişkenine göre önceliklidir. YAML çapaları
(anchor), takma adları (alias) ve birleştirme anahtarları (merge key) kabul edilmez.
