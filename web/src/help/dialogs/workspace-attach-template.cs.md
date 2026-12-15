---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Připojí tento workspace k šabloně, takže se objeví mezi workspaces šablony se svým stavem
a aliasy. Workspace, který není sdílený, patří vždy jen jedné šabloně: po připojení zmizí ze
stránky Inventář a spravuje se v šabloně. Sdílený workspace, v seznamu označený **Shared**, lze
připojit k několika šablonám současně a na stránce Inventář zůstává. Připojení z něj neudělá
výchozí workspace šablony: k tomu otevřete šablonu a zapněte u workspace přepínač **Výchozí**.

## Template {#inventoryAttach-templateId}

Šablona, ke které se workspace připojí. Pole je povinné. Seznam ukazuje šablony projektu určené
pro stejnou aplikaci jako workspace, Terraform nebo OpenTofu. Server odmítne šablonu, ke které je
sdílený workspace už připojený.

Workspace si ponechá svůj název, klíč a stav. Chcete-li ho později některé šabloně odebrat,
stiskněte **Detach** v této šabloně: workspace, který není sdílený, se vrátí na stránku Inventář,
sdílený zůstane v ostatních šablonách. Výchozí workspace šablony odpojit nelze.
