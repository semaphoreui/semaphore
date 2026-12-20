---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Collega a questo modello un workspace già esistente nel progetto, in modo che compaia tra i
workspace del modello con il suo stato e i suoi alias. Un workspace può essere collegato a più
modelli contemporaneamente: resta negli altri modelli a cui è collegato e nella pagina
Inventario. Il collegamento non rende il workspace quello predefinito: i compiti continuano a
essere eseguiti nel workspace predefinito finché non attivi l'interruttore **Default** di questo
workspace.

## Workspace {#workspaceSelect-inventoryId}

Il workspace da collegare. Il campo è obbligatorio. L'elenco mostra i workspace del progetto
creati per l'app di questo modello (Terraform, OpenTofu o Terragrunt) e non ancora collegati a
questo modello, che altri modelli vi siano collegati o meno.

Il workspace mantiene il suo nome, la sua chiave e il suo stato. **Detach** lo toglie di nuovo da
questo modello: resta negli altri modelli e nella pagina Inventario.
