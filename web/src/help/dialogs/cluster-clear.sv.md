---
form: src/views/Cluster.vue
---

# Rensa uppgifter från Redis

Noderna i ett kluster delar uppgiftspoolens tillstånd i Redis: vilka uppgifter som väntar, vilka
som körs och vilken nod som äger respektive uppgift. Den här dialogrutan tar bort de markerade
postgrupperna från Redis för att återhämta ett kluster som har fastnat, till exempel när en
slutförd uppgift fortfarande visas som pågående. Ingenting tas bort från databasen: uppgifterna
behåller sin status, sin logg och sin historik.

Oavsett vad du markerar släpper varje nod också uppgifterna den håller i minnet och läser in dem
på nytt från Redis och databasen. Endast **Kö** är markerad när dialogrutan öppnas; markera bara
de grupper som har fastnat. Resultatet visar hur många poster som togs bort.

## Kö {#clusterClearDialog-queue}

Uppgifterna som väntar på att en nod ska starta dem. Rensade uppgifter startas inte: de ligger
kvar i databasen med statusen Väntar. Stoppa dem eller kör deras mallar igen.

## Körs {#clusterClearDialog-running}

Uppgifterna som klustret räknar som pågående. Rensningen stoppar dem inte: en uppgift fortsätter
att köras på sin runner. Men klustret tappar spårningen av den: uppgiften räknas inte längre mot
gränserna för parallella uppgifter på servern och dess runner, så fler uppgifter kan starta än
gränserna tillåter, och en uppgift som en runner ännu inte har plockat upp lämnas inte längre ut
till den.

## Aktiva per projekt {#clusterClearDialog-active}

De oavslutade uppgifterna för varje projekt. De upprätthåller projektets gräns för parallella
uppgifter och hindrar en andra uppgift för en mall från att starta medan en körs, när mallen inte
tillåter parallella uppgifter. Rensa den här gruppen om ett projekts uppgifter väntar i evighet
bakom uppgifter som redan är klara. Uppgifter som körs i det ögonblicket räknas inte längre, så
nya uppgifter i projektet kan starta parallellt med dem.

## Alias {#clusterClearDialog-aliases}

De slumpmässiga namn som uppgifter för Terraform, OpenTofu och Terragrunt får under sin livstid,
mappade till uppgiften. En pågående uppgift når sitt tillstånd för Terraform på servern via det
här namnet: efter rensning kan en pågående uppgift för dessa appar inte längre hittas med det.

## Anspråk {#clusterClearDialog-claims}

Vilken nod som äger respektive uppgift. En nod förnyar anspråken för sina uppgifter varje minut;
ett anspråk som inte förnyas går ut efter fem minuter. En uppgift utan anspråk räknas som
övergiven: en uppgift som ännu inte har nått en runner läggs tillbaka i kön för en annan nod, och
en uppgift som en runner redan kör får slutföras där.

## Körningsfält {#clusterClearDialog-runtimeFields}

Detaljerna för varje uppgift som databasen inte lagrar: användaren som startade den, versionen den
startades med, dess alias, dess runner och dess status samt projektet för varje uppgift. Utan dem
visar en nod som inte startade uppgiften mindre information om den, och rensningen av övergivna
uppgifter hoppar över en pågående uppgift så att en fastnad post inte längre tas bort automatiskt.
