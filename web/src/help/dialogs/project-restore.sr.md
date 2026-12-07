---
form: src/components/RestoreProjectForm.vue
---

# Vrati projekat...

Pravi novi projekat iz fajla rezervne kopije napravljenog dugmetom **Rezervna kopija projekta** na
stranici Podešavanja projekta. Novi projekat dobija šablone zadataka, inventory-je,
repozitorijume, grupe promenljivih, ključeve, rasporede, integracije i ostalo što je podešeno u
rezervnoj kopiji, a vi postajete njegov vlasnik. Samo administrator može da vrati projekat, osim
ako administrator servera ne dozvoli svim korisnicima da prave projekte.

## Ime projekta {#restoreProject-name}

Ime novog projekta. Polje je obavezno i zamenjuje ime zapisano u fajlu rezervne kopije.

Ime mora da se razlikuje od imena svih projekata na serveru: server odbija da vrati projekat pod
imenom koje je već zauzeto.

## Fajl rezervne kopije {#restoreProject-file}

JSON fajl rezervne kopije. Izaberite fajl pre nego što pritisnete **Restore**.

Rezervna kopija ne sadrži tajne ključeva ni tajne na kartici **Secrets** grupa promenljivih: posle
vraćanja Semaphore vam kaže koliko je ključeva prazno i treba ponovo da im unesete tajne, a i tajne
grupa promenljivih morate ponovo da unesete. Lozinka upisana direktno u neko drugo polje, na
primer u adresu repozitorijuma, vraća se onakva kakva je u fajlu. Članovi projekta i istorija
njegovih zadataka nisu deo rezervne kopije. Rezervna kopija koju je napisala novija verzija
Semaphore-a se odbija.
