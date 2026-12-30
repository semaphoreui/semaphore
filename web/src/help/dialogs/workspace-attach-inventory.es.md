---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Vincula a esta plantilla un workspace que ya existe en el proyecto, de modo que aparezca entre los
workspaces de la plantilla con su estado y sus alias. Un workspace puede estar vinculado a varias
plantillas a la vez: permanece en las demás plantillas a las que está vinculado y en la página
Inventario. Vincularlo no lo convierte en el workspace predeterminado: las tareas
se siguen ejecutando en el workspace predeterminado hasta que active el interruptor **Default** de
este workspace.

## Workspace {#workspaceSelect-inventoryId}

El workspace que se va a vincular. El campo es obligatorio. La lista muestra los workspaces del
proyecto creados para la aplicación de esta plantilla (Terraform, OpenTofu o Terragrunt) que aún
no están vinculados a esta plantilla, tengan o no otras plantillas vinculadas.

El workspace conserva su nombre, su clave y su estado. **Detach** lo vuelve a quitar de esta
plantilla: permanece en las demás plantillas y en la página Inventario.
