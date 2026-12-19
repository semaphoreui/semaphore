---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Collega questo workspace a un modello, in modo che compaia tra i workspace del modello con il suo
stato e i suoi alias. Un workspace che non è condiviso appartiene a un solo modello alla volta:
una volta collegato, lascia la pagina Inventario e viene gestito nel modello. Un workspace
condiviso, contrassegnato con **Shared** nell'elenco, può essere collegato a più modelli
contemporaneamente e resta nella pagina Inventario. Il collegamento non lo rende il workspace
predefinito del modello: per farlo, apri il modello e attiva l'interruttore **Default** del
workspace.

## Template {#inventoryAttach-templateId}

Il modello a cui collegare il workspace. Il campo è obbligatorio. L'elenco mostra i modelli del
progetto creati per la stessa app del workspace, Terraform o OpenTofu. Il server rifiuta un
modello a cui un workspace condiviso è già collegato.

Il workspace mantiene il suo nome, la sua chiave e il suo stato. Per toglierlo in seguito da un
modello, premi **Detach** in quel modello: un workspace che non è condiviso torna nella pagina
Inventario, uno condiviso resta negli altri modelli. Il workspace predefinito di un modello non
può essere scollegato.
