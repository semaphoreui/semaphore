---
form: src/components/ExecutionEnvironmentForm.vue
---

# Ambiente di esecuzione

Un'immagine di container con gli strumenti necessari ai compiti, sotto un nome. Un modello sceglie
un ambiente o prende quello predefinito del progetto. I modelli Claude e Codex non prendono quello
predefinito. I compiti girano in container solo sugli esecutori con Docker o Kubernetes.

## Nome {#executionEnvironment-name}

Il nome dell'ambiente nell'elenco, unico nel progetto. Il campo è obbligatorio.

## Descrizione {#executionEnvironment-description}

A cosa serve l'ambiente; mostrato nell'elenco sotto il nome.

## Image {#executionEnvironment-image}

L'immagine da cui viene avviato il container del compito, ad esempio
`quay.io/ansible/awx-ee:24.6.1`. Il campo è obbligatorio.

Senza tag né digest l'immagine è `latest`, che può cambiare tra due compiti: indica una versione.
Una modifica vale solo per i nuovi compiti: un compito conserva l'immagine con cui è stato creato.

## Pull policy {#executionEnvironment-pullPolicy}

Quando l'esecutore scarica l'immagine: **Always** prima di ogni compito, **If not present**
sull'esecutore, oppure **Never**. **As set on the runner** lascia la scelta alla configurazione
dell'esecutore. Con Docker, `always` o `never` in quella configurazione prevale su questo campo.

La copia di un'immagine privata già presente su un esecutore condiviso può essere usata da altri
progetti, qualunque sia la scelta fatta qui. Per impedirlo con Docker, imposta la politica `always`
nella configurazione dell'esecutore.

## Registry credential {#executionEnvironment-registryKeyId}

Una chiave di questo progetto con login e password con cui l'esecutore accede al registro. Lascia il
campo vuoto per un'immagine pubblica.

Quando l'immagine passa a un altro registro, la chiave viene rimossa, così la password non arriva a
un altro host.
