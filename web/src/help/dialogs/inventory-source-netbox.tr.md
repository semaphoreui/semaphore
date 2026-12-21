---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# NetBox kaynağını düzenle

Bir kaynak, yönetilen bir envanterin ana makinelerini ve gruplarını NetBox'taki cihazlardan ve sanal makinelerden içe aktarır. NetBox, Sync'e her basıldığında okunur ve ana makineler ile gruplar onunla uyumlu tutulur.

## Ad {#inventorySourceForm-name}

Kaynağın adı; kaynağın kartında ve getirdiği sunucuların yanında gösterilir. Alan zorunludur.

## NetBox adresi {#inventorySourceNetbox-url}

NetBox adresi, örneğin `https://netbox.example.com`. Alan zorunludur.

## Jeton {#inventorySourceNetbox-key}

Anahtar deposundan Dize türünde bir anahtar. İçinde NetBox API jetonu bulunur, yalnızca okuyabilen bir jeton yeterlidir. Alan zorunludur.

## Ne alınacak {#inventorySourceNetbox-include}

Hangi kayıtlar okunur: cihazlar ve sanal makineler, yalnızca cihazlar veya yalnızca sanal makineler.

## Filtre {#inventorySourceNetbox-filterAdd}

Kayıtları seçen koşullar. Koşul bir parametre ve bir değerdir, NetBox'a yazıldığı gibi gider, örneğin `status` = `active`. NetBox'ın bildiği her parametre kullanılabilir, örneğin `has_primary_ip`, `tenant__n` veya `cf_env`. Tekrarlanan parametre değerlerinden herhangi birine uyan kayıtları alır, farklı parametreler seçimi birlikte daraltır. `tag` parametresi bir istisnadır: tekrarlandığında kayıt tüm etiketlere sahip olmalıdır. NetBox'ın tanımadığı bir parametre hatadır. Boş, tüm kayıtlar demektir.

## Şuna göre grupla {#inventorySourceNetbox-groupBy}

Grup oluşturan özellikler: `site`, `role`, `platform`, `tenant`, `tag` ve listedeki diğerleri ya da bir alanın yolu, örneğin `custom_fields.environment`. Grubun adı özellik ve değerden oluşur, örneğin `site_dc1`, `role_router` veya `environment_prod`. Boş, gruplanmamış ana makineler demektir.

## Sertifikayı doğrula {#inventorySourceNetbox-verifyCertificate}

NetBox sertifikasını doğrular. Semaphore sertifikaya güvenmiyorsa, sertifika yetkilisinin sertifikasını aşağıdaki alana yapıştırın ve doğrulamayı açık bırakın. Doğrulama olmadan ağdaki biri kendini NetBox olarak tanıtıp jetonu ele geçirebilir.

## CA sertifikası {#inventorySourceNetbox-caCert}

NetBox sertifikasını veren sertifika yetkilisinin kök sertifikası, PEM biçiminde. Semaphore sunucusu ona henüz güvenmiyorsa gerekir. Boş bırakmak sistem sertifikaları anlamına gelir.

## Bağlantı adresi {#inventorySourceNetbox-address}

Bir ana makinenin hangi adresi `ansible_host` olur: birincil adres veya bant dışı adres. Bant dışı adresi olmayan ana makine birincil adresi alır.

## Sunucu adı {#inventorySourceNetbox-hostName}

Ana makinenin adı. Varsayılan olarak kaydın adıdır. Aynı ada sahip kayıtların hepsi atlanır ve ad kaynağın kartında gösterilir. Addaki boşluk, virgül, köşeli parantez ve iki nokta `_` olur.

## Alan yolu {#inventorySourceNetbox-hostNameField}

Adın bulunduğu kayıt alanının yolu, örneğin `custom_fields.fqdn`. Alanı boş olan kayıt kaydın adını alır. Alan zorunludur.

## Platformu ansible_network_os içine yaz {#inventorySourceNetbox-networkOs}

`ansible_network_os` değerine ana makinenin platformunun kısa adını yazar. Varsayılan olarak kapalı.

## Yapılandırma bağlamını ekle {#inventorySourceNetbox-configContext}

Ana makinenin yapılandırma bağlamını `config_context` değişkenine ekler. Varsayılan olarak kapalı.

## Çoğul adlar {#inventorySourceNetbox-pluralNames}

Grupları ve değişkenleri çoğul adlandırır: gruplar `sites_dc1` ve `device_roles_router`, değişkenler liste olarak, `sites: [dc1]`. Varsayılan olarak kapalı, o zaman gruplar `site_dc1` ve `role_router`, değişkenler `site: dc1` olur.

## Önek olmadan grup adları {#inventorySourceNetbox-rawGroupNames}

Grubu yalnızca değerle adlandırır: `role_router` yerine `router`. Farklı özelliklerin aynı adlı grupları tek grup olur. Varsayılan olarak kapalı.

## Özel değişkenler {#inventorySourceNetbox-variableAdd}

Kaydın bir alanının değeriyle bir değişken ekler. Adı, örneğin `bgp_asn`, ve yolu, örneğin `custom_fields.asn`, verin. Değer dize, sayı, liste veya nesne olabilir.

## Bağlantıyı denetle {#inventorySourceForm-check}

NetBox'ı ekrandaki ayarlarla okur ve hiçbir şey kaydetmez. Bir eşitlemenin kaç ana makine ve grup getireceğini, ilk adları ve envanterde zaten bulunan ana makinelere ne olacağını gösterir. NetBox reddederse nedenini gösterir.

## Zamanlamaya göre eşitle {#inventorySourceForm-syncEnabled}

Kaynak, Sync'e basılmadan eşitlenir. Zamanlamayı duraklatmak için kapatın, aralık korunur.

## Aralık {#inventorySourceForm-syncInterval}

Bir eşitlemenin bitişi ile sonraki arasındaki dakika sayısı, 1 ile 525600 arasında. Elle yapılan eşitleme aralığı yeniden başlatır. Başarısız eşitleme aralıktan sonra yeniden denenir.
