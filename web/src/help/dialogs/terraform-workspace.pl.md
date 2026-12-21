---
form: src/components/TerraformInventoryForm.vue
---

# Nowy Terraform Workspace

Workspace to inwentarz szablonu Terraform, OpenTofu lub Terragrunt: wskazuje workspace, który
zadanie wybiera po `init`, oraz klucz, za pomocą którego `init` pobiera prywatne moduły. Workspace
należy do projektu, a nie do jednego szablonu: jest wyświetlany na stronie Inwentarz i można do
niego dołączyć jednocześnie kilka szablonów utworzonych dla tej samej aplikacji, Terraform lub
OpenTofu. Workspace utworzony w szablonie jest dołączany do tego szablonu i wyświetlany na jego
karcie **Workspaces**; workspace utworzony na stronie Inwentarz nie jest dołączony do żadnego
szablonu, dopóki nie dołączysz go do któregoś z nich. Wybranie workspace w formularzu szablonu
również go dołącza.
Zadania szablonu są wykonywane w jego domyślnym workspace, czyli tym, którego przełącznik
**Default** jest włączony; włącz przełącznik innego workspace, aby to on stał się domyślny.
Kliknięcie nazwy workspace otwiera jego stronę z aliasami i historią stanu. To samo okno dialogowe
edytuje workspace, gdy otworzysz go przyciskiem z ołówkiem.

Zadania szablonów dołączonych do jednego workspace są wykonywane w tym workspace i, z backendem
HTTP Semaphore, odczytują i zapisują jeden stan. Semaphore nie blokuje stanu, więc nie uruchamiaj
zadań dwóch szablonów w jednym workspace w tym samym czasie. **Detach** odłącza workspace tylko od
jednego szablonu, pozostałe szablony go zachowują; domyślnego workspace szablonu nie można
odłączyć. Szablon nie może usunąć workspace: usuń go na stronie Inwentarz, gdy nie jest już do
niego dołączony żaden szablon.

## Workspace name {#tfWorkspace-inventory}

Nazwa workspace Terraform, na przykład `production`. Pole jest wymagane.

Przed planem Semaphore uruchamia `workspace select -or-create=true` z tą nazwą, więc workspace jest
tworzony, gdy jeszcze nie istnieje. Gdy `workspace list` kończy się niepowodzeniem, na przykład
dlatego, że backend nie obsługuje workspace, Semaphore pomija wybór.

Zmiana nazwy workspace nie zmienia jej w Terraform: następne zadanie wybiera lub tworzy workspace
o nowej nazwie.

## Display name {#tfWorkspace-name}

Nazwa, pod którą Semaphore pokazuje workspace: na stronie Inwentarz, na liście workspace
szablonu, podczas dołączania workspace do szablonu oraz na liście inwentarzy zadania. Terraform
nigdy jej nie widzi. Podaj ją, aby odróżnić od siebie workspace, które mają tę samą nazwę
workspace, na przykład dwa workspace o nazwie `default`.

Dopóki nie wpiszesz nazwy, pole powtarza wartość pola **Workspace name**. Wpisana nazwa pozostaje
bez zmian, gdy zmienisz nazwę workspace. Pozostaw pole puste, aby przywrócić nazwę domyślną, czyli
nazwę workspace. Jeśli nazwa zaczyna się od nazwy szablonu, jak w `TEMPLATE - NAME`, lista w tym
szablonie pokazuje ją bez nazwy szablonu.

## SSH key for private modules {#tfWorkspace-sshKeyId}

Klucz, którego `init` używa do pobierania modułów z prywatnych repozytoriów Git przez SSH. W tym
oknie dialogowym pole jest wymagane. Lista oferuje klucze typu **Klucz SSH**, **Logowanie z
hasłem** i **Brak** z Magazynu kluczy.

Działa tylko **Klucz SSH**: Semaphore wczytuje go do agenta SSH na czas `init`, a Git używa go dla
źródeł modułów takich jak `git::ssh://git@example.com/modules/vpc.git`. Klucz typu **Logowanie z
hasłem** nie przekazuje Git żadnych danych logowania. Wybierz **Brak**, gdy moduły nie wymagają
klucza.
