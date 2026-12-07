---
form: src/components/HostConfigForm.vue
---

# Izmeni mapiranje

Mapiranje govori Semaphore-u koji kredencijal iz Skladišta ključeva da koristi za SSH host ili Git
URL. Repozitorijum nosi jedan ključ, ali zadatak može da pristupa i drugim serverima: submodulima,
rolama i kolekcijama iz `requirements.yml`, Terraform modulima, repozitorijumima inventory-ja.
Mapiranja projekta važe za svaku Git i SSH vezu njegovih zadataka i za Git komande koje Semaphore
pokreće za projekat, kao što je provera novih commit-ova u repozitorijumu. Nijedan fajl vašeg
repozitorijuma se ne menja.

## Tip {#hostConfigForm-type}

Šta mapiranje prepoznaje:

- **Host**: ime SSH hosta. Svaka SSH veza zadatka ka tom hostu koristi ključ mapiranja: Git preko
  SSH-a, i Ansible kada se povezuje na inventory host tog imena. Mapiranje ima prednost nad SSH
  konfiguracijom servera za isti host.
- **URL**: Git URL ili njegov početak. Git se povezuje na svaki repozitorijum pod tim URL-om sa
  kredencijalom mapiranja.

Prebacivanje na **Host** briše **Kredencijal** koji mapiranje hosta ne može da koristi.

## Host ili URL {#hostConfigForm-host}

Polje je obavezno. Za svaki host ili URL može postojati jedno mapiranje datog tipa.

Za **Host**: ime hosta tačno onako kako mu Git ili Ansible pristupaju, na primer `github.com` ili
`10.0.0.21`. Samo slova, cifre, tačke, crtice i donje crte: bez korisnika, porta i džokera.

Za **URL**: adresa koja počinje sa `https://` ili `http://`, bez korisničkog imena u njoj i bez
razmaka, navodnika i `=`. Navedite ceo repozitorijum ili prefiks koji se završava sa `/` za grupu
repozitorijuma:

```
https://github.com/acme/
https://github.com/acme/infra.git
```

Kada se poklapa više mapiranja, pobeđuje najduže: mapiranje repozitorijuma iznad zamenjuje
mapiranje `acme` za taj jedan repozitorijum.

Sa SSH ključem, URL mapiranje tera Git da se poveže preko SSH-a na host iz URL-a na portu `22`,
bez obzira na port naveden u URL-u.

## Kredencijal {#hostConfigForm-sshKeyId}

Ključ iz Skladišta ključeva koji se koristi za veze koje mapiranje prepoznaje. Polje je obavezno.

- **Host** prihvata samo **SSH ključ**. Kada ključ ima korisničko ime, SSH se povezuje kao taj
  korisnik.
- **URL** prihvata **SSH ključ** ili **Prijavu lozinkom**. SSH ključ se povezuje kao svoj
  korisnik, ili kao `git` kada ga nema. Prijava lozinkom radi samo sa `https://` URL-om; za token
  stavite token u lozinku i ostavite korisničko ime prazno.

Prijava lozinkom stiže do Git-a kroz njegovo okruženje, ne kroz komandnu liniju, a log zadatka
prikazuje samo originalni URL.
