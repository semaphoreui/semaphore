---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# Editar fuente de NetBox

Una fuente importa los hosts y grupos de un inventario gestionado a partir de los dispositivos y las máquinas virtuales de NetBox. NetBox se lee cada vez que se pulsa Sync, y los hosts y grupos se mantienen alineados con él.

## Nombre {#inventorySourceForm-name}

El nombre de la fuente, se muestra en su tarjeta y junto a los hosts que aporta. El campo es obligatorio.

## Dirección de NetBox {#inventorySourceNetbox-url}

La dirección de NetBox, por ejemplo `https://netbox.example.com`. El campo es obligatorio.

## Token {#inventorySourceNetbox-key}

Una clave de tipo Cadena del almacén de claves. Contiene un token de API de NetBox, basta un token de solo lectura. El campo es obligatorio.

## Qué tomar {#inventorySourceNetbox-include}

Qué registros leer: dispositivos y máquinas virtuales, solo dispositivos o solo máquinas virtuales.

## Filtro {#inventorySourceNetbox-filterAdd}

Condiciones que eligen los registros. Una condición es un parámetro y un valor, que se envían a NetBox tal como están escritos, por ejemplo `status` = `active`. Sirve cualquier parámetro que NetBox conozca, como `has_primary_ip`, `tenant__n` o `cf_env`. Un parámetro repetido toma los registros que coinciden con cualquiera de sus valores, y parámetros distintos acotan la selección juntos. El parámetro `tag` es una excepción: si se repite, el registro debe tener todas las etiquetas. Un parámetro que NetBox no conoce es un error. Vacío significa todos los registros.

## Agrupar por {#inventorySourceNetbox-groupBy}

Los rasgos que crean grupos: `site`, `role`, `platform`, `tenant`, `tag` y los demás de la lista, o una ruta a un campo, por ejemplo `custom_fields.environment`. Un grupo se llama por el rasgo y el valor, por ejemplo `site_dc1`, `role_router` o `environment_prod`. Vacío significa hosts sin grupos.

## Verificar el certificado {#inventorySourceNetbox-verifyCertificate}

Comprueba el certificado de NetBox. Si Semaphore no confía en el certificado, pegue el certificado de su entidad de certificación en el campo de abajo y deje la comprobación activada. Sin la comprobación, alguien en la red puede hacerse pasar por NetBox y obtener el token.

## Certificado de CA {#inventorySourceNetbox-caCert}

El certificado raíz de la entidad de certificación que emitió el certificado de NetBox, en formato PEM. Hace falta cuando el servidor de Semaphore todavía no confía en él. Vacío significa los certificados del sistema.

## Dirección de conexión {#inventorySourceNetbox-address}

Qué dirección de un host pasa a ser `ansible_host`: la principal o la fuera de banda. Un host sin dirección fuera de banda recibe la principal.

## Nombre del host {#inventorySourceNetbox-hostName}

Cómo se llama un host. Por defecto es el nombre del registro. Los registros con el mismo nombre se omiten todos y el nombre se muestra en la tarjeta de la fuente. Un espacio, una coma, un corchete y dos puntos en un nombre se convierten en `_`.

## Ruta del campo {#inventorySourceNetbox-hostNameField}

La ruta al campo del registro que contiene el nombre, por ejemplo `custom_fields.fqdn`. Un registro con el campo vacío recibe el nombre del registro. El campo es obligatorio.

## Escribir la plataforma en ansible_network_os {#inventorySourceNetbox-networkOs}

Escribe en `ansible_network_os` el nombre corto de la plataforma del host. Desactivado por defecto.

## Añadir el contexto de configuración {#inventorySourceNetbox-configContext}

Añade el contexto de configuración del host en la variable `config_context`. Desactivado por defecto.

## Nombres en plural {#inventorySourceNetbox-pluralNames}

Nombra grupos y variables en plural: grupos `sites_dc1` y `device_roles_router`, variables como listas, `sites: [dc1]`. Desactivado por defecto, entonces los grupos son `site_dc1` y `role_router`, y las variables `site: dc1`.

## Nombres de grupo sin prefijo {#inventorySourceNetbox-rawGroupNames}

Nombra un grupo solo con el valor: `router` en lugar de `role_router`. Los grupos de rasgos distintos que reciben el mismo nombre forman un solo grupo. Desactivado por defecto.

## Variables propias {#inventorySourceNetbox-variableAdd}

Añade una variable con el valor de un campo del registro. Indique el nombre, por ejemplo `bgp_asn`, y la ruta, por ejemplo `custom_fields.asn`. El valor puede ser una cadena, un número, una lista o un objeto.

## Comprobar la conexión {#inventorySourceForm-check}

Lee NetBox con los ajustes de la pantalla y no guarda nada. Muestra cuántos hosts y grupos traería una sincronización, los primeros nombres y qué ocurriría con los hosts que ya están en el inventario. Si NetBox lo rechaza, muestra el motivo.

## Sincronizar según una programación {#inventorySourceForm-syncEnabled}

La fuente se sincroniza sin pulsar Sync. Desactívela para pausar la programación, el intervalo se conserva.

## Intervalo {#inventorySourceForm-syncInterval}

Minutos entre el final de una sincronización y la siguiente, de 1 a 525600. Una sincronización manual reinicia el intervalo. Una sincronización fallida se repite después del intervalo.
