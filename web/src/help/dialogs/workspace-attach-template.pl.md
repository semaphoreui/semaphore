---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Dołącza ten workspace do szablonu, tak aby pojawił się wśród workspace szablonu wraz ze swoim
stanem i aliasami. Workspace, który nie jest współdzielony, należy jednocześnie do jednego
szablonu: po dołączeniu znika ze strony Inwentarz i jest zarządzany w szablonie. Współdzielony
workspace, oznaczony na liście jako **Shared**, można dołączyć do kilku szablonów jednocześnie
i pozostaje on na stronie Inwentarz. Dołączenie nie czyni go domyślnym workspace szablonu: aby to
zrobić, otwórz szablon i włącz przełącznik **Default** tego workspace.

## Template {#inventoryAttach-templateId}

Szablon, do którego ma zostać dołączony workspace. Pole jest wymagane. Lista pokazuje szablony
projektu utworzone dla tej samej aplikacji co workspace, Terraform lub OpenTofu. Serwer odrzuca
szablon, do którego współdzielony workspace jest już dołączony.

Workspace zachowuje swoją nazwę, klucz i stan. Aby później zabrać go z szablonu, naciśnij
**Detach** w tym szablonie: workspace, który nie jest współdzielony, wraca na stronę Inwentarz,
a współdzielony zostaje w pozostałych szablonach. Domyślnego workspace szablonu nie można
odłączyć.
