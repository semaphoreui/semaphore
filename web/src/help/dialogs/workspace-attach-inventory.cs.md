---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Připojí k této šabloně workspace, který v projektu již existuje, takže se objeví mezi workspaces
šablony se svým stavem a aliasy. Workspace může být připojen k několika šablonám současně:
zůstává v ostatních šablonách, ke kterým je připojen, i na stránce Inventář. Připojení
z workspace neudělá
výchozí: úlohy dál běží ve výchozím workspace, dokud u připojeného workspace nezapnete přepínač
**Výchozí**.

## Workspace {#workspaceSelect-inventoryId}

Workspace, který se má připojit. Pole je povinné. Seznam ukazuje workspaces projektu, které jsou
určené pro aplikaci této šablony (Terraform, OpenTofu nebo Terragrunt) a ještě nejsou připojené
k této šabloně, bez ohledu na to, zda jsou k nim připojené jiné šablony.

Workspace si ponechá svůj název, klíč a stav. Tlačítko **Detach** ho od této šablony zase odpojí:
zůstane v ostatních šablonách i na stránce Inventář.
