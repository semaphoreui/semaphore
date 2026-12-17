---
form: src/components/TerraformAliasForm.vue
---

# 編集 Key

エイリアスは、Semaphore がこのワークスペースのために提供する HTTP バックエンドのアドレスです。これを指定した Terraform または OpenTofu は、Semaphore 上のワークスペースの状態を読み取り、書き込み、ロック、ロック解除します。アドレスはエイリアスの作成時に Semaphore が作成します。このダイアログでは、それを保護するキーを選ぶだけです。エイリアスは Semaphore PRO の機能です。

## Auth key {#tfAlias-authKeyId}

エイリアスを保護するキーです。一覧には、プロジェクトのキーのストアにある **パスワードでログイン** タイプのキーだけが表示されます。一覧が空の場合は、先にそこでキーを作成してください。

保存後、エイリアス一覧からアドレスをコピーし、次の例のように `http` バックエンドに設定します。
Terraform または OpenTofu のプロセスの環境変数 `TF_HTTP_USERNAME` にこのキーのログイン名を、`TF_HTTP_PASSWORD` にパスワードを設定します。

```hcl
terraform {
  backend "http" {
    address        = "ALIAS_URL"
    lock_address   = "ALIAS_URL"
    unlock_address = "ALIAS_URL"
  }
}
```

アドレスは `http` バックエンドのデフォルトのメソッドに応答するため、1 つのアドレスで状態、ロック、ロック解除を扱えます。既存のエイリアスに別のキーを選んでもアドレスは保持されます。その場合、クライアントには新しいキーのログインとパスワードが必要です。
