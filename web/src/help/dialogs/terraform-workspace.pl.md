---
form: src/components/TerraformInventoryForm.vue
---

# Nowy Terraform Workspace

Workspace to inwentarz szablonu Terraform, OpenTofu lub Terragrunt: wskazuje workspace, który
zadanie wybiera po `init`, oraz klucz, za pomocą którego `init` pobiera prywatne moduły. Workspace
utworzony w szablonie należy do tego szablonu i jest wyświetlany nad jego stanem; workspace
utworzony na stronie Inwentarz nie należy do żadnego szablonu, dopóki nie dołączysz go do któregoś
z nich. Współdzielony workspace również nie należy do żadnego szablonu, ale można do niego
dołączyć kilka szablonów jednocześnie.
Zadania szablonu są wykonywane w jego domyślnym workspace, oznaczonym znacznikiem wyboru;
**Make default** go zmienia. To samo okno dialogowe edytuje workspace, gdy otworzysz go
przyciskiem z ołówkiem.

## Workspace name {#tfWorkspace-inventory}

Nazwa workspace Terraform, na przykład `production`. Pole jest wymagane.

Przed planem Semaphore uruchamia `workspace select -or-create=true` z tą nazwą, więc workspace jest
tworzony, gdy jeszcze nie istnieje. Gdy `workspace list` kończy się niepowodzeniem, na przykład
dlatego, że backend nie obsługuje workspace, Semaphore pomija wybór.

Semaphore przechowuje workspace należący do szablonu jako `TEMPLATE - NAME`, czyli nazwę szablonu
i tę nazwę. Współdzielony workspace i workspace utworzony na stronie Inwentarz są przechowywane
tylko pod tą nazwą. Przechowywana nazwa to ta, którą widzisz na stronie Inwentarz i podczas
dołączania workspace do szablonu. Zmiana nazwy workspace nie zmienia jej w Terraform: następne
zadanie wybiera lub tworzy workspace o nowej nazwie.

## SSH key for private modules {#tfWorkspace-sshKeyId}

Klucz, którego `init` używa do pobierania modułów z prywatnych repozytoriów Git przez SSH. W tym
oknie dialogowym pole jest wymagane. Lista oferuje klucze typu **Klucz SSH**, **Logowanie z
hasłem** i **Brak** z Magazynu kluczy.

Działa tylko **Klucz SSH**: Semaphore wczytuje go do agenta SSH na czas `init`, a Git używa go dla
źródeł modułów takich jak `git::ssh://git@example.com/modules/vpc.git`. Klucz typu **Logowanie z
hasłem** nie przekazuje Git żadnych danych logowania. Wybierz **Brak**, gdy moduły nie wymagają
klucza.

## Shared {#tfWorkspace-shared}

Udostępnia workspace. Współdzielony workspace nie należy do żadnego szablonu i można do niego
dołączyć jednocześnie kilka szablonów projektu utworzonych dla tej samej aplikacji, Terraform lub
OpenTofu: przyciskiem **Attach existing workspace** w szablonie albo przyciskiem dołączania na
stronie Inwentarz. Zadania tych szablonów są wtedy wykonywane w jednym workspace i, z backendem
HTTP Semaphore, odczytują i zapisują jeden stan. Workspace udostępniony w szablonie pozostaje
dołączony do tego szablonu.

Udostępnienia nie można cofnąć: pole pozostaje zaznaczone, a współdzielony workspace już nigdy nie
może należeć do jednego szablonu. **Detach** odłącza go tylko od tego szablonu, pozostałe szablony
go zachowują. Szablon nie może usunąć współdzielonego workspace: usuń go na stronie Inwentarz.
Semaphore nie blokuje stanu, więc nie uruchamiaj zadań dwóch szablonów w jednym współdzielonym
workspace w tym samym czasie.

Pozostaw pole niezaznaczone dla workspace jednego szablonu. **Detach** nie udostępnia takiego
workspace: trafia on na stronę Inwentarz, skąd możesz dołączyć go do innego szablonu.
