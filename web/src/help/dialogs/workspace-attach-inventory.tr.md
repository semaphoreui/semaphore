---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Projede zaten var olan bir çalışma alanını bu şablona bağlar; böylece çalışma alanı, durumu
(state) ve takma adlarıyla birlikte şablonun çalışma alanları arasında görünür. Paylaşılmayan bir
çalışma alanı aynı anda tek bir şablona aittir: bağlandıktan sonra Envanter sayfasından çıkar.
Paylaşılan bir çalışma alanı aynı anda birkaç şablona bağlanabilir: diğer şablonlarda ve Envanter
sayfasında kalmaya devam eder. Bağlamak, çalışma alanını varsayılan çalışma alanı yapmaz: siz
bağladığınız çalışma alanının **Varsayılan** düğmesini açana kadar görevler varsayılan çalışma
alanında çalışmaya devam eder.

## Workspace {#workspaceSelect-inventoryId}

Bağlanacak çalışma alanı. Alan zorunludur. Liste, projenin bu şablonun uygulaması (Terraform,
OpenTofu veya Terragrunt) için oluşturulmuş ve hiçbir şablona ait olmayan çalışma alanlarını
gösterir: Envanter sayfasında oluşturulanlar veya **Detach** ile şablonundan ayrılanlar ve henüz
bu şablona bağlanmamış paylaşılan çalışma alanları. Başka bir şablona ait olan bir çalışma alanı
listede yer almaz: önce şablonunda **Detach** düğmesine basın ya da onun iletişim kutusunda
**Shared** kutusunu işaretleyin.

Çalışma alanı adını, anahtarını ve durumunu korur. **Detach** onu bu şablondan yeniden ayırır:
paylaşılan bir çalışma alanı diğer şablonlarda kalır, bunun dışındakiler ise Envanter sayfasına
geri döner.
