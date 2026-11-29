---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Projede zaten var olan bir çalışma alanını bu şablona bağlar; böylece çalışma alanı, durumu
(state) ve takma adlarıyla birlikte şablonun çalışma alanları arasında görünür. Bir çalışma alanı
aynı anda yalnızca bir şablona aittir. Bağlamak, çalışma alanını varsayılan çalışma alanı yapmaz:
siz **Make default** düğmesine basana kadar görevler varsayılan çalışma alanında çalışmaya devam
eder.

## Workspace {#workspaceSelect-inventoryId}

Bağlanacak çalışma alanı. Alan zorunludur. Liste, projenin bu şablonun uygulaması (Terraform,
OpenTofu veya Terragrunt) için oluşturulmuş ve hiçbir şablona bağlı olmayan çalışma alanlarını
gösterir; **Detach** ile şablonundan ayrılan bir çalışma alanı burada yeniden görünür.

Çalışma alanı adını, anahtarını ve durumunu korur. Sunucu, bu arada başka bir şablonun almış
olduğu bir çalışma alanını reddeder.
