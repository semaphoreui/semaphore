---
form: src/components/ProxyForm.vue
---

# Düzenle Proxy

Proxy, projenin görevlerinin doğrudan bağlanamadıkları sunuculara ulaşmak için geçtiği bir
hosttur. Depoyu onun üzerinden almak için bir deponun, Ansible'ı hostlara onun üzerinden bağlamak
için bir envanterin **Proxy** alanında seçin.

## Ad {#proxyForm-name}

Zorunlu ve projede benzersiz. Depolar ve envanterler proxy'yi bu adla gösterir.

## Tür {#proxyForm-type}

- **SSH (jump host)**: Semaphore hosta SSH ile bağlanır ve sunucuya bağlantıyı oradan açar. Başka
  bir proxy gerektirebilen tek tür budur.
- **SOCKS5**, **HTTP**, **HTTPS**: bağlantıyı taşıyan bir proxy sunucusu. Git bunu bir `https`
  deposu için kendisi kullanır; SSH bağlantısını Semaphore bunun üzerinden geçirir, bu yüzden başka
  bir araç kurmak gerekmez.

## Host {#proxyForm-host}

Zorunlu. Bir host adı veya IP adresi; kullanıcı, port ya da şema olmadan. Host adı yalnızca harf,
rakam, nokta, tire ve alt çizgi içerebilir.

## Port {#proxyForm-port}

İsteğe bağlı, 1 ile 65535 arası. Boş bırakılırsa SSH jump host için `22` olur. Diğer türlerde portu
girin: port olmadan Git ve SSH bağlantıları farklı portlar varsayar.

## User {#proxyForm-user}

Yalnızca SSH: jump host üzerindeki kullanıcı adı. Boş bırakılırsa Semaphore'un çalıştığı kullanıcı
kullanılır. Harf, rakam, nokta, tire ve alt çizgi; tire ile başlayamaz. SOCKS5 veya HTTP proxy'si
kullanıcı adını bunun yerine **Erişim anahtarı** alanından alır.

## Erişim anahtarı {#proxyForm-sshKeyId}

İsteğe bağlı. Proxy'nin kendisine oturum açmak için kullanılan anahtar deposundaki anahtar;
genellikle arkasındaki sunucuların anahtarı değildir:

- SSH jump host için bir **SSH anahtarı**;
- SOCKS5, HTTP ve HTTPS için bir **Kullanıcı adı ve parola**. Parola ortam değişkeninde aktarılır,
  asla komut satırında değil.

## Requires Proxy {#proxyForm-requiresProxyId}

Yalnızca SSH, isteğe bağlı. Önce geçilmesi gereken, projedeki başka bir SSH proxy'si; yalnızca
başka bir jump host'tan ulaşılabilen bir jump host için. Bir zincir en fazla 5 proxy içerir ve
zincirde zaten bulunan bir proxy'ye geri dönemez.
