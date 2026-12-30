---
form: src/components/TerraformAliasForm.vue
---

# Düzenle Key

Takma ad, Semaphore'un bu çalışma alanı için sunduğu HTTP backend'inin bir adresidir: bu adrese
yönlendirilen Terraform veya OpenTofu, çalışma alanının Semaphore'daki state'ini okur, yazar,
kilitler ve kilidini açar. Semaphore adresi, siz takma adı oluşturduğunuzda üretir; bu iletişim
kutusunda yalnızca adresi koruyan anahtarı seçersiniz. Takma adlar bir Semaphore PRO özelliğidir.

## Auth key {#tfAlias-authKeyId}

Takma adı koruyan anahtar. Liste yalnızca projenin Anahtar deposundaki **Kullanıcı adı ve parola**
türündeki anahtarları sunar; liste boşsa önce orada bir anahtar oluşturun.

Takma adın bir istemcisi bu anahtarın kullanıcı adını ve parolasını gönderir. Kaydettikten sonra
adresi takma adlar listesinden kopyalayın ve anahtarın kullanıcı adı ve parolasıyla birlikte
yapılandırmanızdaki `http` backend'ine girin:

```hcl
terraform {
  backend "http" {
    address        = "ALIAS_URL"
    lock_address   = "ALIAS_URL"
    unlock_address = "ALIAS_URL"
    username       = "LOGIN"
    password       = "PASSWORD"
  }
}
```

Adres, `http` backend'inin varsayılan yöntemlerine yanıt verir; böylece tek bir adres state'e,
kilitlemeye ve kilit açmaya hizmet eder. Mevcut bir takma ad için başka bir anahtar seçmek adresini
korur: istemcilerin bundan sonra yeni anahtarın kullanıcı adına ve parolasına ihtiyacı olur.
