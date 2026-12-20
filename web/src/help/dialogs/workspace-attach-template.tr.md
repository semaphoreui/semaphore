---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Bu çalışma alanını bir şablona bağlar; böylece çalışma alanı, durumu ve takma adlarıyla birlikte
şablonun çalışma alanları arasında görünür. Bir çalışma alanı aynı anda birkaç şablona
bağlanabilir ve neye bağlı olursa olsun Envanter sayfasında kalır. Bağlamak, onu şablonun
varsayılan çalışma alanı yapmaz: bunun için
şablonu açın ve çalışma alanının **Varsayılan** düğmesini açık konuma getirin.

## Template {#inventoryAttach-templateId}

Çalışma alanının bağlanacağı şablon. Alan zorunludur. Liste, projenin çalışma alanıyla aynı
uygulama (Terraform veya OpenTofu) için oluşturulmuş şablonlarını gösterir. Sunucu, çalışma
alanının zaten bağlı olduğu bir şablonu reddeder.

Çalışma alanı adını, anahtarını ve durumunu korur. Daha sonra bir şablondan çıkarmak için o
şablonda **Detach** düğmesine basın: çalışma alanı diğer şablonlarda ve Envanter sayfasında
kalır. Bir şablonun varsayılan çalışma alanının bağlantısı kaldırılamaz.
