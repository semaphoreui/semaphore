---
form: src/components/IntegrationMatcherForm.vue
---

# Edit Matcher

Dopasowacz to warunek nałożony na przychodzące żądanie. Żądanie, które przejdzie autoryzację
integracji, uruchamia uruchomienie tylko wtedy, gdy spełnione są wszystkie jego dopasowacze, dzięki
czemu jeden adres URL endpointu może obsługiwać kilka uruchomień.

Uruchomienie bez dopasowaczy nigdy nie startuje. Aby startowało przy każdym żądaniu, które przepuści
jego integracja, dodaj dopasowacz z **Match on** ustawionym na **Always**.

## Name {#integrationMatcherForm-name}

Nazwa, pod którą dopasowacz widnieje na stronie integracji. Nie zmienia tego, co sprawdza
dopasowacz. Pole jest wymagane.

## Match on {#integrationMatcherForm-matchType}

Część żądania, którą odczytuje dopasowacz:

- **Header**: wartość nagłówka żądania.
- **Body**: treść żądania.
- **Always**: każde żądanie. Dopasowacz niczego nie odczytuje; użyj go dla uruchomienia, które
  startuje przy każdym żądaniu przepuszczonym przez jego integrację.

## Body Data Format {#integrationMatcherForm-bodyDataType}

Wyświetlane, gdy **Match on** to **Body**.

Sposób odczytu treści:

- **JSON**: treść jest parsowana jako JSON, a **Key** to ścieżka do jednej wartości w niej.
- **String**: cała treść jest porównywana jako tekst, a **Key** nie jest używane.

## Key {#integrationMatcherForm-key}

Niewyświetlane, gdy **Match on** to **Always**.

Co odczytać z żądania. Pole jest wymagane.

- Dla **Header**: nazwa nagłówka, na przykład `X-GitHub-Event`. Wielkość liter nie ma znaczenia.
- Dla **Body** w formacie **JSON**: ścieżka do wartości, której części są połączone kropkami;
  element tablicy zapisuje się jako `.[0]`, na przykład `repository.full_name` lub
  `commits.[0].id`.
- Dla **Body** w formacie **String**: nieużywane, ale formularz wymaga wartości; wpisz cokolwiek.

## Comparison Method {#integrationMatcherForm-method}

Niewyświetlane, gdy **Match on** to **Always**.

Jak wartość odczytana z żądania jest porównywana z **Value**:

- **==**: obie są równe.
- **!=**: obie się różnią. Nagłówek lub klucz, którego brakuje w żądaniu, liczy się jako różny.
- **Contains**: wartość odczytana z żądania zawiera **Value**.

## Value {#integrationMatcherForm-value}

Niewyświetlane, gdy **Match on** to **Always**.

Tekst, z którym następuje porównanie, na przykład `push` lub `refs/heads/main`. Porównanie jest
dokładne i uwzględnia wielkość liter. Liczba lub wartość logiczna z treści JSON jest porównywana w
postaci tekstowej: `42`, `true`. Pole jest wymagane.
