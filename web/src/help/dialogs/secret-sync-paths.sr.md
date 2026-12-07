---
form: src/components/EnvironmentForm.vue, src/components/SecretStorageForm.vue, src/components/SecretStorageSyncOptionsForm.vue
skip: varGroup-name, varGroup-secretStorageId, varGroup-secretStorageKeyPrefix, varGroup-extraVarsJson, varGroup-extraVarsYaml, varGroup-varName, varGroup-varType, varGroup-varValue, varGroup-envName, varGroup-envValue, varGroup-syncEnabled, varGroup-secretVarName, varGroup-secretVarValue, varGroup-secretEnvName, varGroup-secretEnvValue, secretStorage-name, secretStorage-vaultURL, secretStorage-vaultMount, secretStorage-vaultNamespace, secretStorage-vaultToken, secretStorage-vaultTokenSource, secretStorage-dvlsInsecureTls, secretStorage-dvlsKey, secretStorage-dvlsAppKey, secretStorage-dvlsSecret, secretStorage-dvlsEnv, secretStorage-awsRegion, secretStorage-awsEndpointURL, secretStorage-awsUseIamRole, secretStorage-awsAccessKeyId, secretStorage-awsSecretKey, secretStorage-awsSecretKeySource, secretStorage-azureVaultURL, secretStorage-azureTenantId, secretStorage-azureClientId, secretStorage-azureClientSecret, secretStorage-azureClientSecretSource, secretStorage-readonly, secretStorage-syncEnabled
---

# Putanje za sinhronizaciju

Putanje skladišta tajni iz kojih Semaphore uvozi tajne, i koliko često to radi sam. Otvoren iz
skladišta tajni, uvoz puni Skladište ključeva projekta; otvoren iz grupe promenljivih, puni tu
grupu. Ono što ovde promenite zadržava se kada pritisnete **Zatvori** i čuva se sa skladištem ili
grupom, njihovim dugmetom **Sačuvaj**.

## Auto-sync interval {#varGroupSync-syncInterval}

Prikazuje se kada je dijalog otvoren iz grupe promenljivih.

Koliko često se grupa uvozi sama, u minutima. `0`, podrazumevana vrednost, isključuje automatski
uvoz: grupa se tada uvozi samo kada pritisnete njeno dugme za sinhronizaciju na stranici Grupe
promenljivih.

Server proverava jednom u minutu i uvozi kada je od poslednjeg pokušaja, uspešnog ili ne, prošao
interval; prva provera posle podešavanja intervala odmah uvozi. Neuspešan uvoz pokušava se ponovo
posle sledećeg intervala.

## Auto-sync interval {#secretStorageSync-syncInterval}

Prikazuje se kada je dijalog otvoren iz skladišta tajni.

Koliko često se skladište uvozi samo, u minutima. `0`, podrazumevana vrednost, isključuje
automatski uvoz: skladište se tada uvozi samo kada pritisnete njegovo dugme za sinhronizaciju na
kartici **Storages** Skladišta ključeva.

Server proverava jednom u minutu i uvozi kada je od poslednjeg pokušaja, uspešnog ili ne, prošao
interval; prva provera posle podešavanja intervala odmah uvozi. Neuspešan uvoz pokušava se ponovo
posle sledećeg intervala.

## Putanja {#secretStorageSync-path}

Prikazuje se u svakom redu liste. Red dodajete dugmetom **Dodaj putanju**.

Putanja u skladištu iz koje se uvoze tajne, napisana onako kako je skladište imenuje. Svaki red je
jedna putanja; uvoz čita sve.

## separator {#secretStorageSync-separator}

Prikazuje se u svakom redu liste. Opciono.

Separator koji koristi uvoz ove putanje. Ostavite prazno osim ako imenima u vašem skladištu nije
potreban.

## prefix {#secretStorageSync-prefix}

Prikazuje se u svakom redu liste. Opciono.

Prefiks koji koristi uvoz ove putanje. Ostavite prazno kada uvezenim tajnama nije potreban.

## Ukloni putanju {#secretStorageSync-removePath}

Prikazuje se u svakom redu liste.

Uklanja putanju iz liste. Izmena važi kada se skladište ili grupa sačuva.

## Dodaj putanju {#secretStorageSync-addPath}

Dodaje prazan red u listu. Dok ne postoji bar jedna putanja, dijalog kaže da putanje za
sinhronizaciju nisu definisane, a dugme za sinhronizaciju skladišta ili grupe ostaje isključeno.
