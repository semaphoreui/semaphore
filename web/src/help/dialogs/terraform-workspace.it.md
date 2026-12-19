---
form: src/components/TerraformInventoryForm.vue
---

# Nuovo Terraform Workspace

Un workspace è l'inventario di un modello Terraform, OpenTofu o Terragrunt: indica il workspace che
un compito seleziona dopo `init` e la chiave con cui `init` scarica i moduli privati. Un workspace
appartiene al progetto, non a un solo modello: è elencato nella pagina Inventario, e più modelli
creati per la stessa applicazione, Terraform o OpenTofu, possono esservi collegati
contemporaneamente. Un workspace che crei in un modello viene collegato a quel modello ed è
elencato nella sua scheda **Workspaces**; uno che crei nella pagina Inventario non è collegato a
nessun modello finché non lo colleghi a uno. Anche scegliendo un workspace nel modulo di un
modello lo colleghi. I compiti di un modello vengono eseguiti nel suo workspace
predefinito, quello con l'interruttore **Default** attivo; attiva l'interruttore di un altro
workspace per renderlo quello predefinito. Il nome di un workspace apre la sua pagina con gli
alias e la cronologia dello stato. La stessa finestra di dialogo modifica un workspace quando la
apri con il pulsante a forma di matita.

I compiti dei modelli collegati a uno stesso workspace vengono eseguiti in quel workspace e, con
il backend HTTP di Semaphore, leggono e scrivono un unico stato. Semaphore non blocca lo stato,
quindi non eseguire contemporaneamente i compiti di due modelli nello stesso workspace. **Detach**
scollega un workspace da un solo modello, gli altri modelli lo mantengono; il workspace
predefinito di un modello non si può scollegare. Un modello non può eliminare un workspace:
eliminalo nella pagina Inventario, quando nessun modello vi è più collegato.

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
workspace, ad esempio due workspace chiamati `default`.

Finché non digiti un nome, il campo segue **Workspace name**. Un nome che hai digitato resta
invariato quando il workspace viene rinominato. Lascia il campo vuoto per riavere il nome
predefinito, il nome del workspace. Se un nome inizia con il nome di un modello, come in
`TEMPLATE - NAME`, l'elenco in quel modello lo mostra senza quella parte.

## SSH key for private modules {#tfWorkspace-sshKeyId}

La chiave che `init` usa per scaricare moduli da repository Git privati tramite SSH. In questa
finestra di dialogo il campo è obbligatorio. L'elenco offre le chiavi di tipo **Chiave SSH**,
**Accesso con password** e **Nessuno** dal Negozio chiavi.

Solo una **Chiave SSH** ha effetto: Semaphore la carica in un agente SSH per la durata di `init`, e
Git la usa per sorgenti di moduli come `git::ssh://git@example.com/modules/vpc.git`. Una chiave di
tipo **Accesso con password** non passa alcuna credenziale a Git. Scegli **Nessuno** quando i moduli
non hanno bisogno di una chiave.
