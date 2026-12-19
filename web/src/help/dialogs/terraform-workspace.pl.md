---
form: src/components/TerraformInventoryForm.vue
---

# Nowy Terraform Workspace

Workspace to inwentarz szablonu Terraform, OpenTofu lub Terragrunt: wskazuje workspace, który
zadanie wybiera po `init`, oraz klucz, za pomocą którego `init` pobiera prywatne moduły. Workspace
utworzony w szablonie należy do tego szablonu i jest wyświetlany na jego karcie **Workspaces**;
workspace utworzony na stronie Inwentarz nie należy do żadnego szablonu, dopóki nie dołączysz go do
któregoś z nich. Współdzielony workspace również nie należy do żadnego szablonu, ale można do niego
dołączyć kilka szablonów jednocześnie. Wybranie któregokolwiek z nich w formularzu szablonu
również go dołącza: workspace ze strony Inwentarz staje się workspace tego szablonu, a do
współdzielonego dołączany jest szablon.
Zadania szablonu są wykonywane w jego domyślnym workspace, czyli tym, którego przełącznik
**Default** jest włączony; włącz przełącznik innego workspace, aby to on stał się domyślny.
Kliknięcie nazwy workspace otwiera jego stronę z aliasami i historią stanu. To samo okno dialogowe
edytuje workspace, gdy otworzysz go przyciskiem z ołówkiem.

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
workspace, na przykład dwa współdzielone workspace o nazwie `default`.

Dopóki nie wpiszesz nazwy, pole powtarza wartość pola **Workspace name**. Dla workspace należącego
do szablonu domyślna nazwa to `TEMPLATE - NAME`, czyli nazwa szablonu i nazwa workspace; dla
współdzielonego workspace i dla workspace utworzonego na stronie Inwentarz jest to sama nazwa
workspace. Wpisana nazwa pozostaje bez zmian, gdy zmienisz nazwę workspace lub go udostępnisz.
Pozostaw pole puste, aby przywrócić nazwę domyślną. Jeśli nazwa zaczyna się od nazwy szablonu,
lista w tym szablonie pokazuje ją bez nazwy szablonu.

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
OpenTofu: przyciskiem **Attach existing workspace** w szablonie, przyciskiem dołączania na
stronie Inwentarz albo przez wybranie workspace w formularzu szablonu.
Zadania tych szablonów są wtedy wykonywane w jednym workspace i, z backendem
HTTP Semaphore, odczytują i zapisują jeden stan. Workspace udostępniony w szablonie pozostaje
dołączony do tego szablonu.

Udostępnienia nie można cofnąć: pole pozostaje zaznaczone, a współdzielony workspace już nigdy nie
może należeć do jednego szablonu. **Detach** odłącza go tylko od tego szablonu, pozostałe szablony
go zachowują. Szablon nie może usunąć współdzielonego workspace: usuń go na stronie Inwentarz.
Semaphore nie blokuje stanu, więc nie uruchamiaj zadań dwóch szablonów w jednym współdzielonym
workspace w tym samym czasie.

Pozostaw pole niezaznaczone dla workspace jednego szablonu. **Detach** nie udostępnia takiego
workspace: trafia on na stronę Inwentarz, skąd możesz dołączyć go do innego szablonu.
