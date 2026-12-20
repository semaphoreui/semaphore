---
form: src/components/TerraformInventoryForm.vue
---

# Yeni Terraform Workspace

Çalışma alanı, bir Terraform, OpenTofu veya Terragrunt şablonunun envanteridir: bir görevin `init`
sonrasında seçtiği çalışma alanını ve `init` komutunun özel modülleri indirirken kullandığı anahtarı
belirtir. Bir çalışma alanı tek bir şablona değil, projeye aittir: Envanter sayfasında listelenir
ve aynı uygulama (Terraform veya OpenTofu) için oluşturulmuş birden çok şablon ona aynı anda
bağlanabilir. Bir şablonda oluşturduğunuz çalışma alanı o şablona bağlanır ve şablonun
**Çalışma alanları** sekmesinde listelenir; Envanter sayfasında oluşturduğunuz çalışma alanı ise
siz onu bir şablona bağlayana kadar hiçbir şablona bağlı değildir. Bir çalışma alanını bir
şablonun formunda seçmek de onu bağlar.
Bir şablonun görevleri, şablonun varsayılan çalışma alanında, yani **Varsayılan** düğmesi açık
olan çalışma alanında çalışır; başka bir çalışma alanını varsayılan yapmak için onun düğmesini
açın. Bir çalışma alanının adına tıkladığınızda, takma adlarını ve state geçmişini içeren sayfası
açılır. Bir çalışma alanını kalem düğmesiyle açtığınızda aynı iletişim kutusu o çalışma alanını
düzenler.

Aynı çalışma alanına bağlı şablonların görevleri o çalışma alanında çalışır ve Semaphore'un HTTP
backend'i ile tek bir state'i okuyup yazar. Semaphore state'i kilitlemez, bu yüzden iki şablonun
görevlerini aynı çalışma alanında aynı anda çalıştırmayın. **Detach** bir çalışma alanını yalnızca
tek bir şablondan ayırır, diğer şablonlara bağlı kalır; bir şablonun varsayılan çalışma alanı
ayrılamaz. Bir şablon bir çalışma alanını silemez: ona hiçbir şablon bağlı kalmadığında onu
Envanter sayfasında silin.

## Workspace name {#tfWorkspace-inventory}

Terraform çalışma alanının adı, örneğin `production`. Alan zorunludur.

Bir plandan önce Semaphore bu adla `workspace select -or-create=true` komutunu çalıştırır; böylece
çalışma alanı henüz yoksa oluşturulur. `workspace list` başarısız olursa (örneğin backend çalışma
alanlarını desteklemediği için) Semaphore seçimi atlar.

Bir çalışma alanını yeniden adlandırmak onu Terraform'da yeniden adlandırmaz: sonraki görev yeni
adı taşıyan bir çalışma alanını seçer veya oluşturur.

## Display name {#tfWorkspace-name}

Semaphore'un çalışma alanı için gösterdiği ad: Envanter sayfasında, bir şablonun çalışma alanları
listesinde, çalışma alanını bir şablona bağlarken ve bir görevin envanter listesinde. Terraform bu
adı hiç görmez. Aynı çalışma alanı adını taşıyan çalışma alanlarını, örneğin `default` adlı iki
çalışma alanını birbirinden ayırt etmek için bir ad verin.

Siz bir ad yazana kadar alan **Workspace name** alanını izler. Yazdığınız ad, çalışma alanı
yeniden adlandırıldığında yazdığınız gibi kalır. Varsayılan adı, yani çalışma alanı adını yeniden
almak için alanı boş bırakın. Bir şablondaki liste, `TEMPLATE - NAME` örneğindeki gibi o şablonun
adıyla başlayan bir adı şablon adı olmadan gösterir.

## SSH key for private modules {#tfWorkspace-sshKeyId}

`init` komutunun özel Git depolarından SSH üzerinden modül indirmek için kullandığı anahtar. Bu
iletişim kutusunda alan zorunludur. Liste, Anahtar deposundaki **SSH anahtarı**,
**Kullanıcı adı ve parola** ve **Yok** türündeki anahtarları sunar.

Yalnızca bir **SSH anahtarı** etkilidir: Semaphore onu `init` süresince bir SSH ajanına yükler ve
Git onu `git::ssh://git@example.com/modules/vpc.git` gibi modül kaynakları için kullanır.
**Kullanıcı adı ve parola** türündeki bir anahtar Git'e hiçbir kimlik bilgisi aktarmaz. Modüller
anahtar gerektirmiyorsa **Yok** türünde bir anahtar seçin.
