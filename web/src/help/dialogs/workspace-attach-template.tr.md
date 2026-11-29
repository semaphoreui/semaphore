---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Bu çalışma alanını bir şablona bağlar; böylece çalışma alanı, durumu ve takma adlarıyla birlikte
şablonun çalışma alanları arasında görünür. Bir çalışma alanı aynı anda yalnızca bir şablona ait
olur: bağlandıktan sonra Envanter sayfasından ayrılır ve şablonda yönetilir. Bağlamak, onu
şablonun varsayılan çalışma alanı yapmaz: bunun için şablonu açın ve **Make default** düğmesine
basın.

## Template {#inventoryAttach-templateId}

Çalışma alanının bağlanacağı şablon. Alan zorunludur. Liste, projenin çalışma alanıyla aynı
uygulama (Terraform veya OpenTofu) için oluşturulmuş şablonlarını gösterir.

Çalışma alanı adını, anahtarını ve durumunu korur. Daha sonra başka bir şablona taşımak için bağlı
olduğu şablonda **Detach** düğmesine basın: çalışma alanı Envanter sayfasına geri döner. Bir
şablonun varsayılan çalışma alanının bağlantısı kaldırılamaz.
