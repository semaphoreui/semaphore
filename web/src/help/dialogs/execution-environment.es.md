---
form: src/components/ExecutionEnvironmentForm.vue
---

# Entorno de ejecución

Una imagen de contenedor con las herramientas que necesitan las tareas, bajo un nombre. Una
plantilla elige un entorno o toma el predeterminado del proyecto. Las plantillas de Claude y Codex
no toman el predeterminado. Las tareas se ejecutan en contenedores solo en ejecutores con Docker o
Kubernetes.

## Nombre {#executionEnvironment-name}

El nombre del entorno en la lista, único en el proyecto. El campo es obligatorio.

## Descripción {#executionEnvironment-description}

Para qué sirve el entorno; se muestra en la lista bajo su nombre.

## Image {#executionEnvironment-image}

La imagen desde la que se inicia el contenedor de la tarea, por ejemplo
`quay.io/ansible/awx-ee:24.6.1`. El campo es obligatorio.

Sin etiqueta ni digest la imagen es `latest`, que puede cambiar entre dos tareas; indique una
versión. Un cambio solo afecta a las tareas nuevas: una tarea conserva la imagen con la que se creó.

## Pull policy {#executionEnvironment-pullPolicy}

Cuándo descarga el ejecutor la imagen: **Always** antes de cada tarea, **If not present** en el
ejecutor, o **Never**. **As set on the runner** deja la elección a la configuración del ejecutor.
Con Docker, `always` o `never` en esa configuración prevalece sobre este campo.

Otros proyectos pueden usar la copia de una imagen privada que ya está en un ejecutor compartido,
sea cual sea la opción elegida aquí. Para evitarlo en Docker, establezca la política `always` en la
configuración del ejecutor.

## Registry credential {#executionEnvironment-registryKeyId}

Una clave de este proyecto con usuario y contraseña con la que el ejecutor entra en el registro.
Deje el campo vacío para una imagen pública.

Cuando la imagen pasa a otro registro, la clave se borra para que la contraseña no llegue a otro
host.
