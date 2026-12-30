---
form: src/components/InventoryHostForm.vue
---

# Redigera värd

En värd i en hanterad inventering. En uppgift som använder inventeringen körs på de värdar som är
påslagna i värdlistan.

En värd som importeras från en inventeringskälla hanteras av den källan. Dess namn och variabler
är skrivskyddade och uppdateras vid varje synkronisering. Beskrivningen, grupper som inte är
importerade och reglaget Aktiverad kan fortfarande redigeras.

## Namn {#inventoryHostForm-name}

Namnet som Ansible känner igen värden på, och adressen som Ansible ansluter till om inte
variablerna anger `ansible_host`. Fältet är obligatoriskt. Ett namn är unikt inom sin inventering
och skiftläge spelar roll: `web1` och `Web1` är två olika värdar. Det får inte innehålla
mellanslag, kommatecken, hakparenteser eller kolon och får vara högst 250 tecken långt.

## Beskrivning {#inventoryHostForm-description}

Valfritt. En anteckning för människor som visas i värdlistan. Den skickas inte till Ansible.

## Grupper {#inventoryHostForm-groups}

Valfritt. De grupper som den här värden tillhör. En värd kan ingå i flera grupper. Grupper skapas
på fliken Grupper.

## Variabler {#inventoryHostForm-variables}

Valfritt. Variabler för den här värden, skrivna som en YAML- eller JSON-mappning:

```yaml
ansible_host: 10.0.0.11
ansible_port: 2222
```

En variabel på värden har företräde framför en inventeringsvariabel med samma namn. YAML-ankare,
alias och sammanslagningsnycklar accepteras inte.
