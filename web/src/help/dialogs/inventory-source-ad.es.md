---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Editar fuente de Active Directory

Una fuente importa los hosts y grupos de un inventario gestionado desde las cuentas de equipo de un dominio de Active Directory. El dominio se lee cada vez que se pulsa Sync, y los hosts y grupos se mantienen en línea con él.

## Nombre {#inventorySourceForm-name}

El nombre de la fuente, se muestra en su tarjeta y junto a los hosts que aporta. El campo es obligatorio.

## Controladores de dominio {#inventorySourceAd-servers}

Los nombres DNS completos de los controladores de dominio, por ejemplo `dc01.corp.example.com`. Pulse Enter después de cada nombre. El nombre debe ser uno de los del certificado del controlador, así que el nombre del dominio o una dirección IP normalmente no funcionan. Se puede añadir un puerto: `dc01.corp.example.com:636`. Los controladores se prueban en el orden indicado, el siguiente cuando el anterior no responde. El campo es obligatorio.

## Cuenta {#inventorySourceAd-key}

Una clave de tipo Iniciar sesión con contraseña del Almacén de Claves. Contiene una cuenta de dominio normal que puede leer cuentas de equipo. El nombre de usuario debe incluir el dominio: `svc@corp.example.com` o `CORP\svc`. El campo es obligatorio.

## Carpetas {#inventorySourceAd-searchBases}

Los nombres distinguidos de las unidades organizativas que se leen, por ejemplo `OU=Servers,DC=corp,DC=example,DC=com`. También se leen los equipos de las carpetas interiores. Cada carpeta se convierte en un grupo y las carpetas interiores en grupos hijos, con el nombre de la ruta, por ejemplo `servers_web`. Vacío significa todo el dominio.

## Conexión a servidores Windows {#inventorySourceAd-windowsConnection}

Qué variables de conexión reciben los hosts Windows. WinRM (5985) establece `ansible_connection: winrm`, el puerto 5985 y NTLM. SSH establece `ansible_connection: ssh` con el shell `cmd`. No establecer no escribe nada, defina las variables usted mismo en un grupo o en un host. Los hosts que no son Windows no reciben ninguna. El nombre de usuario y la contraseña para los servidores se toman de «Credenciales de Usuario» del inventario.

## Cifrado {#inventorySourceAd-encryption}

LDAPS se conecta al puerto 636. StartTLS se conecta al puerto 389 y después activa el cifrado. Use StartTLS cuando el puerto 636 esté cerrado. No es posible una conexión sin cifrado.

## Certificado de CA {#inventorySourceAd-caCert}

El certificado raíz de la entidad de certificación del dominio, en formato PEM. Hace falta cuando el servidor de Semaphore todavía no confía en él. Vacío significa los certificados del sistema. En un equipo del dominio, `certutil -ca.cert root.cer` lo guarda. Después, `certutil -encode root.cer root.pem` lo convierte a PEM.

## Incluir equipos deshabilitados {#inventorySourceAd-includeDisabled}

También importa las cuentas de equipo que están deshabilitadas en el directorio. Está desactivado por defecto.

## Filtro {#inventorySourceAd-filter}

Un filtro LDAP que elige los registros. El valor por defecto es `(objectCategory=computer)`. Para tomar solo servidores, use `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Atributo del nombre de host {#inventorySourceAd-hostNameAttribute}

El campo del directorio del que se toma el nombre del host. El valor por defecto es `dNSHostName`. Un registro con valor vacío se omite.

## Atributos adicionales {#inventorySourceAd-extraAttributes}

Más campos del directorio que se copian a variables del host como `ad_<nombre>`. Por ejemplo, `description` se convierte en `ad_description`.

## Comprobar la conexión {#inventorySourceForm-check}

Lee el directorio con los ajustes de la pantalla y no guarda nada. Muestra cuántos hosts y grupos traería una sincronización, los primeros nombres y qué pasaría con los hosts que ya están en el inventario. Si el directorio rechaza la conexión, muestra el motivo.

## Sincronizar según una programación {#inventorySourceForm-syncEnabled}

La fuente se sincroniza sin pulsar Sync. Desactívela para pausar la programación, el intervalo se conserva.

## Intervalo {#inventorySourceForm-syncInterval}

Minutos entre el final de una sincronización y la siguiente, de 1 a 525600. Una sincronización manual reinicia el intervalo. Una sincronización fallida se repite después del intervalo. Si se rechaza el nombre de usuario o la contraseña, la programación se detiene. Corrija la cuenta e inicie una sincronización a mano.
