---
form: src/components/InventoryForm.vue
---

# Düzenle Ansible Inventory

Envanter, Ansible'a bir playbook'u hangi sunucular üzerinde çalıştıracağını söyler ve Semaphore'un
bu sunuculara bağlanmak için kullandığı kimlik bilgilerini tutar. Bir görev şablonu bir envantere
başvurur ve o şablonun her görevi bu envanter üzerinde çalışır. Envanterin biçimi
[Ansible envanter kılavuzunda](https://docs.ansible.com/ansible/latest/inventory_guide/intro_inventory.html)
açıklanmıştır.

## Ad {#inventoryForm-name}

Envanterin Envanter sayfasında ve bir görev şablonunun envanter seçicisinde listelendiği ad.
Sunucuları birbirinden ayırt etmeyi sağlayan bir ad seçin, örneğin `Production web servers`.

## Runner etiketi {#inventoryForm-runnerTag}

Bu envanteri kullanan görevler, bu etiketi taşıyan bir runner üzerinde çalışır. Görev şablonunda
ayarlanan bir runner etiketi, envanterin etiketine göre önceliklidir. Görevleri herhangi bir
runner'ın alabilmesi için alanı boş bırakın.

## Kullanıcı kimlik bilgileri {#inventoryForm-sshKeyId}

Ansible'ın sunucularda oturum açmak için kullandığı, Anahtar deposundaki anahtar. Alan zorunludur
ve üç tür anahtar kabul eder:

- **SSH anahtarı**: Ansible özel anahtarla ve anahtarda bir kullanıcı adı varsa o kullanıcı adıyla
  bağlanır.
- **Kullanıcı adı ve parola**: Ansible kullanıcı adı ve parolayla bağlanır.
- **Yok**: Semaphore hiçbir kimlik bilgisi aktarmaz. `localhost` gibi kimlik bilgisi gerektirmeyen
  sunucular için ya da bağlantının nasıl kurulacağını envanterin kendisi tanımladığında kullanın.

## Sudo kimlik bilgileri {#inventoryForm-becomeKeyId}

İsteğe bağlı. Anahtar deposundan **Kullanıcı adı ve parola** türünde bir anahtar; bir play
`become` ile yetkilerini yükselttiğinde kullanılır: anahtarın kullanıcı adı Ansible'ın geçtiği
kullanıcıdır, parolası da Ansible'ın parola istemine verdiği yanıttır.

Play'ler yetki yükseltmiyorsa ya da yukarıdaki kullanıcının bunun için parolaya ihtiyacı yoksa
alanı boş bırakın.

## Proxy {#inventoryForm-proxyId}

İsteğe bağlı. Ansible'ın envanterin hostlarına ulaşırken geçtiği proje proxy'si: görevin bu
hostlara yaptığı her SSH bağlantısı bu proxy'den ve onun gerektirdiği proxy'lerden geçer. Proxy
kendi **Erişim anahtarı** ile oturum açar, bu yüzden hostlar **Kullanıcı kimlik bilgileri**
alanındaki anahtarı kullanmaya devam eder.

## Tür {#inventoryForm-type}

Envanterin nereden geldiği:

- **Static**: envanter bu iletişim kutusuna INI biçiminde yazılır.
- **Static YAML**: envanter bu iletişim kutusuna YAML biçiminde yazılır. Bir envanter eklentisinin
  (inventory plugin) yapılandırması için de bunu kullanın.
- **File**: envanter, bir Git deposundaki bir dosyadır.
- **Managed**: sunucular ve değişkenleri kayıt olarak tutulur. Bunları düzenlemek için envanteri
  listeden açın.

Türün altındaki alanlar türe göre değişir.

## Envanter dosyasının yolu {#inventoryForm-inventoryPath}

Tür **File** olduğunda gösterilir.

Envanter dosyasının, deposunun kök dizinine göre yolu, örneğin `inventory/production.yml`. Depo,
Depo alanında seçilen depodur; bu alan boşsa envanteri kullanan görev şablonunun deposudur.

## Depo {#inventoryForm-repositoryId}

Tür **File** olduğunda gösterilir. İsteğe bağlı.

Envanter dosyasını barındıran depo. Semaphore her görevden önce deponun kendi kopyasını günceller.
Dosya playbook ile aynı depodaysa alanı boş bırakın: bu durumda yol, görev şablonunun deposunda
aranır.

## Envanter {#inventoryForm-inventoryCode}

Tür **Static** veya **Static YAML** olduğunda gösterilir.

Envanterin metni. Semaphore bunu saklar ve her görev için geçici bir dosyaya yazar. INI biçiminde
statik bir envanter:

```ini
[web]
10.0.0.11
10.0.0.12

[db]
10.0.0.21 ansible_port=2222
```

Aynı sunucular **Static YAML** olarak:

```yaml
web:
  hosts:
    10.0.0.11:
    10.0.0.12:
db:
  hosts:
    10.0.0.21:
      ansible_port: 2222
```
