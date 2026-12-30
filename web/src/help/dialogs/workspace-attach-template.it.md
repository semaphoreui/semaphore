---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Collega questo workspace a un modello, in modo che compaia tra i workspace del modello con il suo
stato e i suoi alias. Un workspace può essere collegato a più modelli contemporaneamente e resta
nella pagina Inventario, a qualunque modello sia collegato. Il collegamento non lo rende il
workspace predefinito del modello: per farlo, apri il modello e attiva l'interruttore **Default**
del workspace.

## Template {#inventoryAttach-templateId}

Il modello a cui collegare il workspace. Il campo è obbligatorio. L'elenco mostra i modelli del
progetto creati per la stessa app del workspace, Terraform o OpenTofu. Il server rifiuta un
modello a cui il workspace è già collegato.

Il workspace mantiene il suo nome, la sua chiave e il suo stato. Per toglierlo in seguito da un
modello, premi **Detach** in quel modello: il workspace resta negli altri modelli e nella pagina
Inventario. Il workspace predefinito di un modello non può essere scollegato.
