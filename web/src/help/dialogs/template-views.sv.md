---
form: src/components/EditViewsForm.vue
---

# Redigera vyer

Vyer är flikarna ovanför listan med uppgiftsmallar. En vy visar de mallar som du har lagt i den,
eller alla mallar i projektet. Dialogrutan sparar varje ändring direkt: det finns ingen
Spara-knapp för hela dialogrutan. Dra en vy i handtaget för att ändra ordningen på flikarna.

## Titel {#viewsForm-title}

Flikens namn. Skriv in det och bekräfta med bocken bredvid fältet; krysset återställer den sparade
titeln. En ny vy sparas när den har en titel och du bekräftar den eller ändrar någon av dess
inställningar. Om du stänger dialogrutan sparas inte en titel som du inte har bekräftat.

Kugghjulet öppnar vyns inställningar under titeln.

## Ta bort {#viewsForm-viewDelete}

Papperskorgsikonen tar bort vyn omedelbart utan bekräftelse. Mallarna i vyn tas inte bort: de
ligger kvar i projektet och tillhör inte längre någon vy.

## Type {#viewsForm-type}

Vilka mallar fliken visar:

- **Custom**: de mallar vars fält **Vy** i malldialogen pekar på den här vyn. Detta är
  standardvalet.
- **All**: alla mallar i projektet, oavsett vilken vy de tillhör.

En medlem ser bara de mallar som medlemmen har behörighet att se, oavsett vy.

## Sort by {#viewsForm-sortColumn}

Kolumnen som mallarna på fliken sorteras efter; **Namn** är det enda alternativet. En flik utan
inställning sorteras också efter namn, så fältet har betydelse tillsammans med **Reverse**.

## Reverse {#viewsForm-sortReverse}

Sorterar fliken i fallande ordning. Fungerar bara när **Sort by** är angivet.

## Hidden {#viewsForm-hidden}

Döljer fliken för medlemmar som inte kan hantera projektets resurser. De som kan det ser den
fortfarande, överstruken. Att dölja en flik döljer inte dess mallar: en vy av typen **All** visar
dem ändå.

## Show task counts {#viewsForm-showTemplateStats}

Visar på fliken hur många av dess mallar som befinner sig i respektive tillstånd, som en bricka
med färgade segment: grönt för en senaste uppgift som lyckades, rött för en som misslyckades,
grått för en stoppad uppgift eller en mall som aldrig har startats, orange för en uppgift som
väntar på bekräftelse och blått för en köad eller pågående uppgift. Avstängt som standard, och
antalen beräknas bara för de vyer som har alternativet påslaget.

## Lägg till vy {#viewsForm-add}

Lägger till en vy sist i listan med en tom titel att fylla i.
