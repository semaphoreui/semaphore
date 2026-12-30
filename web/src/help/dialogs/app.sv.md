---
form: src/components/AppForm.vue
---

# Redigera app

En app är ett verktyg som Semaphore kör uppgifter med: Ansible, Terraform, OpenTofu, Terragrunt,
Bash, Python, PowerShell eller ett eget kommando. Varje uppgiftsmall är skapad för en app, och
den här dialogrutan anger hur servern startar den och hur appen visas i gränssnittet.

Inställningarna lagras i databasen och börjar gälla direkt på servern som sparar dem; de andra
noderna i ett kluster läser in dem när de startas om. Ett fält som du tömmer behåller sitt gamla
värde tills servern startas om.

## ID {#appForm-id}

Obligatoriskt. Nyckeln som appen lagras under; en uppgiftsmall hänvisar till sin app via den här
nyckeln. De inbyggda apparna är `ansible`, `terraform`, `tofu`, `terragrunt`, `pulumi`, `bash`,
`python` och `powershell`. Alla andra ID:n lägger till en egen app: Semaphore kör den som ett
skript med kommandot som anges i **Path** eller, om **Path** är tomt, kommandot med samma namn som
ID:t.

Använd ett ID utan punkter. Att ändra ID för en befintlig app byter inte namn på den:
inställningarna sparas som en ny app under det nya ID:t och den gamla appen ligger kvar.

## Icon {#appForm-icon}

Valfritt. Namnet på en ikon ur Material Design Icons utan prefixet `mdi-`, till exempel
`language-python`. Lämna fältet tomt för att behålla den inbyggda ikonen för appen; en egen app
visar då ett frågetecken.

## Namn {#appForm-title}

Valfritt. Namnet på appen i applistan och i menyn **Ny mall**. Lämna fältet tomt för att behålla
det inbyggda namnet, som `Ansible Playbook`; en egen app får då inget namn, så ge den ett.

## Path {#appForm-path}

Valfritt. Kommandot som Semaphore kör i stället för standardkommandot, antingen ett namn som söks
upp i serverns `PATH` eller en fullständig sökväg, till exempel `/usr/local/bin/terraform-1.9`.
Standardvärdena är `terraform`, `tofu`, `terragrunt`, `bash`, `python3` och `powershell`; en egen
app kör kommandot med samma namn som sitt ID.

Ansible ignorerar det här fältet: Semaphore kör alltid `ansible-playbook` och `ansible-galaxy`.

## Priority {#appForm-priority}

Appens placering i applistan och i menyn **Ny mall**: en app med högre siffra hamnar först. De
inbyggda apparna börjar på 1000 för Ansible och går ner till 500 för Python. En inbyggd app med
prioritet `0` eller lägre får tillbaka sin inbyggda prioritet när servern startar.

## Argument {#appForm-args}

Valfritt. Argument som läggs på kommandoraden direkt efter kommandot, ett per bricka. Klicka på
**+** för att lägga till ett, klicka på en bricka för att ändra den och dra brickorna för att
ändra ordningen.

- Terraform, OpenTofu och Terragrunt: argumenten placeras före de argument som Semaphore lägger
  till för varje kommando, som `init` och `apply`.
- Skriptappar: argumenten placeras före mallens skript och ersätter standardargumenten: PowerShell
  körs med `-File` som standard, så lägg `-File` sist i listan.
- Ansible ignorerar det här fältet.

## Active {#appForm-active}

En aktiv app visas i menyn **Ny mall**. Avmarkera kryssrutan för att dölja appen i den menyn:
mallar som redan har skapats med den behåller sin app och fortsätter att fungera.

Kryssrutan är avmarkerad för en ny app: markera den för att göra appen tillgänglig.
