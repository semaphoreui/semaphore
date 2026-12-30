---
form: src/components/EnvironmentForm.vue, src/components/SecretStorageForm.vue, src/components/SecretStorageSyncOptionsForm.vue
skip: varGroup-name, varGroup-secretStorageId, varGroup-secretStorageKeyPrefix, varGroup-extraVarsJson, varGroup-extraVarsYaml, varGroup-varName, varGroup-varType, varGroup-varValue, varGroup-envName, varGroup-envValue, varGroup-syncEnabled, varGroup-secretVarName, varGroup-secretVarValue, varGroup-secretEnvName, varGroup-secretEnvValue, secretStorage-name, secretStorage-vaultURL, secretStorage-vaultMount, secretStorage-vaultNamespace, secretStorage-vaultToken, secretStorage-vaultTokenSource, secretStorage-dvlsInsecureTls, secretStorage-dvlsKey, secretStorage-dvlsAppKey, secretStorage-dvlsSecret, secretStorage-dvlsEnv, secretStorage-awsRegion, secretStorage-awsEndpointURL, secretStorage-awsUseIamRole, secretStorage-awsAccessKeyId, secretStorage-awsSecretKey, secretStorage-awsSecretKeySource, secretStorage-azureVaultURL, secretStorage-azureTenantId, secretStorage-azureClientId, secretStorage-azureClientSecret, secretStorage-azureClientSecretSource, secretStorage-readonly, secretStorage-syncEnabled
---

# Sync paths

Semaphore'un gizli değerleri içe aktardığı gizli bilgi deposu yolları ve Semaphore'un bunu
kendiliğinden ne sıklıkla yaptığı. İletişim kutusu bir gizli bilgi deposundan açıldığında içe
aktarma projenin Anahtar deposunu doldurur; bir değişken grubundan açıldığında o grubu doldurur.
Burada yaptığınız değişiklikler **Kapat** düğmesine bastığınızda korunur ve depoyla veya grupla
birlikte, onun **Kaydet** düğmesiyle kaydedilir.

## Auto-sync interval {#varGroupSync-syncInterval}

İletişim kutusu bir değişken grubundan açıldığında gösterilir.

Grubun kendiliğinden ne sıklıkla içe aktarılacağı, dakika cinsinden. Varsayılan değer olan `0`
otomatik içe aktarmayı kapatır: bu durumda grup yalnızca Değişken grupları sayfasında grubun
eşitleme düğmesine bastığınızda içe aktarılır.

Sunucu dakikada bir denetler ve başarılı olsun ya da olmasın son denemeden bu yana aralık
geçtiğinde içe aktarır; bir aralık belirledikten sonraki ilk denetim hemen içe aktarır. Başarısız
bir içe aktarma, bir sonraki aralıktan sonra yeniden denenir.

## Auto-sync interval {#secretStorageSync-syncInterval}

İletişim kutusu bir gizli bilgi deposundan açıldığında gösterilir.

Deponun kendiliğinden ne sıklıkla içe aktarılacağı, dakika cinsinden. Varsayılan değer olan `0`
otomatik içe aktarmayı kapatır: bu durumda depo yalnızca Anahtar deposunun **Storages**
sekmesinde deponun eşitleme düğmesine bastığınızda içe aktarılır.

Sunucu dakikada bir denetler ve başarılı olsun ya da olmasın son denemeden bu yana aralık
geçtiğinde içe aktarır; bir aralık belirledikten sonraki ilk denetim hemen içe aktarır. Başarısız
bir içe aktarma, bir sonraki aralıktan sonra yeniden denenir.

## Yol {#secretStorageSync-path}

Listenin her satırında gösterilir. **Add path** ile bir satır ekleyin.

Depoda gizli değerlerin içe aktarılacağı, deponun adlandırdığı biçimde yazılmış bir yol. Her
satır bir yoldur; içe aktarma hepsini okur.

## separator {#secretStorageSync-separator}

Listenin her satırında gösterilir. İsteğe bağlıdır.

Bu yolun içe aktarılmasında kullanılan bir ayırıcı. Deponuzdaki adlar ayırıcı gerektirmiyorsa
boş bırakın.

## prefix {#secretStorageSync-prefix}

Listenin her satırında gösterilir. İsteğe bağlıdır.

Bu yolun içe aktarılmasında kullanılan bir önek. İçe aktarılan gizli değerler önek
gerektirmiyorsa boş bırakın.

## Yolu kaldır {#secretStorageSync-removePath}

Listenin her satırında gösterilir.

Yolu listeden kaldırır. Değişiklik, depo veya grup kaydedildiğinde geçerli olur.

## Add path {#secretStorageSync-addPath}

Listeye boş bir satır ekler. En az bir yol olana kadar iletişim kutusu hiçbir eşitleme yolunun
tanımlanmadığını belirtir ve deponun veya grubun eşitleme düğmesi devre dışı kalır.
