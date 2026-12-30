---
form: src/components/KeyForm.vue
---

# Düzenle Key

Anahtar deposundaki bir anahtar, projenin göstermeden kullandığı bir kimlik bilgisini tutar:
Ansible'ın sunuculara oturum açarken kullandığı SSH anahtarı veya parola, bir Git deposunun
kimlik bilgileri, bir Ansible Vault'un parolası, bir entegrasyonun gizli değeri. Envanterler,
depolar, görev şablonları ve entegrasyonlar bir anahtara adıyla başvurur. Kaydedildikten sonra
gizli değer tarayıcıya hiçbir zaman geri gönderilmez.

## Anahtar adı {#key-name}

Anahtarın Anahtar deposunda ve envanterlerin, depoların, görev şablonlarının ve entegrasyonların
anahtar seçicilerinde listelendiği ad. Alan zorunludur. Anahtarın neyi açtığını anlatan bir ad
seçin, örneğin `Deploy key of the web servers`.

## Kaynak {#key-source}

Anahtarın gizli değerinin nerede tutulduğu. Sekmeler:

- **Local**: gizli değer bu iletişim kutusuna yazılır ve Semaphore'un veritabanında saklanır;
  yönetici erişim anahtarları için bir şifreleme anahtarı ayarladıysa şifrelenir. Varsayılan
  budur.
- **Storage**: gizli değer, projenin aşağıdaki **Storage** alanında seçilen harici bir gizli bilgi
  deposunda tutulur. Bu sekme yalnızca Pro sürümünde bulunur. Depoların kendisi Anahtar deposunun
  **Storages** sekmesinde kurulur.
- **Env**: gizli değer, Semaphore sunucu sürecinin bir ortam değişkeninden okunur. Değişkenin
  adını sekmelerin altındaki alana yazın.
- **File**: gizli değer, Semaphore sunucusundaki bir dosyadan okunur. Dosyanın mutlak yolunu
  sekmelerin altındaki alana yazın. Dosya, sunucunun gizli bilgi dizininde olmalıdır (sunucu
  yapılandırmasında `dirs.secrets`, varsayılan olarak `/tmp/semaphore`); bu dizinin dışındaki ya
  da içinde `..` bulunan bir yol, anahtar kullanıldığında hata verir. Dosyanın sonundaki satır
  sonu atılır.

**Env** ve **File** ile Semaphore gizli değeri hiçbir zaman yazmaz: bir görev anahtarı her
kullandığında değeri okur; bu yüzden gizli değeri bulunduğu yerde değiştirirsiniz. Değer,
anahtarın **Tür** alanına uygun olmalıdır. **Metin** türündeki bir anahtar değeri olduğu gibi
alır. **SSH anahtarı** veya **Kullanıcı adı ve parola** türündeki bir anahtar, o türün alanlarını
içeren bir JSON bekler, örneğin:

```json
{"login": "deploy", "password": "s3cret"}
```

```json
{"login": "deploy", "passphrase": "", "private_key": "-----BEGIN OPENSSH PRIVATE KEY-----\n..."}
```

Bir anahtarı düzenlerken sekmeler, **Üzerine yaz** işaretlenene kadar kilitlidir. Bir gizli bilgi
deposundan eşitlenen bir anahtar kaynağını korur; adı ve türü değiştirilemez.

## Storage {#key-sourceStorageId}

**Storage** sekmesi seçildiğinde gösterilir.

Projenin gizli değeri tutan gizli bilgi deposu: Anahtar deposunun **Storages** sekmesinde
kurulduğu şekliyle HashiCorp Vault, OpenBao, Devolutions Server, AWS Secrets Manager veya Azure
Key Vault.

- Salt okunur olmayan bir depo, bu iletişim kutusuna yazdığınız gizli değeri alır: Semaphore
  kaydettiğinizde onu oraya yazar. Anahtarı silmek gizli değeri depodan da siler. Böyle bir depoda
  tutulan bir anahtar daha sonra başka bir depoya taşınamaz.
- Salt okunur bir depo yalnızca okunur. Bu durumda iletişim kutusu gizli değer için hiçbir alan
  göstermez ve Semaphore, bir görev anahtarı her kullandığında gizli değeri depodan okur.

## Source Key {#key-sourceStorageKey}

Bir **Storage** seçildiğinde gösterilir.

Gizli değerin o depodaki yeri, örneğin HashiCorp Vault'taki gizli değerin yolu.

## Tür {#key-type}

Anahtarın tuttuğu kimlik bilgisinin türü. Alan zorunludur ve altındaki alanlar türe göre değişir.

- **SSH anahtarı**: isteğe bağlı bir kullanıcı adı ve passphrase ile birlikte bir özel anahtar.
  Ansible sunuculara bununla bağlanır, Git de `ssh` URL'li bir depoyu bununla klonlar.
- **Kullanıcı adı ve parola**: bir kullanıcı adı ve bir parola. Ansible bunlarla sunuculara
  bağlanır veya başka bir kullanıcıya geçer (bir envanterin **Sudo kimlik bilgileri** alanı);
  Git bunlarla bir `https` deposunu klonlar; parola, bir görev şablonunun Ansible Vault'unu açar.
- **Metin**: kullanıcı adı olmayan tek bir gizli değer: bir token, bir API anahtarı, bir parola.
  Bunu bir entegrasyonun gizli değeri için kullanın. SSH anahtarı, sudo kimlik bilgisi, bir
  vault'un parolası veya bir deponun erişim anahtarı olamaz.
