---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# Edytuj źródło NetBox

Źródło importuje hosty i grupy zarządzanego inwentarza z urządzeń i maszyn wirtualnych NetBox. NetBox jest odczytywany po każdym naciśnięciu Sync, a hosty i grupy są z nim zgodne.

## Nazwa {#inventorySourceForm-name}

Nazwa źródła, widoczna na jego karcie i przy hostach, które dostarcza. Pole jest wymagane.

## Adres NetBox {#inventorySourceNetbox-url}

Adres NetBox, na przykład `https://netbox.example.com`. Pole jest wymagane.

## Token {#inventorySourceNetbox-key}

Klucz typu Ciąg znaków z magazynu kluczy. Zawiera token API NetBox, wystarczy token tylko do odczytu. Pole jest wymagane.

## Co pobierać {#inventorySourceNetbox-include}

Jakie rekordy czytać: urządzenia i maszyny wirtualne, tylko urządzenia albo tylko maszyny wirtualne.

## Filtr {#inventorySourceNetbox-filterAdd}

Warunki wybierające rekordy. Warunek to parametr i wartość, trafiają do NetBox tak, jak są wpisane, na przykład `status` = `active`. Można użyć dowolnego parametru znanego NetBox, jak `has_primary_ip`, `tenant__n` lub `cf_env`. Powtórzony parametr bierze rekordy z dowolną z jego wartości, różne parametry zawężają wybór razem. Wyjątkiem jest parametr `tag`: powtórzony wymaga, aby rekord miał wszystkie tagi. Parametr nieznany NetBox jest błędem. Puste oznacza wszystkie rekordy.

## Grupuj według {#inventorySourceNetbox-groupBy}

Cechy, z których powstają grupy: `site`, `role`, `platform`, `tenant`, `tag` i pozostałe z listy, albo ścieżka do pola, na przykład `custom_fields.environment`. Grupa nazywa się od cechy i wartości, na przykład `site_dc1`, `role_router` lub `environment_prod`. Puste oznacza hosty bez grup.

## Sprawdzaj certyfikat {#inventorySourceNetbox-verifyCertificate}

Sprawdza certyfikat NetBox. Jeśli Semaphore nie ufa certyfikatowi, wklej certyfikat jego urzędu certyfikacji w polu poniżej i zostaw sprawdzanie włączone. Bez sprawdzania ktoś w sieci może podszyć się pod NetBox i uzyskać token.

## Certyfikat urzędu certyfikacji {#inventorySourceNetbox-caCert}

Certyfikat główny urzędu certyfikacji, który wystawił certyfikat NetBox, w formacie PEM. Jest potrzebny, gdy serwer Semaphore jeszcze mu nie ufa. Puste oznacza certyfikaty systemowe.

## Adres połączenia {#inventorySourceNetbox-address}

Który adres hosta staje się `ansible_host`: podstawowy czy out-of-band. Host bez adresu out-of-band dostaje podstawowy.

## Nazwa hosta {#inventorySourceNetbox-hostName}

Jak nazywa się host. Domyślnie jest to nazwa rekordu. Rekordy o tej samej nazwie są pomijane wszystkie, a nazwa jest widoczna na karcie źródła. Spacja, przecinek, nawias i dwukropek w nazwie zamieniają się na `_`.

## Ścieżka pola {#inventorySourceNetbox-hostNameField}

Ścieżka do pola rekordu, w którym jest nazwa, na przykład `custom_fields.fqdn`. Rekord z pustym polem dostaje nazwę rekordu. Pole jest wymagane.

## Zapisuj platformę w ansible_network_os {#inventorySourceNetbox-networkOs}

Zapisuje w `ansible_network_os` krótką nazwę platformy hosta. Domyślnie wyłączone.

## Dodawaj kontekst konfiguracji {#inventorySourceNetbox-configContext}

Dodaje kontekst konfiguracji hosta do zmiennej `config_context`. Domyślnie wyłączone.

## Nazwy w liczbie mnogiej {#inventorySourceNetbox-pluralNames}

Nazywa grupy i zmienne w liczbie mnogiej: grupy `sites_dc1` i `device_roles_router`, zmienne jako listy, `sites: [dc1]`. Domyślnie wyłączone, wtedy grupy to `site_dc1` i `role_router`, a zmienne `site: dc1`.

## Nazwy grup bez prefiksu {#inventorySourceNetbox-rawGroupNames}

Nazywa grupę samą wartością: `router` zamiast `role_router`. Grupy różnych cech o tej samej nazwie stają się jedną grupą. Domyślnie wyłączone.

## Własne zmienne {#inventorySourceNetbox-variableAdd}

Dodaje zmienną z wartością pola rekordu. Podaj nazwę, na przykład `bgp_asn`, i ścieżkę, na przykład `custom_fields.asn`. Wartością może być ciąg znaków, liczba, lista lub obiekt.

## Sprawdź połączenie {#inventorySourceForm-check}

Czyta NetBox z ustawieniami widocznymi na ekranie i niczego nie zapisuje. Pokazuje, ile hostów i grup przyniosłaby synchronizacja, pierwsze nazwy i co stałoby się z hostami, które już są w inwentarzu. Jeśli NetBox odmówi, pokazuje powód.

## Synchronizacja według harmonogramu {#inventorySourceForm-syncEnabled}

Źródło synchronizuje się bez naciskania Sync. Wyłącz, aby wstrzymać harmonogram, interwał zostanie zachowany.

## Interwał {#inventorySourceForm-syncInterval}

Liczba minut od końca jednej synchronizacji do następnej, od 1 do 525600. Ręczna synchronizacja zaczyna odliczanie od nowa. Nieudana synchronizacja jest powtarzana po upływie interwału.
