---
form: src/components/TerraformInventoryForm.vue
---

# Nový Terraform Workspace

Workspace je inventář šablony Terraform, OpenTofu nebo Terragrunt: určuje workspace, který úloha
vybere po `init`, a klíč, kterým `init` stahuje soukromé moduly. Workspace patří projektu, ne
jedné šabloně: je uveden na stránce Inventář a lze k němu připojit několik šablon pro stejnou
aplikaci, Terraform nebo OpenTofu, najednou. Workspace, který vytvoříte v šabloně, se k této
šabloně připojí a je uveden na její kartě **Workspaces**; workspace, který vytvoříte na stránce
Inventář, není připojen k žádné šabloně, dokud ho k některé nepřipojíte. Výběrem workspace ve
formuláři šablony ho k šabloně také připojíte. Úlohy šablony běží v jejím
výchozím workspace, tom, který má zapnutý přepínač **Výchozí**; zapnutím přepínače u jiného
workspace z něj uděláte výchozí. Název workspace otevírá jeho stránku s aliasy a historií stavu.
Stejný dialog upravuje workspace, když ho otevřete tlačítkem s tužkou.

Úlohy šablon připojených k jednomu workspace běží v tomto workspace a s HTTP backendem Semaphore
čtou a zapisují jeden stav. Semaphore stav nezamyká, proto nespouštějte úlohy dvou šablon
v jednom workspace současně. **Detach** odpojí workspace jen od jedné šablony, ostatním šablonám
zůstane; výchozí workspace šablony odpojit nelze. Šablona nemůže workspace smazat: smažte ho na
stránce Inventář, až k němu nebude připojena žádná šablona.

## Workspace name {#tfWorkspace-inventory}

Název workspace v Terraformu, například `production`. Pole je povinné.

Před plánem Semaphore spustí `workspace select -or-create=true` s tímto názvem, takže se
workspace vytvoří, když ještě neexistuje. Když `workspace list` selže, například proto, že backend
workspaces nepodporuje, Semaphore výběr přeskočí.

Přejmenování workspace ho v Terraformu nepřejmenuje: další úloha vybere, nebo vytvoří, workspace
s novým názvem.

## Display name {#tfWorkspace-name}

Název, pod kterým Semaphore workspace zobrazuje: na stránce Inventář, v seznamu workspaces
šablony, při připojování workspace k šabloně a v seznamu inventářů úlohy. Terraform ho nikdy
nevidí. Zadejte ho, abyste od sebe odlišili workspaces se stejným názvem workspace, například dva
workspaces s názvem `default`.

Dokud název nezadáte, pole se řídí polem **Workspace name**. Název, který jste zadali, zůstane
beze změny, i když workspace přejmenujete. Chcete-li znovu získat výchozí název, tedy název
workspace, nechte pole prázdné. Název, který začíná názvem šablony, jako v `TEMPLATE - NAME`, se
v seznamu v této šabloně zobrazuje bez něj.

## SSH key for private modules {#tfWorkspace-sshKeyId}

Klíč, kterým `init` stahuje moduly ze soukromých repozitářů Git přes SSH. V tomto dialogu je pole
povinné. Seznam nabízí klíče typu **SSH klíč**, **Přihlášení heslem** a **Žádný** z Úložiště
klíčů.

Účinek má pouze **SSH klíč**: Semaphore ho po dobu `init` načte do SSH agenta a Git ho použije
pro zdroje modulů jako `git::ssh://git@example.com/modules/vpc.git`. Klíč typu **Přihlášení
heslem** nepředává Gitu žádné přihlašovací údaje. Když moduly žádný klíč nepotřebují, zvolte
**Žádný**.
