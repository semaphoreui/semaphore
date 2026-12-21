---
form: src/components/TemplateVaults.vue
---

# Vault

Bir vault, playbook deposunda Ansible Vault ile şifrelenmiş dosyaların ve değişkenlerin parolasını
Ansible'a verir. Şablonun her vault'u, `ansible-playbook` komutunun bir `--vault-id` seçeneği olur.
Vault, şablon iletişim kutusunu kaydettiğinizde şablonla birlikte kaydedilir.

## Vault kimliği {#templateVaultDialog-name}

İsteğe bağlı. Parolanın ait olduğu vault kimliği, yani içeriğin şifrelenirken kullanılan etiket
(`ansible-vault encrypt --vault-id prod@prompt`). `default` vault kimliği için boş bırakın.

Kimlik küçük harflerle kaydedilir. Şablonun her vault'unun kendi kimliği olmalıdır ve yalnızca
biri boş olabilir.

## Tür {#templateVaultDialog-type}

Parolanın nereden geldiği:

- **Parola**: Anahtar deposundan bir anahtar. Ansible parolayı sorduğunda Semaphore anahtarın
  parolasını girer; böylece parola hiçbir zaman bir dosyaya yazılmaz.
- **İstemci betiği**: parolayı yazdıran bir vault parolası istemci betiği; Ansible bu betiği
  çalıştırır.

## Vault parolası {#templateVaultDialog-vaultKeyId}

Tür **Parola** olduğunda gösterilir.

Vault parolasını tutan anahtar. Yalnızca **Kullanıcı adı ve parola** türündeki anahtarlar
listelenir; Semaphore bunların parolasını kullanır ve kullanıcı adını yok sayar. Alan zorunludur.

## Betik yolu {#templateVaultDialog-script}

Tür **İstemci betiği** olduğunda gösterilir.

Betiğin yolu, örneğin `scripts/vault-pass-client.py`. Göreli bir yol, Ansible'ın çalıştığı
dizinden itibaren alınır: deponun kökü ya da şablonun bir çalışma dizini varsa o dizin. Alan
zorunludur.

Dosya adı, uzantılı veya uzantısız, `-client` ile bitmelidir: Ansible ancak o zaman dosyayı bir
istemci betiği olarak çalıştırır ve vault kimliğini ona `--vault-id` ile aktarır. Betik, görevi
çalıştıran makinede, Semaphore hangi kullanıcıyla çalışıyorsa o kullanıcı olarak çalışır.
