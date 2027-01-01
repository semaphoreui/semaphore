---
form: src/components/ExecutionEnvironmentForm.vue
---

# Środowisko wykonawcze

Obraz kontenera z narzędziami potrzebnymi zadaniom, zapisany pod nazwą. Szablon wybiera środowisko
albo przyjmuje domyślne środowisko projektu lub systemu. Zadania działają w kontenerach tylko na
uruchamiaczach z Docker lub Kubernetes.

## Nazwa {#executionEnvironment-name}

Nazwa środowiska na liście, unikalna w projekcie. Pole jest wymagane.

## Opis {#executionEnvironment-description}

Do czego służy środowisko; widoczne na liście pod nazwą.

## Image {#executionEnvironment-image}

Obraz, z którego uruchamiany jest kontener zadania, na przykład `quay.io/ansible/awx-ee:24.6.1`.
Pole jest wymagane.

Bez tagu i skrótu (digest) używany jest `latest`, który może się zmienić między dwoma zadaniami, więc podaj wersję.
Zmiana dotyczy tylko nowych zadań: zadanie zachowuje obraz, z którym je utworzono.

## Pull policy {#executionEnvironment-pullPolicy}

Kiedy uruchamiacz pobiera obraz: **Always** przed każdym zadaniem, **If not present** na
uruchamiaczu albo **Never**. **As set on the runner** pozostawia wybór konfiguracji uruchamiacza.
Dla prywatnego obrazu na współdzielonym uruchamiaczu wybierz **Always**: inaczej inny projekt
mógłby użyć istniejącej kopii.

## Registry credential {#executionEnvironment-registryKeyId}

Klucz tego projektu z loginem i hasłem, którym uruchamiacz loguje się do rejestru. Dla publicznego
obrazu pozostaw pole puste.

Gdy obraz przechodzi do innego rejestru, klucz jest usuwany, aby hasło nie trafiło na inny host.
Środowisko globalne nie ma klucza: skonfiguruj dostęp do rejestru na uruchamiaczach.
