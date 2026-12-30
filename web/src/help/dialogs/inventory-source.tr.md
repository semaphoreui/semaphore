---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceGitFields.vue
---

# Kaynağı düzenle

Bir kaynak, yönetilen bir envanterin sunucularını ve gruplarını bir Git deposundaki bir dosyadan
içe aktarır. Dosya, Eşitle düğmesine her basıldığında okunur ve dosyanın tanımladığı sunucular ve
gruplar dosyayla uyumlu tutulur. Semaphore sunucusunda Ansible bulunmalı ve sunucunun depoya
erişimi olmalıdır.

## Ad {#inventorySourceForm-name}

Kaynağın adı; kaynağın kartında ve getirdiği sunucuların yanında gösterilir. Alan zorunludur.

## Depo {#inventorySourceForm-repository}

Dosyanın okunduğu, projeye ait depo. Alan zorunludur. Deponun dalı kullanılır.

## Yol {#inventorySourceForm-path}

Depodaki bir envanter dosyasının (örneğin `inventory/prod.yml`) ya da envanter dosyalarını içeren
bir dizinin yolu. Alan zorunludur.

Dosyalar statik YAML veya INI olarak okunur; betikler ve eklenti yapılandırma dosyaları reddedilir.
Bir dizinde, Ansible'ın atlamadığı her dosya geçerli bir envanter olmalıdır; aksi halde eşitleme
başarısız olur ve hiçbir şey değişmez. Ansible bir dizinde `.cfg`, `.md` ve `.txt` gibi bazı
uzantıları atlar. Depo dışına çıkan bir bağlantı içeren bir depo reddedilir.

## Zamanlamaya göre eşitle {#inventorySourceForm-syncEnabled}

Kaynak, Sync'e basılmadan eşitlenir. Zamanlamayı duraklatmak için kapatın, aralık korunur.

## Aralık {#inventorySourceForm-syncInterval}

Bir eşitlemenin bitişi ile sonraki arasındaki dakika sayısı, 1 ile 525600 arasında. Elle yapılan eşitleme aralığı yeniden başlatır. Başarısız eşitleme aralıktan sonra yeniden denenir.
