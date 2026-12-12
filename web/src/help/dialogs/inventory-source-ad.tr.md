---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Active Directory kaynağını düzenle

Bir kaynak, yönetilen bir envanterin ana makinelerini ve gruplarını bir Active Directory etki alanının bilgisayar hesaplarından içe aktarır. Etki alanı Sync'e her basıldığında okunur ve ana makineler ile gruplar onunla uyumlu tutulur.

## Ad {#inventorySourceForm-name}

Kaynağın adı; kaynağın kartında ve getirdiği sunucuların yanında gösterilir. Alan zorunludur.

## Etki alanı denetleyicileri {#inventorySourceAd-servers}

Etki alanı denetleyicilerinin tam DNS adları, örneğin `dc01.corp.example.com`. Her addan sonra Enter'a basın. Ad, denetleyicinin sertifikasındaki adlardan biri olmalıdır, bu yüzden etki alanı adı veya IP adresi genellikle çalışmaz. Bir bağlantı noktası eklenebilir: `dc01.corp.example.com:636`. Birden çok denetleyici verilen sırayla denenir, öncekinden yanıt gelmezse sonrakine geçilir. Alan zorunludur.

## Hesap {#inventorySourceAd-key}

Anahtar deposundaki Kullanıcı adı ve parola türünde bir anahtar. Bilgisayar hesaplarını okuyabilen sıradan bir etki alanı hesabını içerir. Kullanıcı adı etki alanını içermelidir: `svc@corp.example.com` veya `CORP\svc`. Alan zorunludur.

## Klasörler {#inventorySourceAd-searchBases}

Okunacak kuruluş birimlerinin ayırt edici adları, örneğin `OU=Servers,DC=corp,DC=example,DC=com`. İç klasörlerdeki bilgisayarlar da okunur. Her klasör bir grup olur, iç klasörler ise yola göre adlandırılmış alt gruplar olur, örneğin `servers_web`. Boş bırakmak tüm etki alanı demektir.

## Windows sunucularına bağlantı {#inventorySourceAd-windowsConnection}

Windows ana makinelerinin hangi bağlantı değişkenlerini alacağı. WinRM (5985) `ansible_connection: winrm`, 5985 numaralı bağlantı noktasını ve NTLM'yi ayarlar. SSH, `cmd` kabuğuyla `ansible_connection: ssh` ayarlar. Ayarlama hiçbir şey yazmaz, değişkenleri bir grupta veya ana makinede kendiniz ayarlayın. Windows olmayan ana makineler hiçbirini almaz. Sunucular için kullanıcı adı ve parola, envanterin “Kullanıcı kimlik bilgileri” alanından alınır.

## Şifreleme {#inventorySourceAd-encryption}

LDAPS 636 numaralı bağlantı noktasına bağlanır. StartTLS 389 numaralı bağlantı noktasına bağlanır ve ardından şifrelemeyi açar. 636 numaralı bağlantı noktası kapalıysa StartTLS kullanın. Şifrelemesiz bağlantı mümkün değildir.

## CA sertifikası {#inventorySourceAd-caCert}

Etki alanının sertifika yetkilisinin kök sertifikası, PEM biçiminde. Semaphore sunucusu ona henüz güvenmiyorsa gerekir. Boş bırakmak sistem sertifikaları anlamına gelir. Etki alanındaki bir makinede `certutil -ca.cert root.cer` onu kaydeder. Ardından `certutil -encode root.cer root.pem` onu PEM biçimine çevirir.

## Devre dışı bilgisayarları dahil et {#inventorySourceAd-includeDisabled}

Dizinde devre dışı olan bilgisayar hesaplarını da içe aktarır. Varsayılan olarak kapalıdır.

## Filtre {#inventorySourceAd-filter}

Kayıtları seçen bir LDAP filtresi. Varsayılan `(objectCategory=computer)` değeridir. Yalnızca sunucuları almak için `(&(objectCategory=computer)(operatingSystem=*Server*))` kullanın.

## Ana makine adı özniteliği {#inventorySourceAd-hostNameAttribute}

Ana makine adının alındığı dizin alanı. Varsayılan `dNSHostName` değeridir. Değeri boş olan kayıt atlanır.

## Ek öznitelikler {#inventorySourceAd-extraAttributes}

Ana makine değişkenlerine `ad_<ad>` olarak kopyalanacak ek dizin alanları. Örneğin `description`, `ad_description` olur.

## Bağlantıyı denetle {#inventorySourceForm-check}

Dizini ekrandaki ayarlarla okur ve hiçbir şey kaydetmez. Bir eşitlemenin kaç ana makine ve grup getireceğini, ilk adları ve envanterde zaten bulunan ana makinelere ne olacağını gösterir. Dizin reddederse nedenini gösterir.

## Zamanlamaya göre eşitle {#inventorySourceForm-syncEnabled}

Kaynak, Sync'e basılmadan eşitlenir. Zamanlamayı duraklatmak için kapatın, aralık korunur.

## Aralık {#inventorySourceForm-syncInterval}

Bir eşitlemenin bitişi ile sonraki arasındaki dakika sayısı, 1 ile 525600 arasında. Elle yapılan eşitleme aralığı yeniden başlatır. Başarısız eşitleme aralıktan sonra yeniden denenir. Kullanıcı adı veya parola reddedilirse zamanlama durur. Hesabı düzeltin ve eşitlemeyi elle başlatın.
