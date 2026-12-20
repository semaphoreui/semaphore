---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Dołącza do tego szablonu workspace, który już istnieje w projekcie, tak aby pojawił się wśród
workspace szablonu wraz ze swoim stanem i aliasami. Workspace może być dołączony do kilku
szablonów jednocześnie: pozostaje w innych szablonach, do których jest dołączony, i na
stronie Inwentarz. Dołączenie nie czyni workspace domyślnym: zadania nadal są wykonywane
w domyślnym workspace, dopóki nie włączysz przełącznika **Default** dołączonego workspace.

## Workspace {#workspaceSelect-inventoryId}

Workspace do dołączenia. Pole jest wymagane. Lista pokazuje workspace projektu, które są utworzone
dla aplikacji tego szablonu (Terraform, OpenTofu lub Terragrunt) i nie są jeszcze dołączone do
tego szablonu, niezależnie od tego, czy są do nich dołączone inne szablony.

Workspace zachowuje swoją nazwę, klucz i stan. **Detach** ponownie odłącza go od tego szablonu:
pozostaje on w innych szablonach i na stronie Inwentarz.
