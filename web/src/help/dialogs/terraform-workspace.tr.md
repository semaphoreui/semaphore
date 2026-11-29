---
form: src/components/TerraformInventoryForm.vue
---

# Yeni Terraform Workspace

Çalışma alanı, bir Terraform, OpenTofu veya Terragrunt şablonunun envanteridir: bir görevin `init`
sonrasında seçtiği çalışma alanını ve `init` komutunun özel modülleri indirirken kullandığı anahtarı
belirtir. Burada oluşturduğunuz çalışma alanı bu şablona bağlanır ve şablonun state'inin üstünde
listelenir. Şablonun görevleri, onay işaretiyle gösterilen varsayılan çalışma alanında çalışır;
**Make default** varsayılanı değiştirir. Bir çalışma alanını kalem düğmesiyle açtığınızda aynı
iletişim kutusu o çalışma alanını düzenler.

## Workspace name {#tfWorkspace-inventory}

Terraform çalışma alanının adı, örneğin `production`. Alan zorunludur.

Bir plandan önce Semaphore bu adla `workspace select -or-create=true` komutunu çalıştırır; böylece
çalışma alanı henüz yoksa oluşturulur. `workspace list` başarısız olursa (örneğin backend çalışma
alanlarını desteklemediği için) Semaphore seçimi atlar.

Semaphore çalışma alanını `TEMPLATE - NAME` biçiminde, yani şablonun adı ve bu adla saklar: bu tam
adı Envanter sayfasında ve çalışma alanını bir şablona bağlarken görürsünüz. Bir çalışma alanını
yeniden adlandırmak onu Terraform'da yeniden adlandırmaz: sonraki görev yeni adı taşıyan bir
çalışma alanını seçer veya oluşturur.

## SSH key for private modules {#tfWorkspace-sshKeyId}

`init` komutunun özel Git depolarından SSH üzerinden modül indirmek için kullandığı anahtar. Bu
iletişim kutusunda alan zorunludur. Liste, Anahtar deposundaki **SSH anahtarı**,
**Kullanıcı adı ve parola** ve **Yok** türündeki anahtarları sunar.

Yalnızca bir **SSH anahtarı** etkilidir: Semaphore onu `init` süresince bir SSH ajanına yükler ve
Git onu `git::ssh://git@example.com/modules/vpc.git` gibi modül kaynakları için kullanır.
**Kullanıcı adı ve parola** türündeki bir anahtar Git'e hiçbir kimlik bilgisi aktarmaz. Modüller
anahtar gerektirmiyorsa **Yok** türünde bir anahtar seçin.
