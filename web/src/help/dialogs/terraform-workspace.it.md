---
form: src/components/TerraformInventoryForm.vue
---

# Nuovo Terraform Workspace

Un workspace è l'inventario di un modello Terraform, OpenTofu o Terragrunt: indica il workspace che
un compito seleziona dopo `init` e la chiave con cui `init` scarica i moduli privati. Un workspace
che crei in un modello appartiene a quel modello ed è elencato nella sua scheda **Workspaces**; uno
che crei nella pagina Inventario non appartiene a nessun modello finché non lo colleghi a uno.
Anche un workspace condiviso non appartiene a nessun modello, ma vi si possono collegare più
modelli contemporaneamente. Anche scegliendo uno dei due nel modulo di un modello lo colleghi:
quello della pagina Inventario diventa il workspace di quel modello, a quello condiviso viene
collegato il modello. I compiti di un modello vengono eseguiti nel suo workspace
predefinito, quello con l'interruttore **Default** attivo; attiva l'interruttore di un altro
workspace per renderlo quello predefinito. Il nome di un workspace apre la sua pagina con gli
alias e la cronologia dello stato. La stessa finestra di dialogo modifica un workspace quando la
apri con il pulsante a forma di matita.

## Workspace name {#tfWorkspace-inventory}

Il nome del workspace Terraform, ad esempio `production`. Il campo è obbligatorio.

Prima di un piano, Semaphore esegue `workspace select -or-create=true` con questo nome, quindi il
workspace viene creato quando non esiste ancora. Quando `workspace list` fallisce, ad esempio perché
il backend non supporta i workspace, Semaphore salta la selezione.

Rinominare un workspace non lo rinomina in Terraform: il compito successivo seleziona, o crea, un
workspace con il nuovo nome.

## Display name {#tfWorkspace-name}

Il nome che Semaphore mostra per il workspace: nella pagina Inventario, nell'elenco dei workspace
di un modello, quando colleghi il workspace a un modello e nell'elenco degli inventari di un
compito. Terraform non lo vede mai. Assegnane uno per distinguere workspace con lo stesso nome di
workspace, ad esempio due workspace condivisi chiamati `default`.

Finché non digiti un nome, il campo segue **Workspace name**. Per un workspace che appartiene a un
modello il valore predefinito è `TEMPLATE - NAME`, il nome del modello e il nome del workspace;
per un workspace condiviso e per uno creato nella pagina Inventario è solo il nome del workspace.
Un nome che hai digitato resta invariato quando il workspace viene rinominato o condiviso. Lascia
il campo vuoto per riavere il nome predefinito. Se un nome inizia con il nome di un modello,
l'elenco in quel modello lo mostra senza quella parte.

## SSH key for private modules {#tfWorkspace-sshKeyId}

La chiave che `init` usa per scaricare moduli da repository Git privati tramite SSH. In questa
finestra di dialogo il campo è obbligatorio. L'elenco offre le chiavi di tipo **Chiave SSH**,
**Accesso con password** e **Nessuno** dal Negozio chiavi.

Solo una **Chiave SSH** ha effetto: Semaphore la carica in un agente SSH per la durata di `init`, e
Git la usa per sorgenti di moduli come `git::ssh://git@example.com/modules/vpc.git`. Una chiave di
tipo **Accesso con password** non passa alcuna credenziale a Git. Scegli **Nessuno** quando i moduli
non hanno bisogno di una chiave.

## Shared {#tfWorkspace-shared}

Condivide il workspace. Un workspace condiviso non appartiene a nessun modello, e più modelli del
progetto creati per la stessa applicazione, Terraform o OpenTofu, possono esservi collegati
contemporaneamente: con **Attach existing workspace** in un modello, con il pulsante di
collegamento nella pagina Inventario, oppure scegliendo il workspace nel modulo di un modello.
I compiti di quei modelli vengono quindi eseguiti in un
unico workspace e, con il backend HTTP di Semaphore, leggono e scrivono un unico stato. Un
workspace che condividi in un modello resta collegato a quel modello.

La condivisione non si può annullare: la casella resta selezionata e un workspace condiviso non
può mai più appartenere a un solo modello. **Detach** lo scollega solo da questo modello, gli
altri modelli lo mantengono. Un modello non può eliminare un workspace condiviso: eliminalo nella
pagina Inventario. Semaphore non blocca lo stato, quindi non eseguire contemporaneamente i compiti
di due modelli nello stesso workspace condiviso.

Lascia la casella deselezionata per un workspace di un solo modello. **Detach** non condivide un
workspace di questo tipo: passa alla pagina Inventario, da dove puoi collegarlo a un altro
modello.
