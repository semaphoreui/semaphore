---
form: src/components/TerraformInventoryForm.vue
---

# Nový Terraform Workspace

Workspace je inventář šablony Terraform, OpenTofu nebo Terragrunt: určuje workspace, který úloha
vybere po `init`, a klíč, kterým `init` stahuje soukromé moduly. Workspace, který vytvoříte
v šabloně, patří této šabloně a je uveden na její kartě **Workspaces**; workspace, který vytvoříte
na stránce Inventář, nepatří žádné šabloně, dokud ho k některé nepřipojíte. Sdílený workspace také
nepatří žádné šabloně, ale lze k němu připojit několik šablon najednou. Výběrem kteréhokoli z nich
ve formuláři šablony ho k šabloně také připojíte: workspace ze stránky Inventář se stane workspace
této šablony, ke sdílenému se šablona připojí. Úlohy šablony běží v jejím
výchozím workspace, tom, který má zapnutý přepínač **Výchozí**; zapnutím přepínače u jiného
workspace z něj uděláte výchozí. Název workspace otevírá jeho stránku s aliasy a historií stavu.
Stejný dialog upravuje workspace, když ho otevřete tlačítkem s tužkou.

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
sdílené workspaces s názvem `default`.

Dokud název nezadáte, pole se řídí polem **Workspace name**. U workspace, který patří šabloně, je
výchozí název `TEMPLATE - NAME`, tedy název šablony a název workspace; u sdíleného workspace a
u workspace vytvořeného na stránce Inventář je to jen název workspace. Název, který jste zadali,
zůstane beze změny, i když workspace přejmenujete nebo označíte jako sdílený. Chcete-li znovu
získat výchozí název, nechte pole prázdné. Název, který začíná názvem šablony, se v seznamu v této
šabloně zobrazuje bez něj.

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
**Attach existing workspace** v šabloně, tlačítkem pro připojení na stránce Inventář nebo výběrem
workspace ve formuláři šablony. Úlohy
těchto šablon pak běží v jednom workspace a s HTTP backendem Semaphore čtou a zapisují jeden stav.
Workspace, který označíte jako sdílený v šabloně, zůstane k této šabloně připojen.

Sdílení nelze vrátit zpět: políčko zůstane zaškrtnuté a sdílený workspace už nikdy nemůže patřit
jedné šabloně. **Detach** ho odpojí jen od této šablony, ostatním šablonám zůstane. Šablona
nemůže sdílený workspace smazat: smažte ho na stránce Inventář. Semaphore stav nezamyká, proto
nespouštějte úlohy dvou šablon v jednom sdíleném workspace současně.

U workspace jedné šablony nechte políčko prázdné. **Detach** takový workspace jako sdílený
neoznačí: přesune se na stránku Inventář, odkud ho můžete připojit k jiné šabloně.
