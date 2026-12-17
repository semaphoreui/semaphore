---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Připojí k této šabloně workspace, který v projektu již existuje, takže se objeví mezi workspaces
šablony se svým stavem a aliasy. Workspace, který není sdílený, patří vždy jen jedné šabloně: po
připojení zmizí ze stránky Inventář. Sdílený workspace může být připojen k několika šablonám
současně: zůstává v ostatních šablonách i na stránce Inventář. Připojení z workspace neudělá
výchozí: úlohy dál běží ve výchozím workspace, dokud u připojeného workspace nezapnete přepínač
**Výchozí**.

## Workspace {#workspaceSelect-inventoryId}

Workspace, který se má připojit. Pole je povinné. Seznam ukazuje workspaces projektu, které jsou
určené pro aplikaci této šablony (Terraform, OpenTofu nebo Terragrunt) a nepatří žádné šabloně:
ty, které byly vytvořeny na stránce Inventář nebo odpojeny od své šablony tlačítkem **Detach**,
a sdílené, které ještě nejsou připojené k této šabloně. Workspace, který patří jiné šabloně,
v seznamu není: nejprve v jeho šabloně stiskněte **Detach**, nebo v jeho dialogu zaškrtněte
**Shared**.

Workspace si ponechá svůj název, klíč a stav. Tlačítko **Detach** ho od této šablony zase odpojí:
sdílený workspace zůstane v ostatních šablonách, jakýkoli jiný se vrátí na stránku Inventář.
