---
form: src/components/HostConfigForm.vue
---

# Eşlemeyi düzenle

Bir eşleme, bir SSH sunucusu veya bir Git URL'si için Anahtar deposundaki hangi kimlik bilgisinin
kullanılacağını Semaphore'a söyler. Bir depo tek bir anahtar taşır, ancak bir görev başka
sunuculara da erişebilir: alt modüller, `requirements.yml` dosyasındaki roller ve koleksiyonlar,
Terraform modülleri, envanter depoları. Projenin eşlemeleri, görevlerinin tüm Git ve SSH
bağlantılarına ve Semaphore'un proje için çalıştırdığı Git komutlarına (örneğin bir deponun yeni
commit'ler için kontrol edilmesine) uygulanır. Deponuzdaki hiçbir dosya değişmez.

## Tür {#hostConfigForm-type}

Eşlemenin neyle eşleştiği:

- **Sunucu**: bir SSH sunucu adı. Bir görevin o sunucuya yaptığı her SSH bağlantısı eşlemenin
  anahtarını kullanır: SSH üzerinden Git ve bu adı taşıyan bir envanter sunucusuna bağlanan
  Ansible. Aynı sunucu için eşleme, Semaphore sunucusunun SSH yapılandırmasından önceliklidir.
- **URL**: bir Git URL'si veya bir URL'nin başlangıcı. Git, o URL'nin altındaki her depoya
  eşlemenin kimlik bilgisiyle bağlanır.

**Sunucu** türüne geçildiğinde, bir sunucu eşlemesinin kullanamayacağı bir **Kimlik bilgisi**
temizlenir.

## Sunucu veya URL {#hostConfigForm-host}

Alan zorunludur. Her sunucu veya URL için her türden yalnızca bir eşleme olabilir.

**Sunucu** için: sunucu adı, tam olarak Git'in veya Ansible'ın bağlandığı haliyle, örneğin
`github.com` veya `10.0.0.21`. Yalnızca harfler, rakamlar, noktalar, kısa çizgiler ve alt
çizgiler: kullanıcı, bağlantı noktası veya joker karakter olamaz.

**URL** için: `https://` veya `http://` ile başlayan, içinde kullanıcı adı, boşluk, tırnak işareti
veya `=` bulunmayan bir adres. Tam bir depo ya da bir depo grubunu kapsamak için `/` ile biten bir
önek girin:

```
https://github.com/acme/
https://github.com/acme/infra.git
```

Birden fazla eşleme eşleştiğinde en uzun olanı kazanır: yukarıdaki depo eşlemesi, o tek depo için
`acme` eşlemesini geçersiz kılar.

SSH anahtarıyla bir URL eşlemesi, URL hangi bağlantı noktasını belirtirse belirtsin, Git'in URL'deki
sunucuya `22` numaralı bağlantı noktasından SSH üzerinden bağlanmasını sağlar.

## Kimlik bilgisi {#hostConfigForm-sshKeyId}

Eşlemenin eşleştiği bağlantılar için kullanılan, Anahtar deposundaki anahtar. Alan zorunludur.

- **Sunucu** yalnızca bir **SSH anahtarı** kabul eder. Anahtarın bir kullanıcı adı varsa SSH o
  kullanıcı olarak bağlanır.
- **URL** bir **SSH anahtarı** veya bir **Kullanıcı adı ve parola** kabul eder. Bir SSH anahtarı
  kendi kullanıcı adıyla, kullanıcı adı yoksa `git` olarak bağlanır. Kullanıcı adı ve parola
  yalnızca bir `https://` URL'siyle çalışır; bir token için token'ı parolaya girin ve kullanıcı
  adını boş bırakın.

Kullanıcı adı ve parola Git'e komut satırı yerine ortam üzerinden ulaşır ve görev günlüğü yalnızca
özgün URL'yi gösterir.
