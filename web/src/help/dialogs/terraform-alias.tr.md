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

Kaydettikten sonra takma adlar listesindeki adresi aşağıdaki örnekte gösterildiği gibi `http`
backend’ine girin. Terraform veya OpenTofu sürecinin ortamında `TF_HTTP_USERNAME` değişkenine
bu anahtarın kullanıcı adını, `TF_HTTP_PASSWORD` değişkenine de parolasını atayın.

```hcl
terraform {
  backend "http" {
    address        = "ALIAS_URL"
    lock_address   = "ALIAS_URL"
    unlock_address = "ALIAS_URL"
  }
}
```

Adres, `http` backend'inin varsayılan yöntemlerine yanıt verir; böylece tek bir adres state'e,
kilitlemeye ve kilit açmaya hizmet eder. Mevcut bir takma ad için başka bir anahtar seçmek adresini
korur: istemcilerin bundan sonra yeni anahtarın kullanıcı adına ve parolasına ihtiyacı olur.
