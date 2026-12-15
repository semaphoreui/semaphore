---
form: src/components/TerraformInventoryForm.vue
---

# Nový Terraform Workspace

Workspace je inventář šablony Terraform, OpenTofu nebo Terragrunt: určuje workspace, který úloha
vybere po `init`, a klíč, kterým `init` stahuje soukromé moduly. Workspace, který vytvoříte
v šabloně, patří této šabloně a je uveden nad jejím stavem; workspace, který vytvoříte na stránce
Inventář, nepatří žádné šabloně, dokud ho k některé nepřipojíte. Sdílený workspace také nepatří
žádné šabloně, ale lze k němu připojit několik šablon najednou.
Úlohy šablony běží v jejím výchozím workspace, tom označeném zaškrtnutím; **Make default** ho
změní. Stejný dialog upravuje workspace, když ho otevřete tlačítkem s tužkou.

## Workspace name {#tfWorkspace-inventory}

Název workspace v Terraformu, například `production`. Pole je povinné.

Před plánem Semaphore spustí `workspace select -or-create=true` s tímto názvem, takže se
workspace vytvoří, když ještě neexistuje. Když `workspace list` selže, například proto, že backend
workspaces nepodporuje, Semaphore výběr přeskočí.

Semaphore ukládá workspace, který patří šabloně, jako `TEMPLATE - NAME`, tedy název šablony a
tento název. Sdílený workspace a workspace vytvořený na stránce Inventář se ukládají jen pod
tímto názvem. Uložený název je ten, který uvidíte na stránce Inventář a při připojování workspace
k šabloně. Přejmenování workspace ho v Terraformu nepřejmenuje: další úloha vybere, nebo vytvoří,
workspace s novým názvem.

## SSH key for private modules {#tfWorkspace-sshKeyId}

Klíč, kterým `init` stahuje moduly ze soukromých repozitářů Git přes SSH. V tomto dialogu je pole
povinné. Seznam nabízí klíče typu **SSH klíč**, **Přihlášení heslem** a **Žádný** z Úložiště
klíčů.

Účinek má pouze **SSH klíč**: Semaphore ho po dobu `init` načte do SSH agenta a Git ho použije
pro zdroje modulů jako `git::ssh://git@example.com/modules/vpc.git`. Klíč typu **Přihlášení
heslem** nepředává Gitu žádné přihlašovací údaje. Když moduly žádný klíč nepotřebují, zvolte
**Žádný**.

## Shared {#tfWorkspace-shared}

Označí workspace jako sdílený. Sdílený workspace nepatří žádné šabloně a lze k němu připojit
několik šablon projektu pro stejnou aplikaci, Terraform nebo OpenTofu, najednou: volbou
**Attach existing workspace** v šabloně nebo tlačítkem pro připojení na stránce Inventář. Úlohy
těchto šablon pak běží v jednom workspace a s HTTP backendem Semaphore čtou a zapisují jeden stav.
Workspace, který označíte jako sdílený v šabloně, zůstane k této šabloně připojen.

Sdílení nelze vrátit zpět: políčko zůstane zaškrtnuté a sdílený workspace už nikdy nemůže patřit
jedné šabloně. **Detach** ho odpojí jen od této šablony, ostatním šablonám zůstane. Šablona
nemůže sdílený workspace smazat: smažte ho na stránce Inventář. Semaphore stav nezamyká, proto
nespouštějte úlohy dvou šablon v jednom sdíleném workspace současně.

U workspace jedné šablony nechte políčko prázdné. **Detach** takový workspace jako sdílený
neoznačí: přesune se na stránku Inventář, odkud ho můžete připojit k jiné šabloně.
