---
form: src/components/TerraformInventoryForm.vue
---

# Ny Terraform-arbetsyta

En arbetsyta är inventeringen för en mall för Terraform, OpenTofu eller Terragrunt: den anger
vilken arbetsyta en uppgift väljer efter `init` samt vilken nyckel `init` använder för att hämta
privata moduler. En arbetsyta tillhör projektet, inte en enskild mall: den listas på sidan
Inventering, och flera mallar skapade för samma app, Terraform eller OpenTofu, kan kopplas till
den samtidigt. En arbetsyta som du skapar i en mall kopplas till den mallen och listas på fliken
**Arbetsytor**; en som du skapar på sidan Inventering är inte kopplad till någon mall förrän du
kopplar den. Att välja en arbetsyta i mallens formulär kopplar den också. Uppgifter från en mall
körs i dess standardarbetsyta, den vars reglage **Standard** är påslaget; slå på reglaget för en
annan arbetsyta för att göra den till standard. Namnet på en arbetsyta öppnar dess sida med alias
och tillståndshistorik. Samma dialogruta redigerar en arbetsyta när du öppnar den med
pennknappen.

Uppgifter från mallar som är kopplade till en arbetsyta körs i den arbetsytan och läser samt
skriver ett gemensamt tillstånd med HTTP-backend i Semaphore. Semaphore låser inte tillståndet, så
kör inte uppgifter från två mallar i samma arbetsyta samtidigt. **Koppla bort** tar bara bort en
arbetsyta från en mall, övriga mallar behåller den; en malls standardarbetsyta kan inte kopplas
bort. En mall kan inte ta bort en arbetsyta: ta bort den på sidan Inventering när ingen mall är
kopplad till den.

## Workspace name {#tfWorkspace-inventory}

Namnet på arbetsytan i Terraform, till exempel `production`. Fältet är obligatoriskt.

Före en plan kör Semaphore `workspace select -or-create=true` med det här namnet, så arbetsytan
skapas om den inte redan finns. Om `workspace list` misslyckas, till exempel för att backend inte
stöder arbetsytor, hoppar Semaphore över valet.

Att byta namn på en arbetsyta byter inte namn på den i Terraform: nästa uppgift väljer eller
skapar en arbetsyta med det nya namnet.

## Display name {#tfWorkspace-name}

Namnet som Semaphore visar för arbetsytan: på sidan Inventering, i en malls lista med arbetsytor,
när du kopplar arbetsytan till en mall och i uppgiftens inventeringslista. Terraform ser det
aldrig. Ange ett visningsnamn för att skilja arbetsytor med samma arbetsytanamn åt, till exempel
två arbetsytor som heter `default`.

Tills du skriver in ett namn följer fältet **Workspace name**. Ett namn som du själv skrivit in
ligger kvar när arbetsytan byter namn. Lämna fältet tomt för att få tillbaka standardnamnet,
alltså arbetsytans namn. Listan i en mall visar ett namn som börjar med mallens namn, som
`MALL - NAMN`, utan det prefixet.

## SSH key for private modules {#tfWorkspace-sshKeyId}

Nyckeln som `init` använder för att ladda ner moduler från privata Git-kodarkiv över SSH. Fältet
är obligatoriskt i den här dialogrutan. Listan erbjuder nycklar av typen **SSH-nyckel**,
**Inloggning med lösenord** och **Ingen** från nyckelarkivet.

Endast en **SSH-nyckel** har effekt: Semaphore laddar in den i en SSH-agent under `init`, och Git
använder den för modulkällor som `git::ssh://git@example.com/modules/vpc.git`. En nyckel av typen
**Inloggning med lösenord** skickar inga inloggningsuppgifter till Git. Välj **Ingen** när
modulerna inte behöver någon nyckel.
