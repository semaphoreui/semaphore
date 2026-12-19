---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Collega a questo modello un workspace già esistente nel progetto, in modo che compaia tra i
workspace del modello con il suo stato e i suoi alias. Un workspace non condiviso appartiene a un
solo modello alla volta: una volta collegato, lascia la pagina Inventario. Un workspace condiviso
può essere collegato a più modelli contemporaneamente: resta negli altri modelli e nella pagina
Inventario. Il collegamento non rende il workspace quello predefinito: i compiti continuano a
essere eseguiti nel workspace predefinito finché non attivi l'interruttore **Default** di questo
workspace.

## Workspace {#workspaceSelect-inventoryId}

Il workspace da collegare. Il campo è obbligatorio. L'elenco mostra i workspace del progetto
creati per l'app di questo modello (Terraform, OpenTofu o Terragrunt) che non appartengono a
nessun modello: quelli creati nella pagina Inventario o tolti dal loro modello con **Detach**, e
quelli condivisi non ancora collegati a questo modello. Un workspace che appartiene a un altro
modello non è in elenco: premi prima **Detach** nel suo modello, oppure seleziona **Shared** nella
sua finestra di dialogo.

Il workspace mantiene il suo nome, la sua chiave e il suo stato. **Detach** lo toglie di nuovo da
questo modello: un workspace condiviso resta negli altri modelli, qualsiasi altro torna nella
pagina Inventario.
