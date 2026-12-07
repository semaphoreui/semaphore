---
form: src/components/TemplateSelectForm.vue
---

# Izaberite workspace za povezivanje

Povezuje ovaj workspace sa šablonom, tako da se pojavi među workspace-ovima šablona sa svojim
stanjem i aliasima. Workspace pripada jednom šablonu u jednom trenutku: kada se poveže, nestaje sa
stranice Inventory i njime se upravlja u šablonu. Povezivanje ga ne čini podrazumevanim
workspace-om šablona: za to otvorite šablon i pritisnite **Make default**.

## Template {#inventoryAttach-templateId}

Šablon sa kojim se workspace povezuje. Polje je obavezno. Lista prikazuje šablone projekta
napravljene za istu aplikaciju kao workspace, Terraform ili OpenTofu.

Workspace zadržava svoje ime, ključ i stanje. Da ga kasnije premestite u drugi šablon, pritisnite
**Detach** u šablonu sa kojim je povezan: vraća se na stranicu Inventory. Podrazumevani workspace
šablona ne može se odvojiti.
