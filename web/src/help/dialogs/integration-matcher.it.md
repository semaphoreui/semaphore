---
form: src/components/IntegrationMatcherForm.vue
---

# Edit Matcher

Un corrispondente è una condizione sulla richiesta in arrivo. Una richiesta che supera
l'autorizzazione dell'integrazione avvia un'esecuzione solo quando ognuno dei corrispondenti
dell'esecuzione è soddisfatto, così un solo URL di endpoint può servire più esecuzioni.

Un'esecuzione senza corrispondenti non si avvia mai. Perché si avvii a ogni richiesta che la sua
integrazione lascia passare, aggiungi un corrispondente con **Match on** impostato su **Always**.

## Name {#integrationMatcherForm-name}

Il nome con cui il corrispondente compare nella pagina dell'integrazione. Non cambia ciò che il
corrispondente verifica. Il campo è obbligatorio.

## Match on {#integrationMatcherForm-matchType}

La parte della richiesta che il corrispondente legge:

- **Header**: il valore di un'intestazione della richiesta.
- **Body**: il corpo della richiesta.
- **Always**: qualsiasi richiesta. Il corrispondente non legge nulla; usalo per un'esecuzione che si
  avvia a ogni richiesta che la sua integrazione lascia passare.

## Body Data Format {#integrationMatcherForm-bodyDataType}

Visibile quando **Match on** è **Body**.

Come viene letto il corpo:

- **JSON**: il corpo viene analizzato come JSON, e **Key** è il percorso di un valore al suo
  interno.
- **String**: l'intero corpo viene confrontato come testo, e **Key** non viene usato.

## Key {#integrationMatcherForm-key}

Non visibile quando **Match on** è **Always**.

Cosa leggere dalla richiesta. Il campo è obbligatorio.

- Per **Header**: il nome dell'intestazione, ad esempio `X-GitHub-Event`. Maiuscole e minuscole non
  contano.
- Per **Body** in **JSON**: il percorso del valore, con le sue parti unite da punti; un elemento di
  un array si scrive come `.[0]`, ad esempio `repository.full_name` o `commits.[0].id`.
- Per **Body** in **String**: non usato, ma il modulo richiede un valore; digita qualsiasi cosa.

## Comparison Method {#integrationMatcherForm-method}

Non visibile quando **Match on** è **Always**.

Come il valore letto dalla richiesta viene confrontato con **Value**:

- **==**: i due sono uguali.
- **!=**: i due sono diversi. Un'intestazione o una chiave che manca nella richiesta conta come
  diversa.
- **Contains**: il valore letto dalla richiesta contiene **Value**.

## Value {#integrationMatcherForm-value}

Non visibile quando **Match on** è **Always**.

Il testo con cui confrontare, ad esempio `push` o `refs/heads/main`. Il confronto è esatto e
distingue tra maiuscole e minuscole. Un numero o un booleano del corpo JSON viene confrontato nella
sua forma testuale: `42`, `true`. Il campo è obbligatorio.
