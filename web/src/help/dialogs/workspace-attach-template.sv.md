---
form: src/components/TemplateSelectForm.vue
---

# Välj arbetsyta att koppla

Kopplar den här arbetsytan till en mall, så att den visas bland mallens arbetsytor tillsammans med
sitt tillstånd och sina alias. En arbetsyta kan vara kopplad till flera mallar samtidigt, och den
ligger kvar på sidan Inventering oavsett vad den är kopplad till. Att koppla den gör den inte till
mallens standardarbetsyta: öppna mallen och slå på reglaget **Standard** på arbetsytan för det.

## Template {#inventoryAttach-templateId}

Mallen som arbetsytan ska kopplas till. Fältet är obligatoriskt. Listan visar de mallar i
projektet som skapats för samma app som arbetsytan, Terraform eller OpenTofu. Servern avvisar en
mall som arbetsytan redan är kopplad till.

Arbetsytan behåller sitt namn, sin nyckel och sitt tillstånd. För att ta bort den från en mall
senare klickar du på **Koppla bort** i den mallen: arbetsytan ligger kvar i de andra mallarna och
på sidan Inventering. En malls standardarbetsyta kan inte kopplas bort.
