---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Dołącza do tego szablonu workspace, który już istnieje w projekcie, tak aby pojawił się wśród
workspace szablonu wraz ze swoim stanem i aliasami. Workspace, który nie jest współdzielony,
należy w danej chwili do jednego szablonu: po dołączeniu znika ze strony Inwentarz. Współdzielony
workspace może być dołączony do kilku szablonów jednocześnie: pozostaje w innych szablonach i na
stronie Inwentarz. Dołączenie nie czyni workspace domyślnym: zadania nadal są wykonywane
w domyślnym workspace, dopóki nie włączysz przełącznika **Default** dołączonego workspace.

## Workspace {#workspaceSelect-inventoryId}

Workspace do dołączenia. Pole jest wymagane. Lista pokazuje workspace projektu, które są utworzone
dla aplikacji tego szablonu (Terraform, OpenTofu lub Terragrunt) i nie należą do żadnego szablonu:
te utworzone na stronie Inwentarz lub odłączone od swojego szablonu przyciskiem **Detach** oraz
współdzielone, które nie są jeszcze dołączone do tego szablonu. Workspace, który należy do innego
szablonu, nie jest wyświetlany na liście: najpierw naciśnij **Detach** w jego szablonie albo
zaznacz **Shared** w jego oknie dialogowym.

Workspace zachowuje swoją nazwę, klucz i stan. **Detach** ponownie odłącza go od tego szablonu:
współdzielony workspace pozostaje w innych szablonach, każdy inny wraca na stronę Inwentarz.
