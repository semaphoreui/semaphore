---
form: src/components/AppForm.vue
---

# Izmeni aplikaciju

Aplikacija je alat kojim Semaphore izvršava zadatke: Ansible, Terraform, OpenTofu, Terragrunt,
Bash, Python, PowerShell ili vaša sopstvena komanda. Svaki šablon zadatka napravljen je za jednu
aplikaciju, a ovaj dijalog podešava kako je server pokreće i kako se aplikacija prikazuje u
interfejsu.

Podešavanja se čuvaju u bazi i odmah važe na serveru koji ih čuva; ostali čvorovi klastera ih
čitaju kada se ponovo pokrenu. Polje koje ispraznite zadržava staru vrednost dok se server ne
pokrene ponovo.

## ID {#appForm-id}

Obavezno. Ključ pod kojim se aplikacija čuva; šablon zadatka upućuje na svoju aplikaciju preko
ovog ključa. Ugrađene aplikacije su `ansible`, `terraform`, `tofu`, `terragrunt`, `pulumi`,
`bash`, `python` i `powershell`. Svaki drugi ID dodaje vašu sopstvenu aplikaciju: Semaphore je
pokreće kao skriptu, komandom navedenom u **Path** ili, kada je **Path** prazno, komandom koja se
zove kao ID.

Koristite ID bez tačaka. Promena ID-a postojeće aplikacije ne preimenuje je: podešavanja se čuvaju
kao nova aplikacija pod novim ID-om, a stara aplikacija ostaje.

## Icon {#appForm-icon}

Opciono. Ime ikone iz skupa Material Design Icons bez prefiksa `mdi-`, na primer
`language-python`. Ostavite prazno da zadržite ugrađenu ikonu aplikacije; vaša sopstvena
aplikacija tada prikazuje upitnik.

## Ime {#appForm-title}

Opciono. Ime aplikacije u listi aplikacija i u meniju **Novi šablon**. Ostavite prazno da
zadržite ugrađeno ime, kao što je `Ansible Playbook`; vaša sopstvena aplikacija tada nema ime, pa
joj ga dajte.

## Path {#appForm-path}

Opciono. Komanda koju Semaphore pokreće umesto podrazumevane, bilo ime koje se traži u `PATH`-u
servera ili puna putanja, na primer `/usr/local/bin/terraform-1.9`. Podrazumevane su `terraform`,
`tofu`, `terragrunt`, `bash`, `python3` i `powershell`; vaša sopstvena aplikacija pokreće komandu
koja se zove kao njen ID.

Ansible zanemaruje ovo polje: Semaphore uvek pokreće `ansible-playbook` i `ansible-galaxy`.

## Priority {#appForm-priority}

Mesto aplikacije u listi aplikacija i u meniju **Novi šablon**: aplikacija sa većim brojem ide
prva. Ugrađene aplikacije počinju od 1000 za Ansible do 500 za Python. Ugrađena aplikacija sa
prioritetom `0` ili manjim dobija nazad svoj ugrađeni prioritet kada se server pokrene.

## Argumenti {#appForm-args}

Opciono. Argumenti koji se stavljaju u komandnu liniju odmah posle komande, po jedan u svakom
čipu. Kliknite **+** da dodate jedan, kliknite na čip da ga izmenite, prevucite čipove da
promenite redosled.

- Terraform, OpenTofu i Terragrunt: argumenti dolaze pre argumenata koje Semaphore dodaje svakoj
  komandi, kao što su `init` i `apply`.
- Aplikacije-skripte: argumenti dolaze pre skripte šablona i zamenjuju podrazumevane: PowerShell
  se podrazumevano pokreće sa `-File`, pa stavite `-File` poslednji u listi.
- Ansible zanemaruje ovo polje.

## Active {#appForm-active}

Aktivna aplikacija se nudi u meniju **Novi šablon**. Poništite polje da sakrijete aplikaciju iz
tog menija: šabloni već napravljeni sa njom zadržavaju svoju aplikaciju i i dalje rade.

Polje je neoznačeno za novu aplikaciju: označite ga da aplikacija postane dostupna.
