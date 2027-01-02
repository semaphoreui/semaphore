---
form: src/components/ExecutionEnvironmentForm.vue
---

# Uitvoeringsomgeving

Een container-image met de gereedschappen die de taken nodig hebben, onder een naam. Een sjabloon
kiest een omgeving of neemt de standaard van het project. Sjablonen voor Claude en Codex nemen de
standaard niet. Taken draaien alleen in containers op runners met de Docker- of Kubernetes-executor.

## Naam {#executionEnvironment-name}

De naam van de omgeving in de lijst, uniek in het project. Het veld is verplicht.

## Beschrijving {#executionEnvironment-description}

Waar de omgeving voor dient; staat in de lijst onder de naam.

## Image {#executionEnvironment-image}

Het image waaruit de container van de taak wordt gestart, bijvoorbeeld
`quay.io/ansible/awx-ee:24.6.1`. Het veld is verplicht.

Zonder tag of digest is het image `latest`, dat tussen twee taken kan veranderen; geef dus een
versie op. Een wijziging geldt alleen voor nieuwe taken: een taak houdt het image waarmee hij is
aangemaakt.

## Pull policy {#executionEnvironment-pullPolicy}

Wanneer de runner het image ophaalt: **Always** voor elke taak, **If not present** op de runner, of
**Never**. **As set on the runner** laat de keuze aan de configuratie van de runner. Bij Docker gaat
`always` of `never` in die configuratie voor op dit veld.

Een kopie van een privé-image die al op een gedeelde runner staat, kunnen andere projecten
gebruiken, wat hier ook is gekozen. Stel om dat bij Docker te voorkomen het beleid `always` in de
configuratie van de runner in.

## Registry credential {#executionEnvironment-registryKeyId}

Een sleutel van dit project met login en wachtwoord waarmee de runner inlogt bij het register. Laat
het veld leeg voor een openbaar image.

Als het image naar een ander register gaat, wordt de sleutel gewist, zodat het wachtwoord niet naar
een andere host gaat.
