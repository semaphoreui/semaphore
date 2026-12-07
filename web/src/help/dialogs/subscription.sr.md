---
form: src/components/SubscriptionForm.vue
---

# Pretplata i naplata

Ključ pretplate otključava mogućnosti Semaphore PRO i Enterprise verzije na ovom serveru. Dijalog
aktivira ključ i prikazuje plan aktivnog ključa: vlasnika, status, kada ističe i koliko Pro
korisnika, runner-a i drugih stavki dozvoljava i koliko ih je u upotrebi. Otvara ga administrator
iz korisničkog menija Pro izdanja. Dijalog se zove **Upgrade to Semaphore PRO** dok pretplata nije
aktivna.

## Enter your PRO or EE key {#subscription-key}

Ključ pretplate, onakav kakav ste dobili uz PRO ili Enterprise pretplatu. Nalepite ga ovde ili ga
učitajte iz fajla dugmetom za upload, pa pritisnite **Activate New Key**. Polje je obavezno za
aktivaciju.

Polje je samo za čitanje kada je ključ podešen u konfiguraciji servera (`subscription.key` ili
`subscription.key_file`, ili promenljive `SEMAPHORE_SUBSCRIPTION_KEY` i
`SEMAPHORE_SUBSCRIPTION_KEY_FILE`): tada se ključ može promeniti samo tamo.

## Upload fajla sa ključem {#subscription-upload}

Prikazuje se kada još nijedna pretplata nije aktivirana.

Čita ključ iz fajla na vašem računaru (`.txt`, `.key`, `.pem` ili `.lic`) u polje iznad. Ključ se
ne aktivira dok ne pritisnete **Activate New Key**.

## Radnje sa ključem {#subscription-actionsMenu}

Prikazuje se kada je pretplata aktivna ili je istekla.

Meni radnji nad ključem servera:

- **Reload**: ponovo preuzima stanje pretplate, na primer posle obnove.
- **Upload**: čita novi ključ iz fajla u polje iznad, kao dugme za upload.
- **Reset**: odmah uklanja ključ sa servera, bez potvrde.

## Aktiviranje novog ključa {#subscription-activate}

Aktivira ključ iz polja na ovom serveru. Kada je ključ ispravan, ispod se prikazuje plan
pretplate. Kada vaš nalog još nije Pro korisnik, a plan ima slobodno mesto za Pro korisnika,
dijalog pita da li da vaš nalog postane Pro korisnik.

Ključ koji je već aktiviran prijavljuje se kao upozorenje. Dugme je isključeno kada je ključ
podešen u konfiguraciji servera.

## Kupovina Pro verzije {#subscription-buy}

Otvara stranicu Semaphore portala na kojoj se kupuje PRO pretplata, u novoj kartici browser-a.

## Get 30-day free trial {#subscription-trial}

Prikazuje se dok nijedna pretplata nije aktivna.

Otvara stranicu Semaphore portala koja izdaje ključ za besplatnu probu od 30 dana, u novoj kartici
browser-a. Nalepite dobijeni ključ u polje iznad.
