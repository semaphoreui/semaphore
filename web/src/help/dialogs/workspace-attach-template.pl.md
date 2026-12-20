---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Dołącza ten workspace do szablonu, tak aby pojawił się wśród workspace szablonu wraz ze swoim
stanem i aliasami. Workspace można dołączyć do kilku szablonów jednocześnie i pozostaje on na
stronie Inwentarz bez względu na to, do czego jest dołączony. Dołączenie nie czyni go domyślnym
workspace szablonu: aby to zrobić, otwórz szablon i włącz przełącznik **Default** tego workspace.

## Template {#inventoryAttach-templateId}

Szablon, do którego ma zostać dołączony workspace. Pole jest wymagane. Lista pokazuje szablony
projektu utworzone dla tej samej aplikacji co workspace, Terraform lub OpenTofu. Serwer odrzuca
szablon, do którego workspace jest już dołączony.

Workspace zachowuje swoją nazwę, klucz i stan. Aby później zabrać go z szablonu, naciśnij
**Detach** w tym szablonie: workspace pozostaje w pozostałych szablonach i na stronie Inwentarz.
Domyślnego workspace szablonu nie można odłączyć.
