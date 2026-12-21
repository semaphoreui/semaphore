---
form: src/components/RoleMappingForm.vue
---

# Ny mappning

En mappning ger en roll i ett projekt till varje användare som loggar in via en LDAP- eller
OpenID Connect-leverantör och tillhör en grupp där. Semaphore läser användarens grupper vid varje
inloggning via leverantören och tilldelar eller tar bort mappade roller utifrån det, så en
användare som lämnar gruppen förlorar rollen vid nästa inloggning. En mappad roll gör användaren
till projektmedlem. En mappning kan inte redigeras: ta bort den och lägg till en ny.

## Leverantör {#roleMapping-provider}

LDAP-katalogen eller OpenID Connect-leverantören som gruppen kommer från. Listan visar de
leverantörer som är konfigurerade i serverns inställningar. Fältet är obligatoriskt.

Grupperna läses bara när leverantören är konfigurerad för det: en LDAP-leverantör behöver en
gruppsökbas (`group_search_dn`), och en OpenID Connect-leverantör anger det claim som innehåller
grupperna (`groups_claim`). En mappning för en leverantör som senare tas bort från konfigurationen
ligger kvar i listan märkt **Leverantören är inte konfigurerad**.

## Grupp {#roleMapping-group}

Gruppens namn så som leverantören anger det. Fältet är obligatoriskt.

- LDAP: värdet i gruppostens namnattribut, som standard `cn`, till exempel `devops`. En
  fullständig DN som `cn=devops,ou=groups,dc=example,dc=com` kortas ner till sitt `cn`.
- OpenID Connect: ett av värdena i grupp-claimet, precis som leverantören skickar det.

## Projekt {#roleMapping-projectId}

Projektet där rollen tilldelas. Fältet är obligatoriskt. En administratör ser alla projekt; andra
användare ser bara de projekt de är medlemmar i.

## Roll {#roleMapping-role}

Rollen som gruppens medlemmar får i projektet. Fältet är obligatoriskt och blir tillgängligt när
ett projekt har valts. Listan visar det projektets roller, delade roller och inbyggda roller. Om
du väljer ett annat projekt rensas en roll som inte finns där.

En **Owner**-roll som ges via en mappning räknas inte när Semaphore hindrar dig från att ta
bort rollen från projektets sista ägare, eftersom den kan försvinna vid nästa inloggning. Behåll
alltid minst en ägare som lagts till manuellt.
