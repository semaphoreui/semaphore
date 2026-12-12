---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# 编辑 Active Directory 源

源从 Active Directory 域的计算机账户导入受管清单的主机和组。每次点击 Sync 时都会读取该域，主机和组与域保持一致。

## 名称 {#inventorySourceForm-name}

源的名称，显示在它的卡片上以及它带来的主机旁。此字段必填。

## 域控制器 {#inventorySourceAd-servers}

域控制器的完整 DNS 名称，例如 `dc01.corp.example.com`。每输入一个名称后按 Enter。名称必须是控制器证书中的名称之一，因此域名或 IP 地址通常不可用。可以加上端口：`dc01.corp.example.com:636`。多个控制器按给出的顺序尝试，前一个无响应时使用下一个。此字段为必填。

## 账户 {#inventorySourceAd-key}

密钥存储中类型为使用密码登录的密钥。其中是一个可以读取计算机账户的普通域账户。用户名必须包含域：`svc@corp.example.com` 或 `CORP\svc`。此字段为必填。

## 文件夹 {#inventorySourceAd-searchBases}

要读取的组织单位的可分辨名称，例如 `OU=Servers,DC=corp,DC=example,DC=com`。内层文件夹中的计算机也会被读取。每个文件夹成为一个组，内层文件夹成为以路径命名的子组，例如 `servers_web`。留空表示整个域。

## 连接 Windows 服务器的方式 {#inventorySourceAd-windowsConnection}

Windows 主机获得哪些连接变量。WinRM (5985) 设置 `ansible_connection: winrm`、端口 5985 和 NTLM。SSH 设置 `ansible_connection: ssh` 和 `cmd` shell。不设置不会写入任何内容，请自行在组或主机中设置变量。非 Windows 的主机不会获得任何变量。服务器的用户名和密码取自清单的“用户凭据”。

## 加密 {#inventorySourceAd-encryption}

LDAPS 连接到端口 636。StartTLS 连接到端口 389，然后开启加密。端口 636 被关闭时请使用 StartTLS。不支持不加密的连接。

## CA 证书 {#inventorySourceAd-caCert}

域的证书颁发机构的根证书，PEM 格式。当 Semaphore 服务器尚未信任它时需要填写。留空表示使用系统证书。在域内的机器上，`certutil -ca.cert root.cer` 可以保存它。然后用 `certutil -encode root.cer root.pem` 将它转换为 PEM。

## 包含已禁用的计算机 {#inventorySourceAd-includeDisabled}

同时导入在目录中已禁用的计算机账户。默认关闭。

## 筛选器 {#inventorySourceAd-filter}

选择记录的 LDAP 筛选器。默认值是 `(objectCategory=computer)`。只取服务器时使用 `(&(objectCategory=computer)(operatingSystem=*Server*))`。

## 主机名属性 {#inventorySourceAd-hostNameAttribute}

主机名取自的目录字段。默认值是 `dNSHostName`。值为空的记录会被跳过。

## 附加属性 {#inventorySourceAd-extraAttributes}

要复制到主机变量中的更多目录字段，变量名为 `ad_<名称>`。例如 `description` 会变成 `ad_description`。

## 检查连接 {#inventorySourceForm-check}

使用屏幕上的设置读取目录，不保存任何内容。显示一次同步会带来多少主机和组、前几个名称，以及清单中已有的主机会怎样。如果目录拒绝，则显示原因。

## 按计划同步 {#inventorySourceForm-syncEnabled}

无需点击 Sync 即可同步该来源。关闭后计划暂停，间隔会保留。

## 间隔 {#inventorySourceForm-syncInterval}

一次同步结束到下一次同步之间的分钟数，范围为 1 到 525600。手动同步会重新开始计时。失败的同步会在间隔之后重试。用户名或密码被拒绝后，计划会停止。请更正账户，然后手动开始同步。
