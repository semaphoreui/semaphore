---
form: src/components/EnvironmentForm.vue, src/components/SecretStorageForm.vue, src/components/SecretStorageSyncOptionsForm.vue
skip: varGroup-name, varGroup-secretStorageId, varGroup-secretStorageKeyPrefix, varGroup-extraVarsJson, varGroup-extraVarsYaml, varGroup-varName, varGroup-varType, varGroup-varValue, varGroup-envName, varGroup-envValue, varGroup-syncEnabled, varGroup-secretVarName, varGroup-secretVarValue, varGroup-secretEnvName, varGroup-secretEnvValue, secretStorage-name, secretStorage-vaultURL, secretStorage-vaultMount, secretStorage-vaultNamespace, secretStorage-vaultToken, secretStorage-vaultTokenSource, secretStorage-dvlsInsecureTls, secretStorage-dvlsKey, secretStorage-dvlsAppKey, secretStorage-dvlsSecret, secretStorage-dvlsEnv, secretStorage-awsRegion, secretStorage-awsEndpointURL, secretStorage-awsUseIamRole, secretStorage-awsAccessKeyId, secretStorage-awsSecretKey, secretStorage-awsSecretKeySource, secretStorage-azureVaultURL, secretStorage-azureTenantId, secretStorage-azureClientId, secretStorage-azureClientSecret, secretStorage-azureClientSecretSource, secretStorage-readonly, secretStorage-syncEnabled
---

# Synkroniseringssökvägar

Sökvägarna i en hemlighetslagring som Semaphore importerar hemligheter från, och hur ofta det sker
automatiskt. När dialogrutan öppnas från en hemlighetslagring fyller importen projektets
nyckelarkiv; när den öppnas från en variabelgrupp fyller den den gruppen. Det du ändrar här
behålls när du klickar på **Stäng** och sparas tillsammans med lagringen eller gruppen när du
klickar på **Spara**.

## Auto-sync interval {#varGroupSync-syncInterval}

Visas när dialogrutan öppnas från en variabelgrupp.

Hur ofta gruppen importeras automatiskt, i minuter. Standardvärdet `0` stänger av automatisk
import: gruppen importeras då bara när du klickar på dess synkroniseringsknapp på sidan
Variabelgrupper.

Servern kontrollerar en gång i minuten och importerar när intervallet har löpt ut sedan senaste
försöket, oavsett om det lyckades eller inte; den första kontrollen efter att du har angett ett
intervall importerar direkt. En misslyckad import provas igen efter nästa intervall.

## Auto-sync interval {#secretStorageSync-syncInterval}

Visas när dialogrutan öppnas från en hemlighetslagring.

Hur ofta lagringen importeras automatiskt, i minuter. Standardvärdet `0` stänger av automatisk
import: lagringen importeras då bara när du klickar på dess synkroniseringsknapp på fliken
**Lagringar** i nyckelarkivet.

Servern kontrollerar en gång i minuten och importerar när intervallet har löpt ut sedan senaste
försöket, oavsett om det lyckades eller inte; den första kontrollen efter att du har angett ett
intervall importerar direkt. En misslyckad import provas igen efter nästa intervall.

## Sökväg {#secretStorageSync-path}

Visas på varje rad i listan. Lägg till en rad med **Lägg till sökväg**.

En sökväg i lagringen att importera hemligheter från, skriven på det sätt lagringen anger den.
Varje rad är en sökväg; importen läser samtliga.

## separator {#secretStorageSync-separator}

Visas på varje rad i listan. Valfritt.

En avgränsare som importen av den här sökvägen använder. Lämna fältet tomt om namnen i din
lagring inte behöver någon.

## prefix {#secretStorageSync-prefix}

Visas på varje rad i listan. Valfritt.

Ett prefix som importen av den här sökvägen använder. Lämna fältet tomt om de importerade
hemligheterna inte behöver något.

## Ta bort sökväg {#secretStorageSync-removePath}

Visas på varje rad i listan.

Tar bort sökvägen från listan. Ändringen börjar gälla när lagringen eller gruppen sparas.

## Lägg till sökväg {#secretStorageSync-addPath}

Lägger till en tom rad i listan. Tills det finns minst en sökväg anger dialogrutan att inga
synkroniseringssökvägar har angetts, och synkroniseringsknappen för lagringen eller gruppen
förblir inaktiverad.
