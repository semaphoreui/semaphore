---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# 编辑 NetBox 源

来源从 NetBox 的设备和虚拟机导入受管清单的主机和组。每次按下 Sync 都会读取 NetBox，主机和组随之保持一致。

## 名称 {#inventorySourceForm-name}

源的名称，显示在它的卡片上以及它带来的主机旁。此字段必填。

## NetBox 地址 {#inventorySourceNetbox-url}

NetBox 的地址，例如 `https://netbox.example.com`。此字段必填。

## 令牌 {#inventorySourceNetbox-key}

密钥存储中类型为字符串的密钥。其中是 NetBox 的 API 令牌，只读令牌即可。此字段必填。

## 获取内容 {#inventorySourceNetbox-include}

读取哪些记录：设备和虚拟机、仅设备或仅虚拟机。

## 筛选 {#inventorySourceNetbox-filterAdd}

选择记录的条件。条件是一个参数和一个值，会按所写原样传给 NetBox，例如 `status` = `active`。可以使用 NetBox 认识的任何参数，如 `has_primary_ip`、`tenant__n` 或 `cf_env`。重复的参数会取匹配其任一值的记录，不同的参数共同缩小范围。`tag` 参数是例外：重复时，记录必须带有所有标签。NetBox 不认识的参数会报错。为空表示所有记录。

## 分组依据 {#inventorySourceNetbox-groupBy}

用来生成组的特征：`site`、`role`、`platform`、`tenant`、`tag` 等列表中的项，或字段的路径，例如 `custom_fields.environment`。组名由特征和值组成，例如 `site_dc1`、`role_router` 或 `environment_prod`。为空表示主机不分组。

## 验证证书 {#inventorySourceNetbox-verifyCertificate}

验证 NetBox 的证书。如果 Semaphore 不信任该证书，请把其证书颁发机构的证书粘贴到下面的字段，并保持验证开启。关闭验证后，网络上的其他人可以冒充 NetBox 并获取令牌。

## CA 证书 {#inventorySourceNetbox-caCert}

签发 NetBox 证书的证书颁发机构的根证书，PEM 格式。当 Semaphore 服务器尚未信任它时需要填写。留空表示使用系统证书。

## 连接地址 {#inventorySourceNetbox-address}

主机的哪个地址成为 `ansible_host`：主地址或带外地址。没有带外地址的主机使用主地址。

## 主机名 {#inventorySourceNetbox-hostName}

主机的名称。默认是记录的名称。名称相同的记录全部跳过，该名称会显示在来源的卡片上。名称中的空格、逗号、方括号和冒号会变成 `_`。

## 字段路径 {#inventorySourceNetbox-hostNameField}

记录中保存名称的字段的路径，例如 `custom_fields.fqdn`。该字段为空的记录使用记录的名称。此字段必填。

## 将平台写入 ansible_network_os {#inventorySourceNetbox-networkOs}

把主机平台的短名称写入 `ansible_network_os`。默认关闭。

## 添加配置上下文 {#inventorySourceNetbox-configContext}

把主机的配置上下文添加为变量 `config_context`。默认关闭。

## 复数名称 {#inventorySourceNetbox-pluralNames}

组和变量使用复数名称：组为 `sites_dc1` 和 `device_roles_router`，变量为列表，`sites: [dc1]`。默认关闭，此时组为 `site_dc1` 和 `role_router`，变量为 `site: dc1`。

## 不带前缀的组名 {#inventorySourceNetbox-rawGroupNames}

组名只用值：用 `router` 而不是 `role_router`。不同特征的组如果同名，会合并为一个组。默认关闭。

## 自定义变量 {#inventorySourceNetbox-variableAdd}

添加一个变量，其值为记录某个字段的值。填写名称，例如 `bgp_asn`，和路径，例如 `custom_fields.asn`。值可以是字符串、数字、列表或对象。

## 检查连接 {#inventorySourceForm-check}

用屏幕上的设置读取 NetBox，不保存任何内容。显示同步将带来多少主机和组、前几个名称，以及清单中已有主机会怎样。如果 NetBox 拒绝，则显示原因。

## 按计划同步 {#inventorySourceForm-syncEnabled}

无需点击 Sync 即可同步该来源。关闭后计划暂停，间隔会保留。

## 间隔 {#inventorySourceForm-syncInterval}

一次同步结束到下一次同步之间的分钟数，范围为 1 到 525600。手动同步会重新开始计时。失败的同步会在间隔之后重试。
