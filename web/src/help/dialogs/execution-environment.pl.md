---
form: src/components/ExecutionEnvironmentForm.vue
---

# Środowisko wykonawcze

Obraz kontenera z narzędziami potrzebnymi zadaniom, zapisany pod nazwą. Szablon wybiera środowisko
albo przyjmuje domyślne środowisko projektu. Szablony Claude i Codex nie przyjmują domyślnego
środowiska. Zadania działają w kontenerach tylko na uruchamiaczach z Docker lub Kubernetes.

## Nazwa {#executionEnvironment-name}

Nazwa środowiska na liście, unikalna w projekcie. Pole jest wymagane.

## Opis {#executionEnvironment-description}

Do czego służy środowisko; widoczne na liście pod nazwą.

## Image {#executionEnvironment-image}

Obraz, z którego uruchamiany jest kontener zadania, na przykład `quay.io/ansible/awx-ee:24.6.1`.
Pole jest wymagane.

Bez tagu i skrótu (digest) używany jest `latest`, który może się zmienić między dwoma zadaniami,
więc podaj wersję. Zmiana dotyczy tylko nowych zadań: zadanie zachowuje obraz, z którym je
utworzono.

## Pull policy {#executionEnvironment-pullPolicy}

Kiedy uruchamiacz pobiera obraz: **Always** przed każdym zadaniem, **If not present** na
uruchamiaczu albo **Never**. **As set on the runner** pozostawia wybór konfiguracji uruchamiacza. W
Dockerze wartość `always` lub `never` w tej konfiguracji ma pierwszeństwo przed tym polem.

Kopii prywatnego obrazu, która jest już na współdzielonym uruchamiaczu, mogą użyć inne projekty
niezależnie od wyboru tutaj. Aby temu zapobiec w Dockerze, ustaw zasadę `always` w konfiguracji
uruchamiacza.

## Registry credential {#executionEnvironment-registryKeyId}

Klucz tego projektu z loginem i hasłem, którym uruchamiacz loguje się do rejestru. Dla publicznego
obrazu pozostaw pole puste.

Gdy obraz przechodzi do innego rejestru, klucz jest usuwany, aby hasło nie trafiło na inny host.
