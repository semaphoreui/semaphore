---
form: src/components/InventoryGroupForm.vue
---

# Grubu düzenle

Yönetilen bir envanterdeki bir sunucu grubu. Bir playbook, grubun adıyla sunucuların bir bölümünde
çalışır ve grubun bir değişkeni, grubun tüm sunucuları için bir kez ayarlanır. Sunucular bir gruba
Sunucular sekmesinde, sunucu iletişim kutusunda veya seçim eylemleriyle eklenir.

Bir envanter kaynağından içe aktarılan bir grup o kaynak tarafından yönetilir. Tüm alanları salt
okunurdur ve her eşitlemede güncellenir.

## Ad {#inventoryGroupForm-name}

Ansible'ın grubu tanıdığı ad; örneğin bir playbook'taki `hosts: web` ifadesinde. Alan zorunludur.
Bir ad kendi envanterinde benzersizdir ve büyük/küçük harf fark eder: `web` ve `Web` iki ayrı
gruptur. Ad boşluk, virgül, köşeli parantez veya iki nokta içeremez, en fazla 250 karakter
uzunluğunda olabilir ve `all` ya da `ungrouped` olamaz. Ansible, `web-eu` gibi harf, rakam ve alt
çizgi dışında karakterler içeren adlar için uyarı verir, ancak ad yine de çalışır. `*`, `?`, `!`,
`&`, `~` ve `@` karakterlerine de izin verilmez, çünkü Ansible bunları bir desen olarak okur.

## Açıklama {#inventoryGroupForm-description}

İsteğe bağlı. Gruplar listesinde gösterilen, insanlar için bir not. Ansible'a aktarılmaz.

## Alt gruplar {#inventoryGroupForm-children}

İsteğe bağlı. Bu grubun içindeki gruplar. Bir alt grubun sunucuları bu gruba da aittir. Bir grup
kendi atası olamaz.

## Değişkenler {#inventoryGroupForm-variables}

İsteğe bağlı. Bu grubun değişkenleri; bir YAML veya JSON eşlemesi (mapping) olarak yazılır:

```yaml
http_port: 8080
ntp_server: ntp.example.com
```

Grubun her sunucusu bu değişkenleri alır. Bir sunucunun değişkeni grubun aynı adlı değişkenine
göre, grubun değişkeni de envanterin değişkenine göre önceliklidir. YAML çapaları (anchor), takma
adları (alias) ve birleştirme anahtarları (merge key) kabul edilmez.
