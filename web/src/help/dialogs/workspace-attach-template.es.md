---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Vincula este workspace a una plantilla, de modo que aparezca entre los workspaces de la plantilla
con su estado y sus alias. Un workspace que no es compartido pertenece a una sola plantilla a la
vez: una vez vinculado, sale de la página Inventario y se gestiona en la plantilla. Un workspace
compartido, marcado como **Shared** en la lista, se puede vincular a varias plantillas a la vez y
permanece en la página Inventario. Vincularlo no lo convierte en el workspace predeterminado de la
plantilla: para ello, abra la plantilla y active el interruptor **Default** del workspace.

## Template {#inventoryAttach-templateId}

La plantilla a la que vincular el workspace. El campo es obligatorio. La lista muestra las
plantillas del proyecto creadas para la misma aplicación que el workspace, Terraform u OpenTofu.
El servidor rechaza una plantilla a la que un workspace compartido ya está vinculado.

El workspace conserva su nombre, su clave y su estado. Para quitarlo más tarde de una plantilla,
pulse **Detach** en esa plantilla: un workspace que no es compartido vuelve a la página
Inventario, uno compartido permanece en las demás plantillas. El workspace predeterminado de una
plantilla no se puede desvincular.
