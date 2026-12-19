---
form: src/components/TerraformInventoryForm.vue
---

# Nuevo Terraform Workspace

Un workspace es el inventario de una plantilla de Terraform, OpenTofu o Terragrunt: indica el
workspace que una tarea selecciona después de `init`, y la clave con la que `init` descarga los
módulos privados. Un workspace que crea en una plantilla pertenece a esa plantilla y aparece en su
pestaña **Workspaces**; uno que crea en la página Inventario no pertenece a ninguna plantilla
hasta que lo vincule a una. Un workspace compartido tampoco pertenece a ninguna plantilla, pero se
le pueden vincular varias plantillas a la vez. Al elegir cualquiera de los dos en el formulario de
una plantilla también queda vinculado: el de la página Inventario pasa a pertenecer a esa
plantilla, y al compartido se le vincula la plantilla. Las tareas de una plantilla se ejecutan en su
workspace predeterminado, el que tiene activado el interruptor **Default**; active el interruptor
de otro workspace para convertirlo en el predeterminado. El nombre de un workspace abre su página
con los alias y el historial del estado. El mismo diálogo edita un workspace cuando lo abre con el
botón del lápiz.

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
workspace, por ejemplo dos workspaces compartidos llamados `default`.

Hasta que escriba un nombre, el campo sigue a **Workspace name**. Para un workspace que pertenece
a una plantilla, el valor predeterminado es `TEMPLATE - NAME`, el nombre de la plantilla y el
nombre del workspace; para un workspace compartido y para uno creado en la página Inventario es
solo el nombre del workspace. Un nombre que haya escrito se conserva tal cual cuando el workspace
se renombra o se comparte. Deje el campo vacío para volver a obtener el nombre predeterminado. En
la lista de una plantilla, un nombre que empieza por el nombre de esa plantilla se muestra sin él.

## SSH key for private modules {#tfWorkspace-sshKeyId}

La clave que usa `init` para descargar módulos de repositorios Git privados por SSH. El campo es
obligatorio en este diálogo. La lista ofrece las claves del tipo **Clave SSH**, **Iniciar sesión
con contraseña** y **Ninguno** del Almacén de Claves.

Solo una **Clave SSH** tiene efecto: Semaphore la carga en un agente SSH mientras dura `init`, y Git
la usa para orígenes de módulos como `git::ssh://git@example.com/modules/vpc.git`. Una clave del
tipo **Iniciar sesión con contraseña** no pasa ninguna credencial a Git. Elija **Ninguno** cuando
los módulos no necesiten ninguna clave.

## Shared {#tfWorkspace-shared}

Comparte el workspace. Un workspace compartido no pertenece a ninguna plantilla, y se le pueden
vincular a la vez varias plantillas del proyecto creadas para la misma aplicación, Terraform u
OpenTofu: con **Attach existing workspace** en una plantilla, con el botón de vincular de la
página Inventario, o eligiendo el workspace en el formulario de una plantilla.
Las tareas de esas plantillas se ejecutan entonces en un mismo workspace y, con
el backend HTTP de Semaphore, leen y escriben un mismo estado. Un workspace que comparte en una
plantilla sigue vinculado a esa plantilla.

Compartir no se puede deshacer: la casilla queda marcada y un workspace compartido nunca puede
volver a pertenecer a una sola plantilla. **Detach** lo quita solo de esta plantilla; las demás
plantillas lo conservan. Una plantilla no puede eliminar un workspace compartido: elimínelo en la
página Inventario. Semaphore no bloquea el estado, así que no ejecute tareas de dos plantillas en
un mismo workspace compartido al mismo tiempo.

Deje la casilla sin marcar para un workspace de una sola plantilla. **Detach** no comparte un
workspace así: pasa a la página Inventario, desde donde puede vincularlo a otra plantilla.
