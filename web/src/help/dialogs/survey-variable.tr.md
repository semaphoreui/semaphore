---
form: src/components/SurveyVars.vue
---

# Anket değişkeni

Anket değişkeni, şablonu her çalıştırdığınızda görev iletişim kutusunun sorduğu bir sorudur.
Yanıt göreve bir değişken olarak ulaşır: Ansible için bir ek değişken, Terraform ve OpenTofu
için bir `-var`, bir betik için bir argüman ya da bir ortam değişkeni. Değişken, şablon iletişim
kutusunu kaydettiğinizde şablonla birlikte kaydedilir. Aynı iletişim kutusu bir iş akışının
anketini de düzenler; orada **Secret** türü sunulmaz.

## Ad {#surveyVarDialog-name}

Görevin yanıtı aldığı ad: ek değişkenin, Terraform değişkeninin, bir betiğin `name=value`
argümanının ya da ortam değişkeninin adı. Baştaki ve sondaki boşluklar atılır. Alan zorunludur.

Anketteki başka hiçbir değişkenin kullanmadığı ve aracın kabul ettiği bir ad kullanın, örneğin
`app_version`. Bir yanıt, şablonun değişken grubundan gelen aynı adlı bir değişkenin yerini alır.

## Başlık {#surveyVarDialog-title}

Görev iletişim kutusundaki alanın etiketi, örneğin `Version to deploy`. Şablon iletişim kutusunda
değişkenin çipinde görünen metin de budur. Alan zorunludur.

## Açıklama {#surveyVarDialog-description}

İsteğe bağlı. Görev iletişim kutusundaki alan odaktayken altında gösterilen bir ipucu: ne
girileceği ya da bir örnek.

## Tür {#surveyVarDialog-type}

Görev iletişim kutusunun ne tür bir yanıt istediği:

- **String**: tek satırlık metin. Varsayılan tür budur.
- **Integer**: yalnızca rakamlar; görev iletişim kutusu başka her şeyi, eksi işaretini de
  reddeder. Yanıt göreve yine de metin olarak ulaşır: bunu playbook'ta dönüştürün, örneğin
  `| int` ile.
- **Secret**: görev iletişim kutusunun maskelediği metin. Yanıt görevle birlikte kaydedilmez; bu
  nedenle yeniden çalıştırmada yeniden sorulur ve Ansible yanıtı vault ile şifrelenmiş bir
  dosyada alır. Gizli bir değişkenin varsayılan değeri yoktur.
- **Enum**: aşağıda tanımladığınız bir listeden seçilen tek bir değer.
- **Text**: birkaç satırlık metin.
- **Select**: aşağıda tanımladığınız bir listeden seçilen birkaç değer. Görev bunları bir liste
  olarak alır; bir argümanda, bir `-var` içinde veya bir ortam değişkeninde liste JSON olarak
  yazılır, örneğin `["a","b"]`.

Türü değiştirmek varsayılan değeri temizler; listesi olmayan bir tür ise değerleri de temizler.

## Değişkeni şu şekilde aktar {#surveyVarDialog-target}

Yanıtın göreve nasıl ulaştığı:

- **Extra variable**: aracın olağan yolu. Ansible yanıtı bir ek değişken olarak, Terraform ve
  OpenTofu `-var name=value` olarak, bir Bash, PowerShell veya Python betiği ise betikten sonra
  gelen bir `name=value` argümanı olarak alır.
- **Environment variable**: her tür şablon için işlemin bir ortam değişkeni, `name=value`. Bu
  durumda değişken diğer yolla aktarılmaz.

## Anahtar {#surveyVarDialog-valueName}

Tür **Enum** veya **Select** olduğunda gösterilir.

Görev iletişim kutusunun listede bu değer için gösterdiği metin. Her değerin bir anahtarı olmalı
ve anahtarlar birbirinden farklı olmalıdır: aksi halde iletişim kutusu değişkeni kaydetmeyi
reddeder.

## Değer {#surveyVarDialog-valueValue}

Tür **Enum** veya **Select** olduğunda gösterilir.

Bu değer seçildiğinde görevin aldığı şey. Anahtarından farklı olabilir: `Production` anahtarı
`prod` değerini aktarabilir.

## Add Value {#surveyVarDialog-addValue}

Tür **Enum** veya **Select** olduğunda gösterilir.

Değerler listesine boş bir satır ekler. Bir **Enum** veya **Select** en az bir değer gerektirir.
Bir satırın çöp kutusu simgesi o satırı kaldırır.

## Varsayılan değer {#surveyVarDialog-defaultValue}

**Secret** dışındaki her türde gösterilir.

Görev iletişim kutusunun açıldığında doldurduğu yanıt; bunu orada değiştirebilirsiniz. Bir
**Enum** için değerlerden birini, bir **Select** için istediğiniz sayıda değeri seçin. Boş bir
yanıtla başlamak için alanı boş bırakın.

Varsayılan değeri yalnızca görev iletişim kutusu doldurur. Başka bir yolla, örneğin API
üzerinden başlatılan bir görev varsayılan değer almaz.

## Zorunlu {#surveyVarDialog-required}

Görev iletişim kutusu, değişkenin bir yanıtı olana kadar görevi başlatmaz. Varsayılan değerde
olduğu gibi bu denetimi de sunucu değil, yalnızca görev iletişim kutusu yapar.
