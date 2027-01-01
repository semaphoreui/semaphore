---
form: src/components/TerraformAliasForm.vue
---

# Edit Key

An alias is an address of the HTTP backend that Semaphore serves for this workspace: Terraform or
OpenTofu pointed at it reads, writes, locks and unlocks the state of the workspace in Semaphore.
Semaphore makes the address when you create the alias; in this dialog you only choose the key
that protects it. Aliases are a feature of Semaphore PRO.

## Auth key {#tfAlias-authKeyId}

The key that guards the alias. The list offers only keys of the type **Login with password** from
the Key Store of the project; create one there first when the list is empty.

After saving, copy the alias address into the `http` backend as shown below. In the environment
of the Terraform or OpenTofu process, set `TF_HTTP_USERNAME` to this key's login and
`TF_HTTP_PASSWORD` to its password.

```hcl
terraform {
  backend "http" {
    address        = "ALIAS_URL"
    lock_address   = "ALIAS_URL"
    unlock_address = "ALIAS_URL"
  }
}
```

The address answers the default methods of the `http` backend, so one address serves the state,
the lock and the unlock. Choosing another key for an existing alias keeps its address: clients
then need the login and the password of the new key.
