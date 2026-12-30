---
form: src/components/AppForm.vue
---

# Edit App

Uygulama, Semaphore'un görevleri çalıştırırken kullandığı bir araçtır: Ansible, Terraform,
OpenTofu, Terragrunt, Bash, Python, PowerShell veya kendi komutunuz. Her görev şablonu tek bir
uygulama için oluşturulur; bu iletişim kutusu sunucunun uygulamayı nasıl başlattığını ve
uygulamanın arayüzde nasıl gösterildiğini ayarlar.

Ayarlar veritabanında saklanır ve onları kaydeden sunucuda hemen geçerli olur; kümenin diğer
düğümleri ayarları yeniden başladıklarında okur. Boşalttığınız bir alan, sunucu yeniden başlayana
kadar eski değerini korur.

## ID {#appForm-id}

Zorunludur. Uygulamanın altında saklandığı anahtar; bir görev şablonu uygulamasına bu anahtarla
başvurur. Yerleşik uygulamalar şunlardır: `ansible`, `terraform`, `tofu`, `terragrunt`, `pulumi`,
`bash`, `python` ve `powershell`. Başka herhangi bir ID kendi uygulamanızı ekler: Semaphore onu
bir betik gibi, **Path** alanında belirtilen komutla veya **Path** boşsa ID ile aynı adı taşıyan
komutla çalıştırır.

Nokta içermeyen bir ID kullanın. Var olan bir uygulamanın ID'sini değiştirmek onu yeniden
adlandırmaz: ayarlar yeni ID altında yeni bir uygulama olarak kaydedilir ve eski uygulama kalır.

## Icon {#appForm-icon}

İsteğe bağlıdır. Material Design Icons setindeki bir simgenin `mdi-` öneki olmadan adı, örneğin
`language-python`. Uygulamanın yerleşik simgesini korumak için boş bırakın; bu durumda kendi
uygulamanız bir soru işareti gösterir.

## Ad {#appForm-title}

İsteğe bağlıdır. Uygulamanın uygulama listesindeki ve **Yeni şablon** menüsündeki adı.
`Ansible Playbook` gibi yerleşik adı korumak için boş bırakın; bu durumda kendi uygulamanızın
adı olmaz, bu yüzden ona bir ad verin.

## Path {#appForm-path}

İsteğe bağlıdır. Semaphore'un varsayılan komut yerine çalıştırdığı komut: ya sunucunun `PATH`
değişkeninde aranan bir ad ya da tam bir yol, örneğin `/usr/local/bin/terraform-1.9`.
Varsayılanlar `terraform`, `tofu`, `terragrunt`, `bash`, `python3` ve `powershell` komutlarıdır;
kendi uygulamanız ID'siyle aynı adı taşıyan komutu çalıştırır.

Ansible bu alanı yok sayar: Semaphore her zaman `ansible-playbook` ve `ansible-galaxy`
komutlarını çalıştırır.

## Priority {#appForm-priority}

Uygulamanın uygulama listesindeki ve **Yeni şablon** menüsündeki yeri: sayısı daha büyük olan
uygulama önce gelir. Yerleşik uygulamalar Ansible için 1000'den başlayıp Python için 500'e kadar
iner. Önceliği `0` veya daha düşük olan yerleşik bir uygulama, sunucu başladığında yerleşik
önceliğini geri alır.

## Args {#appForm-args}

İsteğe bağlıdır. Komut satırında komutun hemen ardından gelen argümanlar; her çipte bir argüman.
Argüman eklemek için **+** düğmesine, değiştirmek için bir çipe tıklayın; sıralarını değiştirmek
için çipleri sürükleyin.

- Terraform, OpenTofu ve Terragrunt: argümanlar, Semaphore'un her komuta eklediği `init` ve
  `apply` gibi argümanlardan önce gelir.
- Betik uygulamaları: argümanlar şablonun betiğinden önce gelir ve varsayılan argümanların yerini
  alır: PowerShell varsayılan olarak `-File` ile çalışır; bu yüzden `-File` argümanını listenizin
  sonuna koyun.
- Ansible bu alanı yok sayar.

## Active {#appForm-active}

Etkin bir uygulama **Yeni şablon** menüsünde sunulur. Uygulamayı bu menüde gizlemek için kutunun
işaretini kaldırın: bu uygulamayla daha önce oluşturulmuş şablonlar uygulamalarını korur ve
çalışmaya devam eder.

Yeni bir uygulama için kutu işaretsizdir: uygulamayı kullanılabilir yapmak için işaretleyin.
