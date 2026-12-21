---
form: src/components/InventoryGroupForm.vue
---

# Redigera grupp

En grupp av värdar i en hanterad inventering. En playbook kan köras på en del av värdarna via
gruppens namn, och en variabel i gruppen sätts en gång för alla dess värdar. Värdar läggs till i
en grupp på fliken Värdar, i värddialogen eller med åtgärderna för markerade värdar.

En grupp som importeras från en inventeringskälla hanteras av den källan. Alla dess fält är
skrivskyddade och uppdateras vid varje synkronisering.

## Namn {#inventoryGroupForm-name}

Namnet som Ansible känner igen gruppen på, till exempel i `hosts: web` i en playbook. Fältet är
obligatoriskt. Ett namn är unikt inom sin inventering och skiftläge spelar roll: `web` och `Web`
är två olika grupper. Det får inte innehålla mellanslag, kommatecken, hakparenteser eller kolon,
får vara högst 250 tecken långt och får inte vara `all` eller `ungrouped`. Ansible varnar för namn
med andra tecken än bokstäver, siffror och understreck, som `web-eu`, men namnet fungerar ändå.
Tecknen `*`, `?`, `!`, `&`, `~` och `@` är inte heller tillåtna, eftersom Ansible tolkar dem som
mönster.

## Beskrivning {#inventoryGroupForm-description}

Valfritt. En anteckning för människor som visas i grupplistan. Den skickas inte till Ansible.

## Underordnade grupper {#inventoryGroupForm-children}

Valfritt. Grupper som ingår i den här gruppen. Värdarna i en underordnad grupp hör också till den
här gruppen. En grupp kan inte vara sin egen överordnade grupp.

## Variabler {#inventoryGroupForm-variables}

Valfritt. Variabler för den här gruppen, skrivna som en YAML- eller JSON-mappning:

```yaml
http_port: 8080
ntp_server: ntp.example.com
```

Varje värd i gruppen får dem. En variabel på en värd har företräde framför en gruppvariabel med
samma namn, och en gruppvariabel har företräde framför en inventeringsvariabel. YAML-ankare,
alias och sammanslagningsnycklar accepteras inte.
