---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Připojí tento workspace k šabloně, takže se objeví mezi workspaces šablony se svým stavem
a aliasy. Workspace lze připojit k několika šablonám současně a na stránce Inventář zůstává, ať
je připojen k čemukoli. Připojení z něj neudělá
výchozí workspace šablony: k tomu otevřete šablonu a zapněte u workspace přepínač **Výchozí**.

## Template {#inventoryAttach-templateId}

Šablona, ke které se workspace připojí. Pole je povinné. Seznam ukazuje šablony projektu určené
pro stejnou aplikaci jako workspace, Terraform nebo OpenTofu. Server odmítne šablonu, ke které je
workspace už připojený.

Workspace si ponechá svůj název, klíč a stav. Chcete-li ho později některé šabloně odebrat,
stiskněte **Detach** v této šabloně: workspace zůstane v ostatních šablonách i na stránce
Inventář. Výchozí workspace šablony odpojit nelze.
