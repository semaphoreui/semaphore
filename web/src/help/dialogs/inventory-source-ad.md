---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Edit Active Directory Source

A source imports the hosts and groups of a managed inventory from the computer accounts of an Active Directory domain. The domain is read each time Sync is pressed, and the hosts and groups are kept in step with it.

## Name {#inventorySourceForm-name}

The name of the source, shown on its card and next to the hosts it brings. The field is required.

## Domain controllers {#inventorySourceAd-servers}

The full DNS names of the domain controllers, for example `dc01.corp.example.com`. Press Enter after each name. The name must be one of the names in the certificate of the controller, so the domain name or an IP address usually does not work. A port can be added: `dc01.corp.example.com:636`. Several controllers are tried in the order given, the next one when the previous does not answer. The field is required.

## Account {#inventorySourceAd-key}

A key of type Login with password from the Key Store. It holds an ordinary domain account that can read computer accounts. The user name must include the domain: `svc@corp.example.com` or `CORP\svc`. The field is required.

## Folders {#inventorySourceAd-searchBases}

The distinguished names of the organizational units to read, for example `OU=Servers,DC=corp,DC=example,DC=com`. Computers in inner folders are read too. Each folder becomes a group, and inner folders become child groups named by the path, for example `servers_web`. Empty means the whole domain.

## Connection to Windows servers {#inventorySourceAd-windowsConnection}

Which connection variables Windows hosts get. WinRM (5985) sets `ansible_connection: winrm`, port 5985 and NTLM. SSH sets `ansible_connection: ssh` with the `cmd` shell. Do not set writes nothing, set the variables yourself in a group or host. Hosts that are not Windows get none. The user name and password for the servers come from User Credentials of the inventory.

## Encryption {#inventorySourceAd-encryption}

LDAPS connects to port 636. StartTLS connects to port 389 and then turns encryption on. Use StartTLS when port 636 is closed. A connection without encryption is not possible.

## CA certificate {#inventorySourceAd-caCert}

The root certificate of the certificate authority of the domain, in PEM form. It is needed when the Semaphore server does not trust it already. Empty means the system certificates. On a domain machine, `certutil -ca.cert root.cer` saves it. Then `certutil -encode root.cer root.pem` turns it into PEM.

## Include disabled computers {#inventorySourceAd-includeDisabled}

Also imports the computer accounts that are disabled in the directory. It is off by default.

## Filter {#inventorySourceAd-filter}

An LDAP filter that chooses the records. The default is `(objectCategory=computer)`. To take only servers, use `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Host name attribute {#inventorySourceAd-hostNameAttribute}

The field of the directory the host name is taken from. The default is `dNSHostName`. A record with an empty value is skipped.

## Extra attributes {#inventorySourceAd-extraAttributes}

More fields of the directory to copy into host variables as `ad_<name>`. For example, `description` becomes `ad_description`.

## Check connection {#inventorySourceForm-check}

Reads the directory with the settings on the screen and saves nothing. It shows how many hosts and groups a sync would bring, the first names, and what would happen to the hosts that are already in the inventory. If the directory refuses, it shows the reason.

## Sync on a schedule {#inventorySourceForm-syncEnabled}

Syncs the source without pressing Sync. Turn it off to pause the schedule, the interval is kept.

## Interval {#inventorySourceForm-syncInterval}

Minutes between the end of a sync and the next one, from 1 to 525600. A manual sync restarts the interval. A failed sync is tried again after the interval. After a refused user name or password the schedule stops. Correct the account and start a sync by hand.
