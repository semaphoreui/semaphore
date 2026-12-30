---
form: src/components/InventoryForm.vue
---

# Redigera Ansible Inventory

En inventering talar om för Ansible vilka värdar en playbook ska köras mot och innehåller de
inloggningsuppgifter som Semaphore använder för att ansluta till dem. En uppgiftsmall hänvisar
till en inventering, och varje uppgift från den mallen körs mot den. Formatet för en inventering
beskrivs i
[inventeringsguiden för Ansible](https://docs.ansible.com/ansible/latest/inventory_guide/intro_inventory.html).

## Namn {#inventoryForm-name}

Namnet som inventeringen visas under på sidan Inventering och i inventeringsväljaren för en
uppgiftsmall. Välj ett namn som skiljer värdarna åt, till exempel `Webbservrar produktion`.

## Runner-tagg {#inventoryForm-runnerTag}

Uppgifter som använder den här inventeringen körs på en runner som har den här taggen. En
runner-tagg som anges på uppgiftsmallen har företräde framför inventeringens tagg. Lämna fältet
tomt för att låta vilken runner som helst ta uppgifterna.

## Användaruppgifter {#inventoryForm-sshKeyId}

Nyckeln från nyckelarkivet som Ansible loggar in på värdarna med. Fältet är obligatoriskt och
accepterar tre typer av nycklar:

- **SSH-nyckel**: Ansible ansluter med den privata nyckeln och, om nyckeln har ett, med dess
  inloggningsnamn.
- **Inloggning med lösenord**: Ansible ansluter med användarnamn och lösenord.
- **Ingen**: Semaphore skickar inga inloggningsuppgifter. Använd det för värdar som inte behöver
  några, som `localhost`, eller när själva inventeringen definierar hur anslutningen ska ske.

## Sudo-uppgifter {#inventoryForm-becomeKeyId}

Valfritt. En nyckel av typen **Inloggning med lösenord** från nyckelarkivet, som används när en
play höjer behörighet med `become`: dess användarnamn är den användare som Ansible byter till, och
dess lösenord är lösenordet som Ansible svarar på lösenordsfrågan med.

Lämna fältet tomt om körningarna inte höjer behörighet eller om användaren ovan inte behöver något
lösenord för det.

## Typ {#inventoryForm-type}

Varifrån inventeringen hämtas:

- **Static**: inventeringen skrivs in i den här dialogrutan i INI-format.
- **Static YAML**: inventeringen skrivs in i den här dialogrutan i YAML-format. Använd detta även
  för konfigurationen av ett inventeringsplugin.
- **File**: inventeringen är en fil i ett Git-kodarkiv.
- **Managed**: värdarna och deras variabler lagras som poster. Öppna inventeringen från listan för
  att redigera dem.

Fälten nedanför typen anpassas efter valet.

## Sökväg till inventeringsfil {#inventoryForm-inventoryPath}

Visas när typen är **File**.

Sökvägen till inventeringsfilen från kodarkivets rot, till exempel `inventory/production.yml`.
Kodarkivet är det som valts i fältet Kodarkiv eller, om det fältet är tomt, kodarkivet för
uppgiftsmallen som använder inventeringen.

## Kodarkiv {#inventoryForm-repositoryId}

Visas när typen är **File**. Valfritt.

Kodarkivet som innehåller inventeringsfilen. Semaphore uppdaterar sin kopia av kodarkivet före
varje uppgift. Lämna fältet tomt om filen ligger i samma kodarkiv som playbooken: sökvägen söks då
upp i uppgiftsmallens kodarkiv.

## Inventering {#inventoryForm-inventoryCode}

Visas när typen är **Static** eller **Static YAML**.

Inventeringens text. Semaphore lagrar den och skriver den till en temporär fil för varje uppgift.
En statisk inventering i INI-format:

```ini
[web]
10.0.0.11
10.0.0.12

[db]
10.0.0.21 ansible_port=2222
```

Samma värdar som **Static YAML**:

```yaml
web:
  hosts:
    10.0.0.11:
    10.0.0.12:
db:
  hosts:
    10.0.0.21:
      ansible_port: 2222
```
