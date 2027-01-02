---
form: src/components/ExecutionEnvironmentForm.vue
---

# 执行环境

以名称保存的容器镜像，包含任务所需的工具。模板可以选择一个环境，也可以使用项目的默认环境。Claude 和 Codex 模板不使用默认环境。只有使用 Docker 或 Kubernetes 执行器的运行器才会在容器中运行任务。

## 名称 {#executionEnvironment-name}

环境在列表中的名称，在项目内唯一。此字段必填。

## 描述 {#executionEnvironment-description}

环境的用途，显示在列表中名称的下方。

## Image {#executionEnvironment-image}

启动任务容器所用的镜像，例如 `quay.io/ansible/awx-ee:24.6.1`。此字段必填。

既没有标签也没有摘要时使用 `latest`，它可能在两次任务之间发生变化，因此请指定版本。更改只对新任务生效：任务会保留创建时的镜像。

## Pull policy {#executionEnvironment-pullPolicy}

运行器何时拉取镜像：**Always** 表示每次任务之前，**If not present** 表示仅当运行器上没有时，**Never** 表示从不拉取。**As set on the runner** 表示由运行器的配置决定。在 Docker 上，该配置中的 `always` 或 `never` 优先于此字段。

无论此处如何选择，其他项目都可以使用共享运行器上已有的私有镜像副本。要在 Docker 上防止这种情况，请在运行器的配置中将策略设为 `always`。

## Registry credential {#executionEnvironment-registryKeyId}

本项目中的用户名和密码密钥，运行器用它登录镜像仓库。公开镜像请留空。

当镜像换到另一个仓库时，密钥会被清除，以免密码发送到其他主机。