- **Yok**: kimlik bilgisi yok. Bunu oturum açma gerektirmeyen bir depo (herkese açık bir `https`
  deposu, bir `file` URL'si veya yerel bir yol) ve sunucuları kimlik bilgisi gerektirmeyen ya da
  bağlantıyı kendileri tanımlayan bir envanter için kullanın.

## Kullanıcı adı {#key-loginPasswordLogin}

Tür **Kullanıcı adı ve parola** olduğunda gösterilir. İsteğe bağlıdır.

Kimlik bilgisinin kullanıcı adı.

- Ansible sunuculara bu kullanıcı olarak bağlanır (`--user`); bir envanterin
  **Sudo kimlik bilgileri** olarak kullanıldığında, Ansible'ın geçtiği kullanıcıdır
  (`--become-user`). Alan boşsa Ansible, envanterin veya kendi yapılandırmasının belirttiği
  kullanıcıyı kullanır.
- Bir `https` deposu için Git bu kullanıcı ve parolayla oturum açar. Git sunucusunun tek başına
  kabul ettiği bir token için alanı boş bırakın: bu durumda parola kullanıcı adı olarak gönderilir.

## Parola {#key-loginPasswordPassword}

Tür **Kullanıcı adı ve parola** olduğunda gösterilir. Zorunludur.

Kimlik bilgisinin parolası. Semaphore, Ansible'ın parola istemlerini bununla yanıtlar: kullanıcı
kimlik bilgileri için SSH parolası (`--ask-pass`), sudo kimlik bilgileri için `become` parolası
(`--ask-become-pass`) ve bir Ansible Vault için vault parolası. Bir `https` deposu için bu, Git
sunucusunun parolası veya erişim token'ıdır.

## Değer {#key-stringValue}

Tür **Metin** olduğunda gösterilir. Zorunludur.

Gizli değerin kendisi, örneğin bir entegrasyonun aldığı istekleri karşılaştırarak denetlediği
token. Yazıldığı gibi saklanır.

## Kullanıcı adı {#key-sshLogin}

Tür **SSH anahtarı** olduğunda gösterilir. İsteğe bağlıdır.

Ansible'ın sunuculara bağlandığı kullanıcı (`--user`). Alan boşsa Ansible, envanterin veya kendi
yapılandırmasının belirttiği kullanıcıyı kullanır.

Bir Git deposu için kullanıcıyı bunun yerine depo URL'sine yazın, örneğin
`git@github.com:org/repo.git`.

## Passphrase {#key-sshPassphrase}

Tür **SSH anahtarı** olduğunda gösterilir. İsteğe bağlıdır.

Özel anahtarın şifrelendiği passphrase. Passphrase'i olmayan bir anahtar için alanı boş bırakın.
Yanlış bir passphrase, anahtarı kullanan her görevin anahtar yüklenirken başarısız olmasına yol
açar. Semaphore'un oluşturduğu bir anahtarın passphrase'i yoktur: bu durumda bu alandaki değer
atılır.

## Generate SSH Key {#key-generateSshKey}

Tür **SSH anahtarı** olduğunda gösterilir.

Semaphore kaydettiğinizde yeni bir anahtar çifti oluşturur: anahtarda kalan 2048 bitlik bir RSA
özel anahtarı ve kaydettikten sonra bir iletişim kutusunda bir kez, ardından anahtarı her
düzenlediğinizde **Public key** altında gösterilen açık anahtarı. Açık anahtarı sunuculardaki
`~/.ssh/authorized_keys` dosyasına veya Git deposuna dağıtım anahtarı (deploy key) olarak ekleyin.

Kutu işaretliyken özel anahtar alanı kilitlidir. Var olan bir anahtarda önce **Üzerine yaz**
kutusunu işaretleyin: eski anahtar çifti değiştirilir. Gizli değeri **Env**, **File** veya salt
okunur bir depodan okunan bir anahtar oluşturulamaz, çünkü Semaphore'un onu yazabileceği bir yer
yoktur.

## Özel anahtar {#key-sshPrivateKey}

Tür **SSH anahtarı** olduğunda gösterilir. **Generate SSH Key** işaretli değilse zorunludur.

OpenSSH veya PEM biçimindeki, `BEGIN` ve `END` satırları dahil özel anahtar. Semaphore bir görev
için onu kendine ait bir SSH agent'a yükler; Ansible ve Git bu agent'ı görev süresince kullanır.

## Public key {#key-publicKey}

Semaphore'un oluşturduğu bir SSH anahtarını düzenlerken, **Üzerine yaz** işaretli değilken
gösterilir.

Oluşturulan anahtar çiftinin açık yarısı. **Show** onu genişletir, kopyalama düğmesi panoya
kopyalar. Bunu sunuculardaki `~/.ssh/authorized_keys` dosyasına veya Git deposuna dağıtım
anahtarı (deploy key) olarak ekleyin.

Bu, Semaphore'un en son oluşturduğu çiftin açık anahtarıdır. Özel anahtarı **Üzerine yaz** ile
elle değiştirdikten sonra burada gösterilen anahtar artık onunla eşleşmez.

## Üzerine yaz {#key-overrideSecret}

Var olan bir anahtarı düzenlerken gösterilir.

Semaphore kaydedilmiş bir gizli değeri bir daha asla göstermez; bu yüzden gizli değerin alanları
boş ve kilitlidir. Gizli değeri değiştirmek için kutuyu işaretleyin: kaynak, tür ve gizli değerin
alanları açılır ve içlerindeki her şey yeniden kaydedilir; bu nedenle yalnızca değişen kısmı
değil, gizli değerin tamamını yeniden girin. Kutu işaretlenmezse kaydetmek yalnızca anahtarın
adını değiştirir.

Bir anahtarı kaydetmek, Semaphore sunucusunun bu anahtarı kullanan depolardan tuttuğu kopyaları
da kaldırır: sonraki görev onları yeniden klonlar.
