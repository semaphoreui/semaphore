---
form: src/components/InventorySelectForm.vue
---

# Choose workspace to attach

Vincula a esta plantilla un workspace que ya existe en el proyecto, de modo que aparezca entre los
workspaces de la plantilla con su estado y sus alias. Un workspace no compartido pertenece a una
sola plantilla a la vez: una vez vinculado, desaparece de la página Inventario. Un workspace
compartido puede estar vinculado a varias plantillas a la vez: permanece en las demás plantillas
y en la página Inventario. Vincularlo no lo convierte en el workspace predeterminado: las tareas
se siguen ejecutando en el workspace predeterminado hasta que active el interruptor **Default** de
este workspace.

## Workspace {#workspaceSelect-inventoryId}

El workspace que se va a vincular. El campo es obligatorio. La lista muestra los workspaces del
proyecto creados para la aplicación de esta plantilla (Terraform, OpenTofu o Terragrunt) que no
pertenecen a ninguna plantilla: los creados en la página Inventario o quitados de su plantilla con
**Detach**, y los compartidos que aún no están vinculados a esta plantilla. Un workspace que
pertenece a otra plantilla no aparece en la lista: pulse primero **Detach** en su plantilla, o
marque **Shared** en su diálogo.

El workspace conserva su nombre, su clave y su estado. **Detach** lo vuelve a quitar de esta
plantilla: un workspace compartido permanece en las demás plantillas; cualquier otro vuelve a la
página Inventario.
