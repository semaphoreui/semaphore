---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# Edit NetBox Source

A source imports the hosts and groups of a managed inventory from the devices and virtual machines of NetBox. NetBox is read each time Sync is pressed, and the hosts and groups are kept in step with it.

## Name {#inventorySourceForm-name}

The name of the source, shown on its card and next to the hosts it brings. The field is required.

## NetBox URL {#inventorySourceNetbox-url}

The address of NetBox, for example `https://netbox.example.com`. The field is required.

## Token {#inventorySourceNetbox-key}

A key of type String from the Key Store. It holds an API token of NetBox, a token that can only read is enough. The field is required.

## What to take {#inventorySourceNetbox-include}

Which records to read: devices and virtual machines, only devices, or only virtual machines.

## Filter {#inventorySourceNetbox-filterAdd}

Conditions that choose the records. A condition is a parameter and a value, passed to NetBox as written, for example `status` = `active`. Any parameter NetBox knows can be used, such as `has_primary_ip`, `tenant__n` or `cf_env`. A repeated parameter takes records that match any of its values, different parameters narrow the choice together. The parameter `tag` is an exception: when repeated, a record must have every tag. A parameter NetBox does not know is an error. Empty means all records.

## Group by {#inventorySourceNetbox-groupBy}

The features that make groups: `site`, `role`, `platform`, `tenant`, `tag` and the others of the list, or a path to a field, for example `custom_fields.environment`. A group is named by the feature and the value, for example `site_dc1`, `role_router` or `environment_prod`. Empty means hosts without groups.

## Verify the certificate {#inventorySourceNetbox-verifyCertificate}

Checks the certificate of NetBox. When Semaphore does not trust the certificate, put the certificate of its authority into the field below and keep the check on. Without the check, someone on the network can pose as NetBox and get the token.

## CA certificate {#inventorySourceNetbox-caCert}

The root certificate of the certificate authority that issued the certificate of NetBox, in PEM form. It is needed when the Semaphore server does not trust it already. Empty means the system certificates.

## Connection address {#inventorySourceNetbox-address}

Which address of a host becomes `ansible_host`: the primary address or the out-of-band address. A host without an out-of-band address gets the primary one.

## Host name {#inventorySourceNetbox-hostName}

What a host is called. By default it is the name of the record. Records with the same name are all skipped, and the name is shown on the card of the source. A space, comma, bracket and colon in a name become `_`.

## Field path {#inventorySourceNetbox-hostNameField}

The path to the field of the record that holds the name, for example `custom_fields.fqdn`. A record with an empty field gets the name of the record. The field is required.

## Write the platform to ansible_network_os {#inventorySourceNetbox-networkOs}

Sets `ansible_network_os` to the short name of the platform of the host. It is off by default.

## Add the config context {#inventorySourceNetbox-configContext}

Adds the config context of the host as the variable `config_context`. It is off by default.

## Plural names {#inventorySourceNetbox-pluralNames}

Names groups and variables in the plural: groups `sites_dc1` and `device_roles_router`, variables as lists, `sites: [dc1]`. It is off by default, then groups are `site_dc1` and `role_router`, and variables are `site: dc1`.

## Group names without prefix {#inventorySourceNetbox-rawGroupNames}

Names a group by the value alone: `router` instead of `role_router`. Groups of different features that get one name become one group. It is off by default.

## Custom variables {#inventorySourceNetbox-variableAdd}

Adds a variable with the value of a field of the record. Give the name, for example `bgp_asn`, and the path, for example `custom_fields.asn`. The value can be a string, number, list or object.

## Check connection {#inventorySourceForm-check}

Reads NetBox with the settings on the screen and saves nothing. It shows how many hosts and groups a sync would bring, the first names, and what would happen to the hosts that are already in the inventory. If NetBox refuses, it shows the reason.

## Sync on a schedule {#inventorySourceForm-syncEnabled}

Syncs the source without pressing Sync. Turn it off to pause the schedule, the interval is kept.

## Interval {#inventorySourceForm-syncInterval}

Minutes between the end of a sync and the next one, from 1 to 525600. A manual sync restarts the interval. A failed sync is tried again after the interval.
