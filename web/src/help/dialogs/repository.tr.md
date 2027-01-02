---
form: src/components/RepositoryForm.vue
---

# Düzenle Repository

Depo, bir görev şablonunun playbook'larının, Terraform kodunun veya betiklerinin geldiği yerdir:
bir Git deposu ya da görevleri çalıştıran makinedeki bir dizin. Semaphore her görevden önce Git
deposunu klonlar ya da daha önce klonladığı kopyayı günceller, dalı checkout eder ve görevi bu
kopyada çalıştırır.

## Ad {#repository-name}

Deponun Depolar sayfasında ve bir görev şablonunun ve bir envanterin depo seçicisinde listelendiği
ad. Alan zorunludur.

## URL veya yol {#repository-gitUrl}

Kodun bulunduğu yer. Alan zorunludur. Altındaki çipler yazdığınız adresin türünü gösterir; bir
çipe tıklamak adresi o türe göre yeniden yazar.

- **ssh**: `git@github.com:org/repo.git` veya `ssh://git@github.com/org/repo.git`. Git, adresteki
  kullanıcıyla ve **Erişim anahtarı** alanında seçilen **SSH anahtarı** ile oturum açar.
- **https** ve **http**: `https://github.com/org/repo.git`. Özel bir depo
  **Kullanıcı adı ve parola** türünde bir anahtar gerektirir; herkese açık bir depo için **Yok**
  yeterlidir. `http` kullanmaktan kaçının: kullanıcı adı ve parola bu durumda şifrelenmeden
  iletilir.
- **git**: `git://host/org/repo.git`; oturum açma içermeyen, salt okunur Git protokolü.
- **file**: `file:///srv/git/repo.git`; görevi çalıştıran makinenin diskinde bulunan ve uzak bir
  depo gibi klonlanan bir Git deposu.
- **mutlak yol**: `/srv/playbooks` veya `D:\playbooks` gibi mutlak bir yol. Semaphore bunu
  klonlamaz: görev doğrudan o dizinde çalışır; dizin, görevi çalıştıran makinede (Semaphore
  sunucusu veya bir runner) bulunmalıdır. Dal bu tür için geçerli değildir.

Adresi değiştirmek, Semaphore sunucusunun eski adresten klonladığı kopyaları kaldırır.

## Erişim anahtarı {#repository-sshKeyId}

Git'in depoda oturum açmak için kullandığı, Anahtar deposundaki anahtar. Alan zorunludur. Üç türde
anahtar sunar; hangisini seçeceğiniz URL'ye bağlıdır:

- `ssh` URL'si için **SSH anahtarı**. Semaphore özel anahtarı, klonlama veya güncelleme süresince
  bir SSH agent'ına yükler. Kullanıcı, URL'deki kullanıcıdır; örneğin
  `git@github.com:org/repo.git` adresindeki `git`.
- `https` URL'si için **Kullanıcı adı ve parola**: kullanıcı adı ve parola ya da Git sunucusunun
  erişim token'ı. Kullanıcı adı boş bırakılırsa parola tek başına, kullanıcı adı olarak gönderilir;
  bazı sunucular bir token'ı bu şekilde bekler. Aynı kimlik bilgileri, aynı sunucudaki roller ve
  koleksiyonlar için `ansible-galaxy` komutuna da verilir.
- Herkese açık bir depo, bir `git` veya `file` URL'si ya da mutlak bir yol için **Yok**.

URL'ye uymayan bir anahtar Git'e hiçbir kimlik bilgisi vermez ve bu durumda özel bir depo
klonlanamaz.

## Dal / Etiket {#repository-gitBranch}

Semaphore'un klonladığı ve güncel tuttuğu dal, örneğin `main`. Alan, mutlak yol dışında zorunludur;
mutlak yolda kilitlidir.

Bir görev şablonu kendi dalını belirtebilir ve bu dal buradakine göre önceliklidir; ayrıca bir
şablon, görevlerinin başlatılırken bir dal seçmesine izin verebilir. Etiket de kullanılabilir,
ancak bir etiket pull edilemez; bu yüzden Semaphore her görevden önce depoyu yeniden klonlar.

Alanı açtığınızda Semaphore sunucusu depoya bağlanır ve dallarını ve etiketlerini önerir. Adı elle
de yazabilirsiniz, örneğin depoya yalnızca bir runner erişebiliyorsa.

## Tüm şablonlar için tek çalışma kopyası {#repository-monorepo}

Varsayılan olarak kapalıdır: her görev şablonu deponun kendi kopyasını alır. Her şablon için ayrı
bir kopya tutulamayacak kadar büyük bir depoda, depoyu bir kez klonlayıp bu kopyayı onu kullanan
tüm şablonlar arasında paylaşmak için kutuyu işaretleyin.

Paylaşılan kopya bu deponun dalında kalır: onu kullanan şablonların kendilerine ait bir dalı olamaz
ve görevleri başka bir dal veya commit seçemez. Mutlak yol için kilitlidir.

## Bağlantıyı test et {#repository-testConnection}

Formdaki adres, dal veya etiket ve anahtarla depoya bağlanır ve çalışıp çalışmadığını gösterir.
Hiçbir şey kaydedilmez veya klonlanmaz; başarısız bir test kaydetmeyi engellemez.

Test, Semaphore sunucusunda çalışır. Başka bir makinedeki runner'ın ağ erişimi farklı olabilir.
`file` URL'si veya mutlak yol için düğme gösterilmez; bunlar yalnızca görevi çalıştıran makinede
bulunabilir.
