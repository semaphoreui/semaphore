---
form: src/components/TemplateSelectForm.vue
---

# Choose workspace to attach

Vincula este workspace a una plantilla, de modo que aparezca entre los workspaces de la plantilla
con su estado y sus alias. Un workspace se puede vincular a varias plantillas a la vez y
permanece en la página Inventario, esté vinculado a lo que esté. Vincularlo no lo convierte en el
workspace predeterminado de la plantilla: para ello, abra la plantilla y active el interruptor
**Default** del workspace.

## Template {#inventoryAttach-templateId}

La plantilla a la que vincular el workspace. El campo es obligatorio. La lista muestra las
plantillas del proyecto creadas para la misma aplicación que el workspace, Terraform u OpenTofu.
El servidor rechaza una plantilla a la que el workspace ya está vinculado.

El workspace conserva su nombre, su clave y su estado. Para quitarlo más tarde de una plantilla,
pulse **Detach** en esa plantilla: el workspace permanece en las demás plantillas y en la página
Inventario. El workspace predeterminado de una plantilla no se puede desvincular.
