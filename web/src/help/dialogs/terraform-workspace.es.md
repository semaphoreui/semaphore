---
form: src/components/TerraformInventoryForm.vue
---

# Nuevo Terraform Workspace

Un workspace es el inventario de una plantilla de Terraform, OpenTofu o Terragrunt: indica el
workspace que una tarea selecciona después de `init`, y la clave con la que `init` descarga los
módulos privados. Un workspace pertenece al proyecto, no a una sola plantilla: aparece en la página
Inventario, y se le pueden vincular a la vez varias plantillas creadas para la misma aplicación,
Terraform u OpenTofu. Un workspace que crea en una plantilla queda vinculado a esa plantilla y
aparece en su pestaña **Workspaces**; uno que crea en la página Inventario no está vinculado a
ninguna plantilla hasta que lo vincule a una. Al elegir un workspace en el formulario de una
plantilla también queda vinculado. Las tareas de una plantilla se ejecutan en su
workspace predeterminado, el que tiene activado el interruptor **Default**; active el interruptor
de otro workspace para convertirlo en el predeterminado. El nombre de un workspace abre su página
con los alias y el historial del estado. El mismo diálogo edita un workspace cuando lo abre con el
botón del lápiz.

Las tareas de las plantillas vinculadas a un mismo workspace se ejecutan en ese workspace y, con
el backend HTTP de Semaphore, leen y escriben un mismo estado. Semaphore no bloquea el estado, así
que no ejecute tareas de dos plantillas en un mismo workspace al mismo tiempo. **Detach** quita un
workspace solo de una plantilla; las demás plantillas lo conservan. El workspace predeterminado de
una plantilla no se puede desvincular. Una plantilla no puede eliminar un workspace: elimínelo en
la página Inventario cuando ya no tenga ninguna plantilla vinculada.

## Workspace name {#tfWorkspace-inventory}

El nombre del workspace de Terraform, por ejemplo `production`. El campo es obligatorio.

Antes de un plan, Semaphore ejecuta `workspace select -or-create=true` con este nombre, de modo que
el workspace se crea cuando todavía no existe. Cuando `workspace list` falla, por ejemplo porque el
backend no admite workspaces, Semaphore omite la selección.

Renombrar un workspace no lo renombra en Terraform: la siguiente tarea selecciona, o crea, un
workspace con el nuevo nombre.

## Display name {#tfWorkspace-name}

El nombre que Semaphore muestra para el workspace: en la página Inventario, en la lista de
workspaces de una plantilla, al vincular el workspace a una plantilla y en la lista de inventarios
de una tarea. Terraform nunca lo ve. Indique uno para distinguir workspaces con el mismo nombre de
workspace, por ejemplo dos workspaces llamados `default`.

Hasta que escriba un nombre, el campo sigue a **Workspace name**. Un nombre que haya escrito se
conserva tal cual cuando el workspace se renombra. Deje el campo vacío para volver a obtener el
nombre predeterminado, el nombre del workspace. En la lista de una plantilla, un nombre que
empieza por el nombre de esa plantilla, como en `TEMPLATE - NAME`, se muestra sin él.

## SSH key for private modules {#tfWorkspace-sshKeyId}

La clave que usa `init` para descargar módulos de repositorios Git privados por SSH. El campo es
obligatorio en este diálogo. La lista ofrece las claves del tipo **Clave SSH**, **Iniciar sesión
con contraseña** y **Ninguno** del Almacén de Claves.

Solo una **Clave SSH** tiene efecto: Semaphore la carga en un agente SSH mientras dura `init`, y Git
la usa para orígenes de módulos como `git::ssh://git@example.com/modules/vpc.git`. Una clave del
tipo **Iniciar sesión con contraseña** no pasa ninguna credencial a Git. Elija **Ninguno** cuando
los módulos no necesiten ninguna clave.
