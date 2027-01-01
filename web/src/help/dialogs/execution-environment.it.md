---
form: src/components/ExecutionEnvironmentForm.vue
---

# Ambiente di esecuzione

Un'immagine di container con gli strumenti necessari ai compiti, sotto un nome. Un modello sceglie
un ambiente o prende quello predefinito del progetto o del sistema. I compiti girano in container
solo sugli esecutori con Docker o Kubernetes.

## Nome {#executionEnvironment-name}

Il nome dell'ambiente nell'elenco, unico nel progetto. Il campo è obbligatorio.

## Descrizione {#executionEnvironment-description}

A cosa serve l'ambiente; mostrato nell'elenco sotto il nome.

## Image {#executionEnvironment-image}

L'immagine da cui viene avviato il container del compito, ad esempio
`quay.io/ansible/awx-ee:24.6.1`. Il campo è obbligatorio.

Senza tag né digest l'immagine è `latest`, che può cambiare tra due compiti: indica una versione. Una
modifica vale solo per i nuovi compiti: un compito conserva l'immagine con cui è stato creato.

## Pull policy {#executionEnvironment-pullPolicy}

Quando l'esecutore scarica l'immagine: **Always** prima di ogni compito, **If not present**
sull'esecutore, oppure **Never**. **As set on the runner** lascia la scelta alla configurazione
dell'esecutore. Per un'immagine privata su un esecutore condiviso scegli **Always**: altrimenti un
altro progetto potrebbe usare la copia già presente.

## Registry credential {#executionEnvironment-registryKeyId}

Una chiave di questo progetto con login e password con cui l'esecutore accede al registro. Lascia
il campo vuoto per un'immagine pubblica.

Quando l'immagine passa a un altro registro, la chiave viene rimossa, così la password non arriva a
un altro host. Un ambiente globale non ha una chiave: configura l'accesso al registro sugli
esecutori.
