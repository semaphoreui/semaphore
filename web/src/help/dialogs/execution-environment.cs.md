---
form: src/components/ExecutionEnvironmentForm.vue
---

# Spouštěcí prostředí

Image kontejneru s nástroji, které úlohy potřebují, uložený pod názvem. Šablona si prostředí
vybere, nebo převezme výchozí prostředí projektu či systému. Úlohy běží v kontejnerech jen na
runnerech s executorem Docker nebo Kubernetes.

## Název {#executionEnvironment-name}

Název prostředí v seznamu, jedinečný v projektu. Pole je povinné.

## Popis {#executionEnvironment-description}

K čemu prostředí slouží; zobrazuje se v seznamu pod názvem.

## Image {#executionEnvironment-image}

Image, ze kterého se spouští kontejner úlohy, například `quay.io/ansible/awx-ee:24.6.1`. Pole je
povinné.

Bez tagu a digestu se použije `latest`, který se mezi dvěma úlohami může změnit, proto uveďte verzi. Změna
platí jen pro nové úlohy: úloha si ponechá image, se kterým byla vytvořena.

## Pull policy {#executionEnvironment-pullPolicy}

Kdy runner image stahuje: **Always** před každou úlohou, **If not present** na runneru, nebo
**Never**. **As set on the runner** ponechá volbu na konfiguraci runneru. Pro soukromý image na
sdíleném runneru zvolte **Always**: jinak by jiný projekt mohl použít kopii, která tam už je.

## Registry credential {#executionEnvironment-registryKeyId}

Klíč tohoto projektu s přihlašovacím jménem a heslem, kterým se runner přihlašuje do registru. Pro
veřejný image ponechte pole prázdné.

Když image přejde do jiného registru, klíč se vymaže, aby se heslo nedostalo na jiný hostitel.
Globální prostředí klíč nemá: nastavte přístup k registru na runnerech.
