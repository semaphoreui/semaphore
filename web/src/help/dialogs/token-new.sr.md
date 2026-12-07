---
form: src/views/Tokens.vue
---

# Novi token

API token omogućava skripti ili drugom servisu da poziva Semaphore API u vaše ime, sa istim
pravima kao vaš nalog. Pošaljite ga u `Authorization` zaglavlju zahteva: `Bearer` i token. Token
se prikazuje jednom, odmah nakon što se napravi: tada ga kopirajte.

## Ime tokena {#token-name}

Opciono. Ime po kom se token razlikuje u listi tokena, na primer ime skripte koja ga koristi. Nije
deo tokena i ne menja šta token sme da radi.

## Expires {#token-expires}

Kada token prestaje da radi. Izaberite period koji se računa od sada, **Never** za token koji radi
dok se ne obriše, ili **Custom** da sami izaberete trenutak.

Token koji nikad ne ističe radi dok ga ne obrišete iz liste. Za token koji dajete skripti ili
drugom servisu radije izaberite period.

## Expiration date {#token-expiresAt}

Prikazuje se kada je **Expires** podešeno na **Custom**.

Datum i vreme kada token prestaje da radi, u vremenskoj zoni vašeg browser-a. Trenutak mora biti u
budućnosti: server odbija token koji bi već bio istekao.
