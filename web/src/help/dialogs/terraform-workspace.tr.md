---
form: src/components/TerraformInventoryForm.vue
---

# Yeni Terraform Workspace

Çalışma alanı, bir Terraform, OpenTofu veya Terragrunt şablonunun envanteridir: bir görevin `init`
sonrasında seçtiği çalışma alanını ve `init` komutunun özel modülleri indirirken kullandığı anahtarı
belirtir. Bir şablonda oluşturduğunuz çalışma alanı o şablona aittir ve şablonun
**Çalışma alanları** sekmesinde listelenir; Envanter sayfasında oluşturduğunuz çalışma alanı ise
siz onu bir şablona bağlayana kadar hiçbir şablona ait değildir. Paylaşılan bir çalışma alanı da
hiçbir şablona ait değildir, ancak ona aynı anda birden çok şablon bağlanabilir. Bunlardan
herhangi birini bir şablonun formunda seçmek de onu bağlar: Envanter sayfasındaki çalışma alanı o
şablonun çalışma alanı olur, paylaşılan çalışma alanına ise şablon bağlanır.
Bir şablonun görevleri, şablonun varsayılan çalışma alanında, yani **Varsayılan** düğmesi açık
olan çalışma alanında çalışır; başka bir çalışma alanını varsayılan yapmak için onun düğmesini
açın. Bir çalışma alanının adına tıkladığınızda, takma adlarını ve state geçmişini içeren sayfası
açılır. Bir çalışma alanını kalem düğmesiyle açtığınızda aynı iletişim kutusu o çalışma alanını
düzenler.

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
paylaşılan çalışma alanını birbirinden ayırt etmek için bir ad verin.

Siz bir ad yazana kadar alan **Workspace name** alanını izler. Bir şablona ait çalışma alanı için
varsayılan ad `TEMPLATE - NAME` biçimindedir, yani şablonun adı ve çalışma alanı adı; paylaşılan
bir çalışma alanı ve Envanter sayfasında oluşturulan bir çalışma alanı için ise yalnızca çalışma
alanı adıdır. Yazdığınız ad, çalışma alanı yeniden adlandırıldığında veya paylaşılan yapıldığında
yazdığınız gibi kalır. Varsayılan adı yeniden almak için alanı boş bırakın. Bir şablondaki liste,
o şablonun adıyla başlayan bir adı şablon adı olmadan gösterir.

## SSH key for private modules {#tfWorkspace-sshKeyId}

`init` komutunun özel Git depolarından SSH üzerinden modül indirmek için kullandığı anahtar. Bu
iletişim kutusunda alan zorunludur. Liste, Anahtar deposundaki **SSH anahtarı**,
**Kullanıcı adı ve parola** ve **Yok** türündeki anahtarları sunar.

Yalnızca bir **SSH anahtarı** etkilidir: Semaphore onu `init` süresince bir SSH ajanına yükler ve
Git onu `git::ssh://git@example.com/modules/vpc.git` gibi modül kaynakları için kullanır.
**Kullanıcı adı ve parola** türündeki bir anahtar Git'e hiçbir kimlik bilgisi aktarmaz. Modüller
anahtar gerektirmiyorsa **Yok** türünde bir anahtar seçin.

## Shared {#tfWorkspace-shared}

Çalışma alanını paylaşılan yapar. Paylaşılan bir çalışma alanı hiçbir şablona ait değildir ve
projede aynı uygulama (Terraform veya OpenTofu) için oluşturulmuş birden çok şablon ona aynı anda
bağlanabilir: bir şablondaki **Attach existing workspace** ile, Envanter sayfasındaki bağlama
düğmesiyle veya çalışma alanını bir şablonun formunda seçerek.
Bu şablonların görevleri o zaman tek bir çalışma alanında çalışır ve Semaphore'un HTTP
backend'i ile tek bir state'i okuyup yazar. Bir şablonda paylaşılan yaptığınız çalışma alanı o
şablona bağlı kalır.

Paylaşım geri alınamaz: kutu işaretli kalır ve paylaşılan bir çalışma alanı bir daha asla tek bir
şablona ait olamaz. **Detach** onu yalnızca bu şablondan ayırır, diğer şablonlara bağlı kalır.
Bir şablon paylaşılan bir çalışma alanını silemez: onu Envanter sayfasında silin. Semaphore
state'i kilitlemez, bu yüzden iki şablonun görevlerini aynı paylaşılan çalışma alanında aynı anda
çalıştırmayın.

Tek bir şablonun çalışma alanı için kutuyu boş bırakın. **Detach** böyle bir çalışma alanını
paylaşılan yapmaz: çalışma alanı Envanter sayfasına geçer ve oradan onu başka bir şablona
bağlayabilirsiniz.
