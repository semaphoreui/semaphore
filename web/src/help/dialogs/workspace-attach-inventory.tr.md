---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Projede zaten var olan bir çalışma alanını bu şablona bağlar; böylece çalışma alanı, durumu
(state) ve takma adlarıyla birlikte şablonun çalışma alanları arasında görünür. Bir çalışma alanı
aynı anda birkaç şablona bağlanabilir: bağlı olduğu diğer şablonlarda ve Envanter
sayfasında kalmaya devam eder. Bağlamak, çalışma alanını varsayılan çalışma alanı yapmaz: siz
bağladığınız çalışma alanının **Varsayılan** düğmesini açana kadar görevler varsayılan çalışma
alanında çalışmaya devam eder.

## Workspace {#workspaceSelect-inventoryId}

Bağlanacak çalışma alanı. Alan zorunludur. Liste, projenin bu şablonun uygulaması (Terraform,
OpenTofu veya Terragrunt) için oluşturulmuş ve henüz bu şablona bağlanmamış çalışma alanlarını,
başka şablonlara bağlı olsunlar ya da olmasınlar, gösterir.

Çalışma alanı adını, anahtarını ve durumunu korur. **Detach** onu bu şablondan yeniden ayırır:
çalışma alanı diğer şablonlarda ve Envanter sayfasında kalır.
