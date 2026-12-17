---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Edytuj źródło Active Directory

Źródło importuje hosty i grupy zarządzanego inwentarza z kont komputerów domeny Active Directory. Domena jest odczytywana po każdym naciśnięciu Sync, a hosty i grupy są utrzymywane w zgodzie z nią.

## Nazwa {#inventorySourceForm-name}

Nazwa źródła, widoczna na jego karcie i przy hostach, które dostarcza. Pole jest wymagane.

## Kontrolery domeny {#inventorySourceAd-servers}

Pełne nazwy DNS kontrolerów domeny, na przykład `dc01.corp.example.com`. Po każdej nazwie naciśnij Enter. Nazwa musi być jedną z nazw w certyfikacie kontrolera, więc nazwa domeny lub adres IP zwykle nie działa. Można dodać port: `dc01.corp.example.com:636`. Kilka kontrolerów jest próbowanych w podanej kolejności, następny, gdy poprzedni nie odpowiada. Pole jest wymagane.

## Konto {#inventorySourceAd-key}

Klucz typu Logowanie z hasłem z Magazynu kluczy. Zawiera zwykłe konto domenowe, które może czytać konta komputerów. Nazwa użytkownika musi zawierać domenę: `svc@corp.example.com` lub `CORP\svc`. Pole jest wymagane.

## Foldery {#inventorySourceAd-searchBases}

Nazwy wyróżniające jednostek organizacyjnych do odczytu, na przykład `OU=Servers,DC=corp,DC=example,DC=com`. Komputery w folderach wewnętrznych są również czytane. Każdy folder staje się grupą, a foldery wewnętrzne grupami podrzędnymi o nazwie z ścieżki, na przykład `servers_web`. Puste oznacza całą domenę.

## Połączenie z serwerami Windows {#inventorySourceAd-windowsConnection}

Jakie zmienne połączenia dostają hosty Windows. WinRM (5985) ustawia `ansible_connection: winrm`, port 5985 i NTLM. SSH ustawia `ansible_connection: ssh` z powłoką `cmd`. Nie ustawiaj nic nie zapisuje, zmienne ustaw wtedy sam w grupie lub hoście. Hosty, które nie są Windows, nie dostają żadnych. Nazwa użytkownika i hasło do serwerów pochodzą z pola „Dane logowania użytkownika” inwentarza.

## Szyfrowanie {#inventorySourceAd-encryption}

LDAPS łączy się z portem 636. StartTLS łączy się z portem 389, a potem włącza szyfrowanie. Użyj StartTLS, gdy port 636 jest zamknięty. Połączenie bez szyfrowania nie jest możliwe.

## Certyfikat urzędu certyfikacji {#inventorySourceAd-caCert}

Certyfikat główny urzędu certyfikacji domeny w formacie PEM. Jest potrzebny, gdy serwer Semaphore jeszcze mu nie ufa. Puste oznacza certyfikaty systemowe. Na komputerze w domenie zapisze go `certutil -ca.cert root.cer`. Następnie `certutil -encode root.cer root.pem` zamieni go na PEM.

## Uwzględnij wyłączone komputery {#inventorySourceAd-includeDisabled}

Importuje także konta komputerów, które są wyłączone w katalogu. Domyślnie wyłączone.

## Filtr {#inventorySourceAd-filter}

Filtr LDAP wybierający rekordy. Domyślnie `(objectCategory=computer)`. Aby wziąć tylko serwery, użyj `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Atrybut nazwy hosta {#inventorySourceAd-hostNameAttribute}

Pole katalogu, z którego brana jest nazwa hosta. Domyślnie `dNSHostName`. Rekord z pustą wartością jest pomijany.

## Dodatkowe atrybuty {#inventorySourceAd-extraAttributes}

Dodatkowe pola katalogu kopiowane do zmiennych hosta jako `ad_<nazwa>`. Na przykład `description` staje się `ad_description`.

## Sprawdź połączenie {#inventorySourceForm-check}

Odczytuje katalog z ustawieniami widocznymi na ekranie i niczego nie zapisuje. Pokazuje, ile hostów i grup przyniesie synchronizacja, pierwsze nazwy oraz co stanie się z hostami, które już są w inwentarzu. Jeśli katalog odmówi, pokazuje przyczynę.

## Synchronizacja według harmonogramu {#inventorySourceForm-syncEnabled}

Źródło synchronizuje się bez naciskania Sync. Wyłącz, aby wstrzymać harmonogram, interwał zostanie zachowany.

## Interwał {#inventorySourceForm-syncInterval}

Liczba minut od końca jednej synchronizacji do następnej, od 1 do 525600. Ręczna synchronizacja zaczyna odliczanie od nowa. Nieudana synchronizacja jest powtarzana po upływie interwału. Po odrzuceniu nazwy użytkownika lub hasła harmonogram się zatrzymuje. Popraw konto i uruchom synchronizację ręcznie.
