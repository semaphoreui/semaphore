---
form: src/components/ExecutionEnvironmentForm.vue
---

# Körningsmiljö

En containeravbildning med de verktyg som uppgifterna behöver, under ett namn. En mall väljer en
miljö eller tar projektets standard. Mallar för Claude och Codex tar inte standarden. Uppgifter körs
i containrar bara på runners med exekveraren för Docker eller Kubernetes.

## Namn {#executionEnvironment-name}

Miljöns namn i listan, unikt i projektet. Fältet är obligatoriskt.

## Beskrivning {#executionEnvironment-description}

Vad miljön är till för; visas i listan under namnet.

## Image {#executionEnvironment-image}

Avbildningen som uppgiftens container startas från, till exempel `quay.io/ansible/awx-ee:24.6.1`.
Fältet är obligatoriskt.

Utan tagg eller digest är avbildningen `latest`, som kan ändras mellan två uppgifter, så ange en
version. En ändring gäller bara nya uppgifter: en uppgift behåller den avbildning den skapades med.

## Pull policy {#executionEnvironment-pullPolicy}

När runnern hämtar avbildningen: **Always** före varje uppgift, **If not present** på runnern, eller
**Never**. **As set on the runner** överlåter valet till runnerns konfiguration. Med Docker gäller
`always` eller `never` i den konfigurationen före det här fältet.

En kopia av en privat avbildning som redan finns på en delad runner kan användas av andra projekt,
oavsett vad som väljs här. För att förhindra det med Docker anger du policyn `always` i runnerns
konfiguration.

## Registry credential {#executionEnvironment-registryKeyId}

En nyckel i projektet med inloggning och lösenord som runnern loggar in på registret med. Lämna
fältet tomt för en offentlig avbildning.

När avbildningen byter register rensas nyckeln, så att lösenordet inte skickas till en annan värd.
