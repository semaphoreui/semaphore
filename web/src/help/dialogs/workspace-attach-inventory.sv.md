---
form: src/components/InventorySelectForm.vue
---

# Välj arbetsyta att koppla

Kopplar en arbetsyta som redan finns i projektet till den här mallen, så att den visas bland
mallens arbetsytor tillsammans med sitt tillstånd och sina alias. En arbetsyta kan vara kopplad
till flera mallar samtidigt: den ligger kvar i de andra mallar den är kopplad till och på sidan
Inventering. Att koppla den gör den inte till standardarbetsyta: uppgifter fortsätter att köras i
standardarbetsytan tills du slår på reglaget **Standard** för den här.

## Workspace {#workspaceSelect-inventoryId}

Arbetsytan som ska kopplas. Fältet är obligatoriskt. Listan visar de arbetsytor i projektet som
skapats för den här mallens app (Terraform, OpenTofu eller Terragrunt) och ännu inte är kopplade
till den här mallen, oavsett om andra mallar är kopplade till dem.

Arbetsytan behåller sitt namn, sin nyckel och sitt tillstånd. **Koppla bort** tar bort den från
den här mallen igen: den ligger kvar i de andra mallarna och på sidan Inventering.
